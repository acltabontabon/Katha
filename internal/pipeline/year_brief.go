package pipeline

import (
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/acltabontabon/katha/internal/domain"
)

// YearBriefMaxThemes is the maximum number of theme groups kept in a Year Brief.
const YearBriefMaxThemes = 6

// YearBriefMaxEvidencePerTheme caps evidence phrases inside a single theme.
const YearBriefMaxEvidencePerTheme = 5

// YearBriefMaxTotalEvidence caps total evidence phrases across all themes.
const YearBriefMaxTotalEvidence = 25

// YearBriefMaxProjects caps the top projects/sources block.
const YearBriefMaxProjects = 5

// YearBriefMaxMinorThreads caps the minor threads compressed list.
const YearBriefMaxMinorThreads = 5

// YearBriefDiagnostics records compression counts for the chapter diagnostics view.
type YearBriefDiagnostics struct {
	RawActivityCount   int
	CleanedCount       int
	ClusterCount       int
	ThemeCount         int
	FinalMaterialCount int
}

// YearBriefTheme is one ranked theme group inside a Year Brief.
type YearBriefTheme struct {
	Title        string
	Evidence     []string
	Projects     []string
	MonthsActive []string
	Strength     string
	Score        int
}

// YearBrief is the deterministic compressed material for a year_to_date chapter prompt.
type YearBrief struct {
	RangeLabel       string
	RawActivityCount int
	SourceCount      int
	DominantArc      string
	Themes           []YearBriefTheme
	TopProjects      []string
	MinorThreads     []string
}

var lowSignalCommitRE = regexp.MustCompile(
	`(?i)^(merge\s+(pull\s+request|branch|remote)|` +
		`bump\s+\S+\s+from\s+\S+\s+to\s+\S+|` +
		`v?\d+\.\d+(\.\d+)?(\s|$)|` +
		`chore\s*\(deps\)|` +
		`update\s+dependencies|` +
		`format(ting)?\s+only|` +
		`fix\s+lint|lint\s+fix|` +
		`update\s+changelog|` +
		`wip|misc\s+cleanup)`,
)

var stopwordTokens = map[string]bool{
	"the": true, "a": true, "an": true, "and": true, "or": true, "of": true,
	"to": true, "in": true, "on": true, "at": true, "for": true, "with": true,
	"from": true, "by": true, "as": true, "is": true, "it": true, "this": true,
	"that": true, "these": true, "those": true, "be": true, "are": true,
}

// activitySlip is one cleaned, normalized commit/PR/issue used for clustering.
type activitySlip struct {
	repo      string
	repoLabel string
	month     string
	phrase    string
	tokens    []string
	occurred  time.Time
	kindBonus int
}

// BuildYearBrief deterministically compresses range activity into a Year Brief.
func BuildYearBrief(ra domain.RangeActivity, provider string) (YearBrief, domain.ChapterSourceTouched, YearBriefDiagnostics) {
	p := strings.TrimSpace(strings.ToLower(provider))
	if p == "" {
		p = "github"
	}
	_, _, rangeLabel := domain.ChapterRangePresentation(ra.Range)

	rawCount := len(ra.Activities)
	slips := cleanupActivities(ra.Activities)

	repoSet := map[string]struct{}{}
	for _, s := range slips {
		repoSet[s.repo] = struct{}{}
	}
	for _, a := range ra.Activities {
		if r := strings.TrimSpace(a.Repo); r != "" {
			repoSet[r] = struct{}{}
		}
	}

	clusters := clusterSlips(slips)
	themes := rankThemes(clusters)
	themes = capThemeEvidence(themes)

	dominantArc := computeDominantArc(themes)
	topProjects := computeTopProjects(slips)
	minorThreads := computeMinorThreads(themes, slips)

	src := domain.ChapterSourceTouched{
		Provider:       p,
		MainSources:    minInt(len(themes), len(repoSet)),
		ScannedSources: len(repoSet),
	}
	if src.ScannedSources > src.MainSources {
		src.SmallerTouches = src.ScannedSources - src.MainSources
	}

	finalMaterialCount := 0
	for _, t := range themes {
		finalMaterialCount += len(t.Evidence)
	}

	yb := YearBrief{
		RangeLabel:       rangeLabel,
		RawActivityCount: rawCount,
		SourceCount:      len(repoSet),
		DominantArc:      dominantArc,
		Themes:           themes,
		TopProjects:      topProjects,
		MinorThreads:     minorThreads,
	}

	diag := YearBriefDiagnostics{
		RawActivityCount:   rawCount,
		CleanedCount:       len(slips),
		ClusterCount:       len(clusters),
		ThemeCount:         len(themes),
		FinalMaterialCount: finalMaterialCount,
	}
	return yb, src, diag
}

// ToChapterMaterial adapts a Year Brief into the existing ChapterMaterial shape so
// the chapter prompt, schema, parser, and validator continue working unchanged.
func (yb YearBrief) ToChapterMaterial() domain.ChapterMaterial {
	frags := make([]domain.MaterialFragment, 0, len(yb.Themes))
	for _, t := range yb.Themes {
		source := t.Title
		if len(t.Projects) > 0 {
			source = t.Projects[0]
		}
		frags = append(frags, domain.MaterialFragment{
			Source:  source,
			Label:   t.Title,
			Details: append([]string(nil), t.Evidence...),
		})
	}
	return domain.ChapterMaterial{
		Fragments: frags,
		Thread: domain.MaterialThread{
			Label:   "Year arc",
			Summary: "Activity compressed into ranked themes; the chapter writer replaces this thread.",
		},
	}
}

func cleanupActivities(acts []domain.NormalizedActivity) []activitySlip {
	seen := map[string]struct{}{}
	out := make([]activitySlip, 0, len(acts))
	for _, a := range acts {
		repo := strings.TrimSpace(a.Repo)
		if repo == "" {
			continue
		}
		raw := strings.TrimSpace(a.Summary)
		if raw == "" {
			continue
		}
		if lowSignalCommitRE.MatchString(raw) {
			continue
		}
		stripped := commitTypePrefixRE.ReplaceAllString(raw, "")
		stripped = strings.Join(strings.Fields(stripped), " ")
		if stripped == "" {
			continue
		}
		phrase := normalizeFragmentPhrase(phraseFromLine(stripped))
		if phrase == "" || isWeakPhrase(phrase) {
			continue
		}
		key := strings.ToLower(repo) + "|" + strings.ToLower(phrase)
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}
		toks := contentTokens(phrase)
		if len(toks) < 1 {
			continue
		}
		bonus := 0
		switch a.Kind {
		case domain.ActivityPR:
			bonus = 2
		case domain.ActivityIssue:
			bonus = 1
		}
		month := ""
		if !a.OccurredAt.IsZero() {
			month = a.OccurredAt.UTC().Format("Jan")
		}
		out = append(out, activitySlip{
			repo:      repo,
			repoLabel: shortRepoLabel(repo),
			month:     month,
			phrase:    phrase,
			tokens:    toks,
			occurred:  a.OccurredAt,
			kindBonus: bonus,
		})
	}
	return out
}

func contentTokens(phrase string) []string {
	var out []string
	for _, w := range strings.Fields(strings.ToLower(phrase)) {
		w = strings.Trim(w, ".,;:\"'")
		if w == "" || stopwordTokens[w] || weakDetailWord[w] {
			continue
		}
		out = append(out, w)
	}
	return out
}

// themeCluster is a working bag of slips that will be ranked into a YearBriefTheme.
type themeCluster struct {
	titlePhrase string
	slips       []activitySlip
	tokenSet    map[string]int
}

func clusterSlips(slips []activitySlip) []themeCluster {
	if len(slips) == 0 {
		return nil
	}
	clusters := make([]*themeCluster, 0, 4)
	for _, s := range slips {
		bestIdx := -1
		bestOverlap := 0
		for i, c := range clusters {
			ov := 0
			for _, t := range s.tokens {
				if c.tokenSet[t] > 0 {
					ov++
				}
			}
			if ov >= 2 && ov > bestOverlap {
				bestOverlap = ov
				bestIdx = i
			}
		}
		if bestIdx < 0 {
			c := &themeCluster{
				titlePhrase: s.phrase,
				slips:       []activitySlip{s},
				tokenSet:    map[string]int{},
			}
			for _, t := range s.tokens {
				c.tokenSet[t]++
			}
			clusters = append(clusters, c)
			continue
		}
		c := clusters[bestIdx]
		c.slips = append(c.slips, s)
		for _, t := range s.tokens {
			c.tokenSet[t]++
		}
	}
	for _, c := range clusters {
		c.titlePhrase = mostFrequentPhrase(c.slips)
	}
	out := make([]themeCluster, 0, len(clusters))
	for _, c := range clusters {
		out = append(out, *c)
	}
	return out
}

func mostFrequentPhrase(slips []activitySlip) string {
	if len(slips) == 0 {
		return ""
	}
	counts := map[string]int{}
	for _, s := range slips {
		counts[s.phrase]++
	}
	type kv struct {
		k string
		v int
	}
	all := make([]kv, 0, len(counts))
	for k, v := range counts {
		all = append(all, kv{k: k, v: v})
	}
	sort.Slice(all, func(i, j int) bool {
		if all[i].v != all[j].v {
			return all[i].v > all[j].v
		}
		return all[i].k < all[j].k
	})
	return all[0].k
}

func rankThemes(clusters []themeCluster) []YearBriefTheme {
	if len(clusters) == 0 {
		return nil
	}
	now := time.Now().UTC()
	type ranked struct {
		theme YearBriefTheme
		score int
	}
	rk := make([]ranked, 0, len(clusters))
	for _, c := range clusters {
		freq := len(c.slips)
		distinctRepos := map[string]struct{}{}
		monthSet := map[string]int{}
		var prBonus int
		var recencyBoost int
		evidenceSeen := map[string]struct{}{}
		var evidence []string
		for _, s := range c.slips {
			distinctRepos[s.repo] = struct{}{}
			if s.month != "" {
				monthSet[s.month]++
			}
			prBonus += s.kindBonus
			if !s.occurred.IsZero() {
				days := int(now.Sub(s.occurred).Hours() / 24)
				if days < 30 {
					recencyBoost += 2
				} else if days < 90 {
					recencyBoost++
				}
			}
			if _, ok := evidenceSeen[s.phrase]; !ok {
				evidenceSeen[s.phrase] = struct{}{}
				evidence = append(evidence, s.phrase)
			}
		}
		projects := make([]string, 0, len(distinctRepos))
		for r := range distinctRepos {
			projects = append(projects, shortRepoLabel(r))
		}
		sort.Strings(projects)
		months := monthsOrdered(monthSet)
		score := freq + 2*len(distinctRepos) + recencyBoost + prBonus
		strength := "low"
		switch {
		case score >= 8:
			strength = "high"
		case score >= 4:
			strength = "medium"
		}
		title := strings.TrimSpace(c.titlePhrase)
		rk = append(rk, ranked{
			theme: YearBriefTheme{
				Title:        title,
				Evidence:     evidence,
				Projects:     projects,
				MonthsActive: months,
				Strength:     strength,
				Score:        score,
			},
			score: score,
		})
	}
	sort.Slice(rk, func(i, j int) bool {
		if rk[i].score != rk[j].score {
			return rk[i].score > rk[j].score
		}
		return rk[i].theme.Title < rk[j].theme.Title
	})
	if len(rk) > YearBriefMaxThemes {
		filtered := make([]ranked, 0, YearBriefMaxThemes)
		for _, r := range rk {
			if r.theme.Strength == "low" && len(filtered) >= YearBriefMaxThemes {
				continue
			}
			filtered = append(filtered, r)
			if len(filtered) >= YearBriefMaxThemes {
				break
			}
		}
		rk = filtered
	}
	out := make([]YearBriefTheme, 0, len(rk))
	for _, r := range rk {
		out = append(out, r.theme)
	}
	return out
}

func monthsOrdered(set map[string]int) []string {
	if len(set) == 0 {
		return nil
	}
	monthIndex := map[string]int{
		"Jan": 1, "Feb": 2, "Mar": 3, "Apr": 4, "May": 5, "Jun": 6,
		"Jul": 7, "Aug": 8, "Sep": 9, "Oct": 10, "Nov": 11, "Dec": 12,
	}
	out := make([]string, 0, len(set))
	for m := range set {
		out = append(out, m)
	}
	sort.Slice(out, func(i, j int) bool {
		return monthIndex[out[i]] < monthIndex[out[j]]
	})
	return out
}

// capThemeEvidence enforces per-theme cap and total cap (greedy round-robin).
func capThemeEvidence(themes []YearBriefTheme) []YearBriefTheme {
	if len(themes) == 0 {
		return themes
	}
	for i := range themes {
		if len(themes[i].Evidence) > YearBriefMaxEvidencePerTheme {
			themes[i].Evidence = themes[i].Evidence[:YearBriefMaxEvidencePerTheme]
		}
	}
	total := 0
	for _, t := range themes {
		total += len(t.Evidence)
	}
	if total <= YearBriefMaxTotalEvidence {
		return themes
	}
	kept := make([][]string, len(themes))
	for i := range themes {
		kept[i] = make([]string, 0, len(themes[i].Evidence))
	}
	written := 0
	for round := 0; round < YearBriefMaxEvidencePerTheme && written < YearBriefMaxTotalEvidence; round++ {
		for i := range themes {
			if written >= YearBriefMaxTotalEvidence {
				break
			}
			if round < len(themes[i].Evidence) {
				kept[i] = append(kept[i], themes[i].Evidence[round])
				written++
			}
		}
	}
	for i := range themes {
		themes[i].Evidence = kept[i]
	}
	out := make([]YearBriefTheme, 0, len(themes))
	for _, t := range themes {
		if len(t.Evidence) == 0 {
			continue
		}
		out = append(out, t)
	}
	return out
}

func computeDominantArc(themes []YearBriefTheme) string {
	if len(themes) < 1 {
		return ""
	}
	if len(themes) == 1 {
		if themes[0].Strength == "low" {
			return ""
		}
		return themes[0].Title
	}
	top := themes[0]
	second := themes[1]
	if top.Score < 4 {
		return ""
	}
	if float64(top.Score) < 1.5*float64(second.Score) {
		return ""
	}
	switch {
	case len(themes) >= 3:
		return top.Title + " (alongside " + themes[1].Title + " and " + themes[2].Title + ")"
	default:
		return top.Title + " (alongside " + themes[1].Title + ")"
	}
}

func computeTopProjects(slips []activitySlip) []string {
	counts := map[string]int{}
	for _, s := range slips {
		counts[s.repoLabel]++
	}
	type kv struct {
		k string
		v int
	}
	all := make([]kv, 0, len(counts))
	for k, v := range counts {
		all = append(all, kv{k: k, v: v})
	}
	sort.Slice(all, func(i, j int) bool {
		if all[i].v != all[j].v {
			return all[i].v > all[j].v
		}
		return all[i].k < all[j].k
	})
	out := make([]string, 0, YearBriefMaxProjects)
	for _, p := range all {
		out = append(out, p.k)
		if len(out) >= YearBriefMaxProjects {
			break
		}
	}
	return out
}

// computeMinorThreads gathers themes that did not survive the top-N cap, into a compressed list.
func computeMinorThreads(themes []YearBriefTheme, slips []activitySlip) []string {
	covered := map[string]struct{}{}
	for _, t := range themes {
		for _, e := range t.Evidence {
			covered[strings.ToLower(e)] = struct{}{}
		}
	}
	counts := map[string]int{}
	for _, s := range slips {
		if _, ok := covered[strings.ToLower(s.phrase)]; ok {
			continue
		}
		counts[s.phrase]++
	}
	type kv struct {
		k string
		v int
	}
	all := make([]kv, 0, len(counts))
	for k, v := range counts {
		all = append(all, kv{k: k, v: v})
	}
	sort.Slice(all, func(i, j int) bool {
		if all[i].v != all[j].v {
			return all[i].v > all[j].v
		}
		return all[i].k < all[j].k
	})
	out := make([]string, 0, YearBriefMaxMinorThreads)
	for _, p := range all {
		out = append(out, p.k)
		if len(out) >= YearBriefMaxMinorThreads {
			break
		}
	}
	return out
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}
