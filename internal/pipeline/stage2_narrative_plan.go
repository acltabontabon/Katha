package pipeline

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"

	"Katha/internal/domain"
)

// stage2RepoEvidenceCompact is repo-level evidence for Stage 2 only (not raw GitHub activity).
type stage2RepoEvidenceCompact struct {
	RepoName            string   `json:"repoName"`
	Role                string   `json:"role"`
	CommitCount         int      `json:"commitCount"`
	TopCommitMessages   []string `json:"topCommitMessages"`
	Themes              []string `json:"themes"`
	StrongestSignals    []string `json:"strongestSignals,omitempty"`
	ChangedComponents   []string `json:"changedComponents,omitempty"`
	PlainEnglishSummary string   `json:"plainEnglishSummary,omitempty"`
}

func buildStage2CompactRepoEvidence(inv []RepoInventoryEntry, interpretations []repoInterpretation, maxRepos int) []stage2RepoEvidenceCompact {
	if maxRepos <= 0 {
		maxRepos = 8
	}
	byRepo := interpretationByRepo(interpretations)
	n := len(inv)
	if n > maxRepos {
		n = maxRepos
	}
	out := make([]stage2RepoEvidenceCompact, 0, n)
	for i := 0; i < n; i++ {
		e := inv[i]
		it, hasInterp := byRepo[e.RepoName]
		row := stage2RepoEvidenceCompact{
			RepoName:          e.RepoName,
			Role:              e.Role,
			CommitCount:       e.CommitCount,
			TopCommitMessages: capStrings(e.TopCommitMessages, 5, 120),
			Themes:            capStrings(e.DetectedThemes, 5, 40),
			StrongestSignals:  capStrings(e.StrongestSignals, 3, 72),
			ChangedComponents: capStrings(e.ChangedComponents, 4, 48),
		}
		if hasInterp {
			row.PlainEnglishSummary = truncateRunes(strings.TrimSpace(it.PlainEnglishSummary), 220)
			if len(row.Themes) == 0 {
				row.Themes = capStrings(it.Themes, 5, 40)
			}
			if len(row.TopCommitMessages) == 0 {
				row.TopCommitMessages = capStrings(it.Evidence, 5, 120)
			}
		}
		out = append(out, row)
	}
	return out
}

func compactStage2EvidenceJSON(inv []RepoInventoryEntry, interpretations []repoInterpretation, maxRunes int) string {
	rows := buildStage2CompactRepoEvidence(inv, interpretations, 8)
	b, err := json.Marshal(rows)
	if err != nil {
		return "[]"
	}
	s := string(b)
	if maxRunes > 0 && len([]rune(s)) > maxRunes {
		return string(truncateRunes(s, maxRunes)) + "…"
	}
	return s
}

func compactStage2EvidenceJSONTopRepoOnly(inv []RepoInventoryEntry, interpretations []repoInterpretation, maxRunes int) string {
	var one []RepoInventoryEntry
	if len(inv) > 0 {
		one = inv[:1]
	}
	return compactStage2EvidenceJSON(one, interpretations, maxRunes)
}

// deterministicNarrativePlanFromInventory builds a structured plan when Stage 2 model calls fail.
func deterministicNarrativePlanFromInventory(inv []RepoInventoryEntry, interpretations []repoInterpretation, detStoryType string) crossRepoSynthesis {
	var s crossRepoSynthesis
	s.StoryType = detStoryType
	if len(inv) == 0 {
		s.PeriodSummary = "Activity in the selected range."
		return s
	}
	primary := inv[0]
	s.PrimaryThread.Repo = primary.RepoName
	s.PrimaryThread.WhyPrimary = fmt.Sprintf("Highest activity score (%d) in repoInventory.", primary.ActivityScore)
	s.PrimaryThread.MainWork = strings.Join(capStrings(primary.TopCommitMessages, 2, 100), "; ")
	if s.PrimaryThread.MainWork == "" {
		s.PrimaryThread.MainWork = primary.Role + " work in " + primary.RepoName
	}
	byRepo := interpretationByRepo(interpretations)
	if it, ok := byRepo[primary.RepoName]; ok {
		s.MainThread = truncateRunes(firstNonEmpty(strings.TrimSpace(it.PlainEnglishSummary), s.PrimaryThread.MainWork), 280)
	} else {
		s.MainThread = truncateRunes(s.PrimaryThread.MainWork, 280)
	}
	var themePool []string
	for _, e := range inv {
		for _, t := range e.DetectedThemes {
			t = strings.TrimSpace(t)
			if t == "" {
				continue
			}
			themePool = append(themePool, t)
		}
	}
	themePool = dedupeLowerStrings(themePool)
	sort.Strings(themePool)
	s.DominantThemes = capStrings(themePool, 6, 48)

	var evidence []string
	for _, e := range inv {
		for _, m := range e.TopCommitMessages {
			m = strings.TrimSpace(m)
			if m == "" {
				continue
			}
			evidence = append(evidence, truncateRunes(m, 100))
			if len(evidence) >= 6 {
				break
			}
		}
		if len(evidence) >= 6 {
			break
		}
	}
	s.KeyMoments = capStrings(evidence, 6, 120)
	s.ConcreteEvidence = strings.Join(capStrings(evidence, 6, 120), "; ")
	s.NarrativeWhyItMatters = truncateRunes(firstThemeSentence(s.DominantThemes), 200)
	s.ReflectionAngle = s.NarrativeWhyItMatters
	s.TensionOrFriction = ""
	if len(s.DominantThemes) > 1 {
		s.TensionOrFriction = "Balancing " + s.DominantThemes[0] + " with " + s.DominantThemes[1] + "."
	}
	s.WhatChanged = truncateRunes(s.ConcreteEvidence, 240)
	s.TitleDirection = truncateRunes(firstNonEmpty(s.MainThread, sentenceCaseTheme(s.DominantThemes[0])), 120)
	s.TitleSeeds = titleSeedsFromThemesAndEvidence(s.DominantThemes, evidence)
	s.ParagraphPlan = "titleDirection: " + s.TitleDirection
	s.PeriodSummary = truncateRunes(firstNonEmpty(s.MainThread, s.PrimaryThread.MainWork+" in "+primary.RepoName), 320)
	s.AvoidOverstating = "Claiming impact beyond the commit evidence; inventing cross-repo coordination not shown in activity."

	for i := 1; i < len(inv); i++ {
		e := inv[i]
		mention := suggestedMentionForRepo(e)
		if it, ok := byRepo[e.RepoName]; ok && strings.TrimSpace(it.PlainEnglishSummary) != "" {
			mention = truncateRunes(strings.TrimSpace(it.PlainEnglishSummary), 140)
		}
		s.SupportingThreads = append(s.SupportingThreads, narrativeSupportingThreadS2{
			Repo:         e.RepoName,
			RoleInStory:  mention,
			Evidence:     capStrings(e.TopCommitMessages, 2, 80),
			MentionStyle: "supporting",
		})
	}
	s.TopProjects = deterministicTopProjectsFromInventory(inv, interpretations)
	s.AllReposAccountedFor = mergeAllReposAccountedFor(inv, nil)
	return s
}

func firstThemeSentence(themes []string) string {
	if len(themes) == 0 {
		return "What stood out was the steady rhythm of implementation work."
	}
	return "What stood out was the thread around " + themes[0] + "."
}

func titleSeedsFromThemesAndEvidence(themes, evidence []string) []string {
	var seeds []string
	for _, t := range themes {
		t = strings.TrimSpace(t)
		if t == "" {
			continue
		}
		seeds = append(seeds, sentenceCaseTheme(t))
		if len(seeds) >= 3 {
			break
		}
	}
	for _, e := range evidence {
		e = strings.TrimSpace(e)
		if e == "" {
			continue
		}
		seeds = append(seeds, truncateRunes(e, 48))
		if len(seeds) >= 5 {
			break
		}
	}
	return capStrings(seeds, 5, 72)
}

func dedupeLowerStrings(in []string) []string {
	seen := map[string]struct{}{}
	var out []string
	for _, s := range in {
		k := strings.ToLower(strings.TrimSpace(s))
		if k == "" {
			continue
		}
		if _, ok := seen[k]; ok {
			continue
		}
		seen[k] = struct{}{}
		out = append(out, strings.TrimSpace(s))
	}
	return out
}

func deterministicTopProjectsFromInventory(inv []RepoInventoryEntry, interpretations []repoInterpretation) []synthTopProject {
	byRepo := interpretationByRepo(interpretations)
	var out []synthTopProject
	for i := 0; i < len(inv) && i < 5; i++ {
		e := inv[i]
		summary := suggestedMentionForRepo(e)
		if it, ok := byRepo[e.RepoName]; ok {
			summary = truncateRunes(strings.TrimSpace(it.PlainEnglishSummary), 200)
		}
		ev := capStrings(e.TopCommitMessages, 3, 100)
		if len(ev) == 0 {
			if it, ok := byRepo[e.RepoName]; ok {
				ev = capStrings(it.Evidence, 3, 100)
			}
		}
		out = append(out, synthTopProject{
			Repo:          e.RepoName,
			Summary:       summary,
			WhyItMatters:  truncateRunes(e.Role+" activity", 120),
			ActivityCount: e.TotalActivityCount,
			Evidence:      ev,
		})
	}
	return out
}

// isCompactStage2JSON detects the reduced Stage 2 narrative plan shape (no periodSummary).
func isCompactStage2JSON(m map[string]interface{}) bool {
	pr := strings.TrimSpace(stringFromAny(m["primaryRepo"]))
	mt := strings.TrimSpace(stringFromAny(m["mainThread"]))
	ps := strings.TrimSpace(stringFromAny(m["periodSummary"]))
	return pr != "" && mt != "" && ps == ""
}

// hydrateCrossRepoSynthesisFromCompactMap expands compact Stage 2 JSON into the legacy crossRepoSynthesis
// shape expected by Stage 3 and downstream helpers.
func hydrateCrossRepoSynthesisFromCompactMap(m map[string]interface{}, inv []RepoInventoryEntry, interpretations []repoInterpretation) crossRepoSynthesis {
	var s crossRepoSynthesis
	s.StoryType = strings.TrimSpace(stringFromAny(m["storyType"]))
	s.MainThread = truncateRunes(strings.TrimSpace(stringFromAny(m["mainThread"])), 400)
	s.TitleDirection = truncateRunes(strings.TrimSpace(stringFromAny(m["titleDirection"])), 200)
	s.ReflectionAngle = truncateRunes(strings.TrimSpace(stringFromAny(m["reflectionAngle"])), 400)
	s.NarrativeWhyItMatters = truncateRunes(firstNonEmpty(s.ReflectionAngle, s.TitleDirection), 400)
	s.TitleSeeds = capStrings(normalizeStringSlice(m["titleSeeds"]), 5, 80)
	s.AvoidTitlePatterns = []string{"engineering chapter", "foundational setup", "|", "sprint report", "jira"}

	keyEv := capStrings(normalizeStringSlice(m["keyEvidence"]), 6, 120)
	s.KeyMoments = keyEv
	s.ConcreteEvidence = strings.Join(keyEv, "; ")
	s.WhatChanged = truncateRunes(s.ConcreteEvidence, 360)

	avoid := capStrings(normalizeStringSlice(m["avoidOverstating"]), 3, 120)
	if len(avoid) > 0 {
		s.AvoidOverstating = strings.Join(avoid, "; ")
	} else {
		s.AvoidOverstating = "Inventing impact beyond commits; overstating cross-repo coordination."
	}

	primaryRepo := strings.TrimSpace(stringFromAny(m["primaryRepo"]))
	if primaryRepo == "" && len(inv) > 0 {
		primaryRepo = inv[0].RepoName
	} else if primaryRepo != "" && len(inv) > 0 {
		found := false
		for _, e := range inv {
			if strings.EqualFold(strings.TrimSpace(e.RepoName), primaryRepo) {
				found = true
				break
			}
		}
		if !found {
			primaryRepo = inv[0].RepoName
		}
	}
	s.PrimaryThread.Repo = primaryRepo
	s.PrimaryThread.WhyPrimary = truncateRunes(firstNonEmpty(s.TitleDirection, "Strongest activity and narrative thread."), 200)
	s.PrimaryThread.MainWork = truncateRunes(firstNonEmpty(s.MainThread, s.ConcreteEvidence), 360)

	if arr, ok := m["supportingRepoMentions"].([]interface{}); ok {
		for _, el := range arr {
			sm, ok := el.(map[string]interface{})
			if !ok {
				continue
			}
			repo := strings.TrimSpace(stringFromAny(sm["repo"]))
			mention := strings.TrimSpace(stringFromAny(sm["mention"]))
			if repo == "" {
				continue
			}
			s.SupportingThreads = append(s.SupportingThreads, narrativeSupportingThreadS2{
				Repo:         repo,
				RoleInStory:  truncateRunes(firstNonEmpty(mention, "Supporting thread for "+repo), 200),
				Evidence:     nil,
				MentionStyle: "supporting",
			})
		}
	}

	var themePool []string
	for _, e := range inv {
		for _, t := range e.DetectedThemes {
			if strings.TrimSpace(t) != "" {
				themePool = append(themePool, strings.TrimSpace(t))
			}
		}
	}
	byInterp := interpretationByRepo(interpretations)
	if it, ok := byInterp[primaryRepo]; ok {
		for _, t := range it.Themes {
			if strings.TrimSpace(t) != "" {
				themePool = append(themePool, strings.TrimSpace(t))
			}
		}
	}
	s.DominantThemes = capStrings(dedupeLowerStrings(themePool), 8, 48)

	s.PeriodSummary = truncateRunes(firstNonEmpty(
		s.MainThread,
		s.PrimaryThread.MainWork+" in "+primaryRepo,
	), 360)

	s.ParagraphPlan = truncateRunes("titleDirection: "+s.TitleDirection+"; reflectionAngle: "+s.ReflectionAngle, 400)
	s.TensionOrFriction = ""
	if len(avoid) > 0 {
		s.TensionOrFriction = "Avoid overstating: " + avoid[0]
	}

	s.TopProjects = deterministicTopProjectsFromInventory(inv, interpretations)
	s.AllReposAccountedFor = mergeAllReposAccountedFor(inv, nil)
	return s
}

func mergeStage2Diagnostics(dst *domain.GenerationStageDiagnostics, src domain.GenerationStageDiagnostics) {
	if dst == nil {
		return
	}
	dst.PromptChars += src.PromptChars
	dst.PromptCharsBeforeCompact += src.PromptCharsBeforeCompact
	dst.PromptCharsAfterCompact += src.PromptCharsAfterCompact
	dst.DurationMs += src.DurationMs
	dst.ResponseStatus = src.ResponseStatus
	if src.Retried {
		dst.Retried = true
	}
	dst.RetryCount += src.RetryCount
}
