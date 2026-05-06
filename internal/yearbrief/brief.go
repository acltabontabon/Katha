package yearbrief

import (
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/acltabontabon/katha/internal/domain"
	"github.com/acltabontabon/katha/internal/material"
)

type YearBriefDiagnostics struct {
	ThemeCount         int
	FinalMaterialCount int
}

type YearBriefTheme struct {
	Title        string
	Evidence     []string
	Projects     []string
	MonthsActive []string
	Strength     string
}

// YearBrief is a deterministic compression of year-to-date activity for the writer prompt.
type YearBrief struct {
	RangeLabel       string
	RawActivityCount int
	SourceCount      int
	Themes           []YearBriefTheme
	TopProjects      []string
	MinorThreads     []string
	DominantArc      string

	// chapterMaterial is the same bucketing used for non-YTD chapters; persisted with the chapter.
	chapterMaterial domain.ChapterMaterial
}

func BuildYearBrief(ra domain.RangeActivity, provider string) (YearBrief, domain.ChapterSourceTouched, YearBriefDiagnostics) {
	mat, src := material.BuildChapterMaterial(ra, provider)
	_, _, rangeLabel := domain.ChapterRangePresentation(ra.Range)

	mainRepos := map[string]struct{}{}
	for _, f := range mat.Fragments {
		mainRepos[f.Source] = struct{}{}
	}

	var themes []YearBriefTheme
	for _, f := range mat.Fragments {
		evidence := append([]string(nil), f.Details...)
		if len(evidence) > 4 {
			evidence = evidence[:4]
		}
		strength := "medium"
		if len(f.Details) >= 3 {
			strength = "high"
		} else if len(f.Details) == 0 {
			strength = "low"
		}
		themes = append(themes, YearBriefTheme{
			Title:        f.Label,
			Evidence:     evidence,
			Projects:     []string{f.Source},
			MonthsActive: monthsActiveForRepo(ra, f.Source),
			Strength:     strength,
		})
	}

	topProjects := make([]string, 0, len(mat.Fragments))
	for _, f := range mat.Fragments {
		topProjects = append(topProjects, f.Source)
	}

	var minor []string
	seenMinor := map[string]struct{}{}
	for _, a := range ra.Activities {
		repo := strings.TrimSpace(a.Repo)
		if repo == "" {
			continue
		}
		if _, ok := mainRepos[repo]; ok {
			continue
		}
		if _, ok := seenMinor[repo]; ok {
			continue
		}
		seenMinor[repo] = struct{}{}
		minor = append(minor, repo)
	}
	sort.Strings(minor)

	dominantArc := ""
	if len(themes) > 0 && strings.TrimSpace(themes[0].Title) != "" {
		dominantArc = fmt.Sprintf("%s was the strongest thread in this window.", themes[0].Title)
	}

	yb := YearBrief{
		RangeLabel:       rangeLabel,
		RawActivityCount: len(ra.Activities),
		SourceCount:      src.ScannedSources,
		Themes:           themes,
		TopProjects:      topProjects,
		MinorThreads:     minor,
		DominantArc:      dominantArc,
		chapterMaterial:  mat,
	}
	diag := YearBriefDiagnostics{
		ThemeCount:         len(yb.Themes),
		FinalMaterialCount: len(mat.Fragments),
	}
	return yb, src, diag
}

func monthsActiveForRepo(ra domain.RangeActivity, repo string) []string {
	type monthKey struct {
		y int
		m int
	}
	seen := map[monthKey]struct{}{}
	for _, a := range ra.Activities {
		if strings.TrimSpace(a.Repo) != repo {
			continue
		}
		t := a.OccurredAt.UTC()
		if t.IsZero() {
			continue
		}
		seen[monthKey{t.Year(), int(t.Month())}] = struct{}{}
	}
	var keys []monthKey
	for k := range seen {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool {
		if keys[i].y != keys[j].y {
			return keys[i].y < keys[j].y
		}
		return keys[i].m < keys[j].m
	})
	out := make([]string, 0, len(keys))
	for _, k := range keys {
		t := time.Date(k.y, time.Month(k.m), 1, 0, 0, 0, 0, time.UTC)
		out = append(out, strings.ToUpper(t.Format("Jan")))
	}
	return out
}

func (yb YearBrief) ToChapterMaterial() domain.ChapterMaterial {
	return yb.chapterMaterial
}

func (yb YearBrief) PromptBlock() string {
	var b strings.Builder
	b.WriteString("Year Brief (deterministic compression of the year's activity):\n")
	b.WriteString(fmt.Sprintf("Range: %s\n", yb.RangeLabel))
	b.WriteString(fmt.Sprintf("Raw activity scanned: %d\n", yb.RawActivityCount))
	b.WriteString(fmt.Sprintf("Sources: %d\n", yb.SourceCount))
	if strings.TrimSpace(yb.DominantArc) != "" {
		b.WriteString("\nDominant arc:\n")
		b.WriteString(yb.DominantArc)
		b.WriteString("\n")
	}
	if len(yb.Themes) > 0 {
		b.WriteString("\nTop themes (ranked):\n")
		for i, t := range yb.Themes {
			b.WriteString(fmt.Sprintf("%d. %s (strength: %s)\n", i+1, t.Title, t.Strength))
			if len(t.Evidence) > 0 {
				b.WriteString("   Evidence: ")
				b.WriteString(strings.Join(t.Evidence, "; "))
				b.WriteString("\n")
			}
			if len(t.Projects) > 0 {
				b.WriteString("   Projects: ")
				b.WriteString(strings.Join(t.Projects, ", "))
				b.WriteString("\n")
			}
			if len(t.MonthsActive) > 0 {
				b.WriteString("   Months active: ")
				b.WriteString(strings.Join(t.MonthsActive, ", "))
				b.WriteString("\n")
			}
		}
	}
	if len(yb.TopProjects) > 0 {
		b.WriteString("\nTop projects: ")
		b.WriteString(strings.Join(yb.TopProjects, ", "))
		b.WriteString("\n")
	}
	if len(yb.MinorThreads) > 0 {
		b.WriteString("\nMinor threads (do not focus on these): ")
		b.WriteString(strings.Join(yb.MinorThreads, "; "))
		b.WriteString("\n")
	}
	b.WriteString("\nInstruction: Do not mention every thread. Focus on the strongest 2–4 themes from the brief.\n")
	return b.String()
}
