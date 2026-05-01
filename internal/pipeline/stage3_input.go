package pipeline

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"unicode/utf8"

	"Katha/internal/domain"
)

const (
	stage3PeriodSummaryMaxRunes = 500
	stage3MaxThemes             = 8
	stage3MaxTopRepos           = 5
	stage3MaxEvidencePerRepo    = 2
	stage3EvidenceLineMaxRunes  = 160
	// storyHookSeedMaxJSONChars caps storyHook seed JSON in the Stage 3 user prompt (~1k budget for seed + constraint).
	storyHookSeedMaxJSONChars = 520
	storyHookPromptBlockMax   = 960
)

// StoryHookSeed pre-anchors storyHook with repos, themes, and commit-shaped signals (Stage 3).
type StoryHookSeed struct {
	PrimaryRepo   string   `json:"primaryRepo"`
	SecondaryRepo string   `json:"secondaryRepo,omitempty"`
	Themes        []string `json:"themes"`
	Signals       []string `json:"signals"`
}

// BuildStoryHookSeed ranks repositories by activity count and collects themes plus representative commit lines.
func BuildStoryHookSeed(prepared preparedInput, stage2 crossRepoSynthesis, inv []RepoInventoryEntry) StoryHookSeed {
	var out StoryHookSeed
	if len(inv) > 0 {
		out.PrimaryRepo = strings.TrimSpace(inv[0].RepoName)
		if len(inv) > 1 {
			out.SecondaryRepo = strings.TrimSpace(inv[1].RepoName)
		}
		out.Themes = capStrings(stage2.DominantThemes, 3, 48)
		seen := map[string]struct{}{}
		for _, a := range prepared.Activities {
			if len(out.Signals) >= 3 {
				break
			}
			if a.Type != string(domain.ActivityCommit) {
				continue
			}
			if out.PrimaryRepo != "" && strings.TrimSpace(a.Repo) != out.PrimaryRepo {
				continue
			}
			clean := strings.TrimSpace(normalizeCommitMessage(a.Title))
			if len([]rune(clean)) < 12 {
				continue
			}
			key := strings.ToLower(clean)
			if _, ok := seen[key]; ok {
				continue
			}
			seen[key] = struct{}{}
			out.Signals = append(out.Signals, truncateRunes(clean, 72))
		}
		return out
	}
	top := prepared.TopRepositories
	n := len(top)
	if n == 0 {
		out.Themes = capStrings(stage2.DominantThemes, 3, 48)
		return out
	}
	indices := make([]int, n)
	for i := range indices {
		indices[i] = i
	}
	sort.Slice(indices, func(i, j int) bool {
		ai, aj := top[indices[i]].ActivityCount, top[indices[j]].ActivityCount
		if ai != aj {
			return ai > aj
		}
		return top[indices[i]].Repo < top[indices[j]].Repo
	})
	out.PrimaryRepo = strings.TrimSpace(top[indices[0]].Repo)
	if n > 1 {
		out.SecondaryRepo = strings.TrimSpace(top[indices[1]].Repo)
	}
	out.Themes = capStrings(stage2.DominantThemes, 3, 48)
	seen := map[string]struct{}{}
	for _, a := range prepared.Activities {
		if len(out.Signals) >= 3 {
			break
		}
		if a.Type != string(domain.ActivityCommit) {
			continue
		}
		clean := strings.TrimSpace(normalizeCommitMessage(a.Title))
		if len([]rune(clean)) < 12 {
			continue
		}
		key := strings.ToLower(clean)
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}
		out.Signals = append(out.Signals, truncateRunes(clean, 72))
	}
	return out
}

// StoryHookSeedJSON returns compact JSON for prompts (bounded size).
func (s StoryHookSeed) StoryHookSeedJSON() string {
	c := s
	c.Themes = capStrings(s.Themes, 3, 40)
	c.Signals = capStrings(s.Signals, 3, 56)
	if len([]rune(c.PrimaryRepo)) > 96 {
		c.PrimaryRepo = truncateRunes(c.PrimaryRepo, 96)
	}
	if len([]rune(c.SecondaryRepo)) > 96 {
		c.SecondaryRepo = truncateRunes(c.SecondaryRepo, 96)
	}
	raw, err := json.Marshal(c)
	if err != nil {
		return "{}"
	}
	out := string(raw)
	if len(out) > storyHookSeedMaxJSONChars {
		// Drop secondary to shrink (primary + themes matter most).
		c.SecondaryRepo = ""
		raw, _ = json.Marshal(c)
		out = string(raw)
		if len(out) > storyHookSeedMaxJSONChars {
			c.Signals = c.Signals[:min(1, len(c.Signals))]
			raw, _ = json.Marshal(c)
			out = string(raw)
		}
	}
	return out
}

// FormatStoryHookPromptBlock adds seed JSON plus a hard first-sentence constraint for storyHook.
func FormatStoryHookPromptBlock(seed StoryHookSeed) string {
	pr := strings.TrimSpace(seed.PrimaryRepo)
	if pr == "" {
		return ""
	}
	seedLine := "storyHookSeed: " + seed.StoryHookSeedJSON()
	themes := strings.Join(seed.Themes, ", ")
	if themes == "" {
		themes = "themes from context JSON topRepositories and distilled themes"
	}
	constraint := fmt.Sprintf("storyHookConstraint: The first sentence of storyHook MUST include the exact repository string %q and explicitly name or paraphrase at least one of these themes: %s. Use signals only as supporting color in the same paragraph.", pr, themes)
	block := seedLine + "\n" + constraint
	if len(block) > storyHookPromptBlockMax {
		return truncateRunes(block, storyHookPromptBlockMax) + "…"
	}
	return block
}

// FormatStage3EvidenceConstraints tells the model what evidence exists so it does not invent repositories or PR/issue arcs.
func FormatStage3EvidenceConstraints(knownRepos []string, prepared preparedInput, stage2 crossRepoSynthesis) string {
	n := len(knownRepos)
	var b strings.Builder
	themeN := len(stage2.DominantThemes)
	fmt.Fprintf(&b, "evidenceConstraints: repositoriesWithActivity=%d; commits=%d; pullRequests=%d; issues=%d; themesAvailable=%d.\n",
		n, prepared.ActivitySummary.Commits, prepared.ActivitySummary.PRs, prepared.ActivitySummary.Issues, themeN)
	b.WriteString("allowedRepositories (topProjects.repo must exactly match one of these full paths; do not use rollup labels like \"Other repositories\" inside topProjects; max 5 entries; if more than 5 repos had activity, put the rest in otherRepositoriesSummary):\n")
	for _, r := range knownRepos {
		r = strings.TrimSpace(r)
		if r == "" {
			continue
		}
		b.WriteString("- ")
		b.WriteString(r)
		b.WriteByte('\n')
	}
	if n == 0 {
		b.WriteString("- (none)\n")
	}
	b.WriteString("Only write about repositories present in the evidence. ")
	if n <= 1 {
		b.WriteString("If there is only one repository, focus the story on that repository and go deeper—what changed inside it, what pattern emerged, where tension showed, and what the work suggests next—instead of inventing breadth. ")
		b.WriteString("Avoid phrases like \"across multiple projects\", \"several repositories\", and \"cross-repo\".\n")
	} else {
		b.WriteString("Balance multiple repositories only when they appear above; do not invent repos outside the list.\n")
		b.WriteString("Title: keep it short and thematic; do not concatenate repository names or use pipe/slash laundry lists.\n")
	}
	if prepared.ActivitySummary.PRs == 0 {
		b.WriteString("No pull requests in this range—do not center the narrative on PR review drama unless evidence shows it.\n")
	}
	if prepared.ActivitySummary.Issues == 0 {
		b.WriteString("No issues in this range—do not require issue-tracker problems in problemsSolved unless you ground them in commit messages.\n")
	}
	out := b.String()
	if len(out) > 2400 {
		return truncateRunes(out, 2400)
	}
	return out
}

// DeterministicStoryHookFromSeed builds a grounded hook when the model omits the repo (last resort).
func DeterministicStoryHookFromSeed(seed StoryHookSeed) string {
	pr := strings.TrimSpace(seed.PrimaryRepo)
	if pr == "" {
		return ""
	}
	theme := "the work themes in the distilled JSON"
	if len(seed.Themes) > 0 && strings.TrimSpace(seed.Themes[0]) != "" {
		theme = strings.TrimSpace(seed.Themes[0])
	}
	sig := "commit-shaped fixes and refactors from the activity list"
	if len(seed.Signals) > 0 && strings.TrimSpace(seed.Signals[0]) != "" {
		sig = strings.TrimSpace(seed.Signals[0])
	}
	s := fmt.Sprintf("This stretch stayed anchored in %s, with %s showing up repeatedly while the trail kept circling back to %s.", pr, theme, sig)
	return truncateRunes(s, 480)
}

type stage3NarrativePlanSnippet struct {
	StoryType             string `json:"storyType,omitempty"`
	MainThread            string `json:"mainThread,omitempty"`
	TensionOrFriction     string `json:"tensionOrFriction,omitempty"`
	WhatChanged           string `json:"whatChanged,omitempty"`
	NarrativeWhyItMatters string `json:"narrativeWhyItMatters,omitempty"`
	ConcreteEvidence      string `json:"concreteEvidence,omitempty"`
	AvoidOverstating      string `json:"avoidOverstating,omitempty"`
	ParagraphPlan         string `json:"paragraphPlan,omitempty"`
}

type stage3DistilledJSON struct {
	DateRange struct {
		From string `json:"from"`
		To   string `json:"to"`
	} `json:"dateRange"`
	ActivityCounts struct {
		Total        int `json:"total"`
		Commits      int `json:"commits"`
		PullRequests int `json:"pullRequests"`
		Issues       int `json:"issues"`
		Repositories int `json:"repositories"`
	} `json:"activityCounts"`
	Themes          []string                    `json:"themes"`
	PeriodSummary   string                      `json:"periodSummary"`
	TopRepositories []stage3TopRepoSnippet      `json:"topRepositories"`
	NarrativePlan   *stage3NarrativePlanSnippet `json:"narrativePlan,omitempty"`
}

type stage3TopRepoSnippet struct {
	Repo          string   `json:"repo"`
	ActivityCount int      `json:"activityCount"`
	Evidence      []string `json:"evidence"`
}

func truncateRunes(s string, maxRunes int) string {
	if maxRunes <= 0 {
		return ""
	}
	if utf8.RuneCountInString(s) <= maxRunes {
		return s
	}
	r := []rune(s)
	return string(r[:maxRunes]) + "…"
}

func capStrings(in []string, maxItems int, maxRunesPerLine int) []string {
	if maxItems <= 0 {
		return nil
	}
	out := make([]string, 0, min(len(in), maxItems))
	for _, s := range in {
		s = strings.TrimSpace(s)
		if s == "" {
			continue
		}
		out = append(out, truncateRunes(s, maxRunesPerLine))
		if len(out) >= maxItems {
			break
		}
	}
	return out
}

func interpretationByRepo(items []repoInterpretation) map[string]repoInterpretation {
	m := make(map[string]repoInterpretation, len(items))
	for _, it := range items {
		r := strings.TrimSpace(it.Repo)
		if r != "" {
			m[r] = it
		}
	}
	return m
}

func synthEvidenceForRepo(synth crossRepoSynthesis, repo string) []string {
	repo = strings.TrimSpace(repo)
	for _, p := range synth.TopProjects {
		if strings.TrimSpace(p.Repo) == repo {
			return p.Evidence
		}
	}
	return nil
}

func buildStage3DistilledCore(prepared preparedInput, stage1 []repoInterpretation, stage2 crossRepoSynthesis) stage3DistilledJSON {
	byRepo := interpretationByRepo(stage1)
	var out stage3DistilledJSON
	out.DateRange.From = prepared.DateRange.From
	out.DateRange.To = prepared.DateRange.To
	out.ActivityCounts.Total = prepared.ActivitySummary.Total
	out.ActivityCounts.Commits = prepared.ActivitySummary.Commits
	out.ActivityCounts.PullRequests = prepared.ActivitySummary.PRs
	out.ActivityCounts.Issues = prepared.ActivitySummary.Issues
	out.ActivityCounts.Repositories = prepared.ActivitySummary.RepoSize
	out.Themes = capStrings(stage2.DominantThemes, stage3MaxThemes, 100)
	out.PeriodSummary = truncateRunes(strings.TrimSpace(stage2.PeriodSummary), stage3PeriodSummaryMaxRunes)
	plan := stage3NarrativePlanSnippet{
		StoryType:             strings.TrimSpace(stage2.StoryType),
		MainThread:            truncateRunes(strings.TrimSpace(stage2.MainThread), 400),
		TensionOrFriction:     truncateRunes(strings.TrimSpace(stage2.TensionOrFriction), 400),
		WhatChanged:           truncateRunes(strings.TrimSpace(stage2.WhatChanged), 400),
		NarrativeWhyItMatters: truncateRunes(strings.TrimSpace(stage2.NarrativeWhyItMatters), 400),
		ConcreteEvidence:      truncateRunes(strings.TrimSpace(stage2.ConcreteEvidence), 400),
		AvoidOverstating:      truncateRunes(strings.TrimSpace(stage2.AvoidOverstating), 400),
		ParagraphPlan:         truncateRunes(strings.TrimSpace(stage2.ParagraphPlan), 400),
	}
	if plan.StoryType != "" || plan.MainThread != "" || plan.ParagraphPlan != "" {
		out.NarrativePlan = &plan
	}

	nTop := min(len(prepared.TopRepositories), stage3MaxTopRepos)
	out.TopRepositories = make([]stage3TopRepoSnippet, 0, nTop)
	for i := 0; i < nTop; i++ {
		tr := prepared.TopRepositories[i]
		repo := strings.TrimSpace(tr.Repo)
		if repo == "" {
			continue
		}
		ev := make([]string, 0, stage3MaxEvidencePerRepo)
		if interp, ok := byRepo[repo]; ok {
			for _, line := range interp.Evidence {
				line = strings.TrimSpace(line)
				if line == "" {
					continue
				}
				ev = append(ev, truncateRunes(line, stage3EvidenceLineMaxRunes))
				if len(ev) >= stage3MaxEvidencePerRepo {
					break
				}
			}
		}
		if len(ev) < stage3MaxEvidencePerRepo {
			for _, line := range synthEvidenceForRepo(stage2, repo) {
				line = strings.TrimSpace(line)
				if line == "" {
					continue
				}
				ev = append(ev, truncateRunes(line, stage3EvidenceLineMaxRunes))
				if len(ev) >= stage3MaxEvidencePerRepo {
					break
				}
			}
		}
		out.TopRepositories = append(out.TopRepositories, stage3TopRepoSnippet{
			Repo:          repo,
			ActivityCount: tr.ActivityCount,
			Evidence:      ev,
		})
	}
	return out
}

func countStage3EvidenceLines(top []stage3TopRepoSnippet) int {
	n := 0
	for _, t := range top {
		n += len(t.Evidence)
	}
	return n
}

// BuildStage3OpeningScaffold gives the model a deterministic spine for the opening (natural rewrite required).
func BuildStage3OpeningScaffold(stage2 crossRepoSynthesis, prepared preparedInput) string {
	topRepo := "the main repository in the distilled JSON"
	if len(prepared.TopRepositories) > 0 {
		if r := strings.TrimSpace(prepared.TopRepositories[0].Repo); r != "" {
			topRepo = r
		}
	}
	th := capStrings(stage2.DominantThemes, 2, 90)
	theme1 := "the first theme listed for this period"
	theme2 := "the second theme or a related implementation thread"
	if len(th) > 0 {
		theme1 = th[0]
	}
	if len(th) > 1 {
		theme2 = th[1]
	} else if len(th) == 1 {
		theme2 = theme1
	}
	outcome := extractOutcomeSnippet(stage2.PeriodSummary)
	if outcome == "" {
		outcome = "the concrete outcomes described in periodSummary"
	}
	return fmt.Sprintf(
		"Opening scaffold (rewrite into natural prose; keep facts aligned with the JSON below):\n"+
			"This period centered on %s and the work around %s and %s. Most of the activity came from commits that moved the work toward %s.\n",
		topRepo, theme1, theme2, outcome,
	)
}

func BuildStage3OpeningSeed(stage2 crossRepoSynthesis, prepared preparedInput) string {
	topRepo := ""
	if len(prepared.TopRepositories) > 0 {
		topRepo = strings.TrimSpace(prepared.TopRepositories[0].Repo)
	}
	themes := capStrings(stage2.DominantThemes, 3, 90)
	themeLabel := "implementation polish"
	if len(themes) > 0 {
		themeLabel = strings.Join(themes, ", ")
	}
	repoLabel := "a known repository"
	if topRepo != "" {
		repoLabel = topRepo
	}
	outcome := extractOutcomeSnippet(stage2.PeriodSummary)
	if outcome == "" {
		outcome = "the shift from activity logs to grounded engineering storytelling"
	}
	s := fmt.Sprintf(
		"Opening signals: repo=%s; themes=%s; commit-driven; outcome=%s.",
		repoLabel,
		themeLabel,
		outcome,
	)
	return truncateRunes(s, 200)
}

func extractOutcomeSnippet(period string) string {
	period = strings.TrimSpace(period)
	if period == "" {
		return ""
	}
	period = truncateRunes(period, 200)
	if dot := strings.Index(period, "."); dot > 40 && dot < 240 {
		return strings.TrimSpace(period[:dot])
	}
	return period
}

// BuildStage3EvidenceBlock is a plain-text block for optional diagnostics or legacy callers; Stage 3 no longer depends on it.
func BuildStage3EvidenceBlock(stage1 []repoInterpretation, stage2 crossRepoSynthesis, prepared preparedInput, maxRunes int) string {
	if maxRunes <= 0 {
		maxRunes = 2800
	}
	byRepo := interpretationByRepo(stage1)
	var b strings.Builder
	b.WriteString("Evidence to use (ground the story in this; do not invent repos or commits):\n\n")

	b.WriteString("Themes: ")
	if len(stage2.DominantThemes) == 0 {
		b.WriteString("(none listed)\n")
	} else {
		b.WriteString(strings.Join(capStrings(stage2.DominantThemes, 12, 80), "; "))
		b.WriteByte('\n')
	}
	if ps := capStrings(stage2.ProblemsSolved, 6, 200); len(ps) > 0 {
		b.WriteString("\nProblems / signals from synthesis:\n")
		for _, s := range ps {
			b.WriteString("- ")
			b.WriteString(s)
			b.WriteByte('\n')
		}
	}
	if fp := capStrings(stage2.FrictionPoints, 6, 200); len(fp) > 0 {
		b.WriteString("\nFriction / constraints from synthesis:\n")
		for _, s := range fp {
			b.WriteString("- ")
			b.WriteString(s)
			b.WriteByte('\n')
		}
	}

	b.WriteString("\nPer-repo summaries (from earlier analysis):\n")
	n := 0
	for _, tr := range prepared.TopRepositories {
		repo := strings.TrimSpace(tr.Repo)
		if repo == "" {
			continue
		}
		if interp, ok := byRepo[repo]; ok {
			sum := truncateRunes(strings.TrimSpace(interp.PlainEnglishSummary), 320)
			if sum != "" {
				b.WriteString("- ")
				b.WriteString(repo)
				b.WriteString(": ")
				b.WriteString(sum)
				b.WriteByte('\n')
				n++
			}
		}
		if n >= 6 {
			break
		}
	}

	seen := map[string]struct{}{}
	var lines []string
	addLine := func(line string) {
		line = strings.TrimSpace(line)
		if line == "" {
			return
		}
		key := strings.ToLower(line)
		if _, ok := seen[key]; ok {
			return
		}
		seen[key] = struct{}{}
		lines = append(lines, line)
	}
	for _, it := range stage1 {
		for _, line := range it.Evidence {
			addLine(line)
		}
	}
	const wantMin, wantMax = 8, 12
	if len(lines) < wantMin {
		for _, it := range stage1 {
			for _, line := range it.NotableChanges {
				addLine(line)
				if len(lines) >= wantMax {
					break
				}
			}
			if len(lines) >= wantMax {
				break
			}
		}
	}
	sort.Slice(lines, func(i, j int) bool {
		li, lj := len(lines[i]), len(lines[j])
		if li != lj {
			return li > lj
		}
		return lines[i] < lines[j]
	})
	if len(lines) > wantMax {
		lines = lines[:wantMax]
	}
	if len(lines) > 0 {
		b.WriteString("\nStrongest commit messages (use verbatim where helpful; infer problems solved from verbs like fix, handle, prevent, resolve):\n")
		for _, line := range lines {
			b.WriteString("- ")
			b.WriteString(truncateRunes(line, 220))
			b.WriteByte('\n')
		}
	}

	out := truncateRunes(b.String(), maxRunes)
	return out
}

// buildStage3DistilledPayload returns JSON for Stage 3 user prompt, evidence count, top repo count.
func buildStage3DistilledPayload(prepared preparedInput, stage1 []repoInterpretation, stage2 crossRepoSynthesis) ([]byte, int, int) {
	core := buildStage3DistilledCore(prepared, stage1, stage2)
	b, _ := json.Marshal(core)
	evidence := countStage3EvidenceLines(core.TopRepositories)
	return b, evidence, len(core.TopRepositories)
}

func compactStage3PayloadForBudget(prepared preparedInput, stage1 []repoInterpretation, stage2 crossRepoSynthesis, budget int) ([]byte, int, int, int, int) {
	core := buildStage3DistilledCore(prepared, stage1, stage2)
	initialJSON, _ := json.Marshal(core)
	initialLen := len(initialJSON)
	for step := 0; step < 14; step++ {
		raw, _ := json.Marshal(core)
		if len(raw) <= budget {
			return raw, countStage3EvidenceLines(core.TopRepositories), len(core.TopRepositories), initialLen, len(raw)
		}
		switch step {
		case 0:
			core.PeriodSummary = truncateRunes(core.PeriodSummary, 360)
		case 1:
			core.PeriodSummary = truncateRunes(core.PeriodSummary, 220)
		case 2:
			core.PeriodSummary = truncateRunes(core.PeriodSummary, 120)
		case 3:
			core.Themes = capStrings(core.Themes, 5, 80)
		case 4:
			core.Themes = capStrings(core.Themes, 3, 60)
		case 5:
			for i := range core.TopRepositories {
				if len(core.TopRepositories[i].Evidence) > 1 {
					core.TopRepositories[i].Evidence = core.TopRepositories[i].Evidence[:1]
				}
			}
		case 6:
			for i := range core.TopRepositories {
				for j := range core.TopRepositories[i].Evidence {
					core.TopRepositories[i].Evidence[j] = truncateRunes(core.TopRepositories[i].Evidence[j], 120)
				}
			}
		case 7:
			for i := range core.TopRepositories {
				core.TopRepositories[i].Evidence = nil
			}
		default:
			s := string(raw)
			s = truncatePrompt(s, budget)
			return []byte(s), countStage3EvidenceLines(core.TopRepositories), len(core.TopRepositories), initialLen, len(s)
		}
	}
	raw, _ := json.Marshal(core)
	return raw, countStage3EvidenceLines(core.TopRepositories), len(core.TopRepositories), initialLen, len(raw)
}
