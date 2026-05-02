package yearbrief

import (
	"fmt"
	"strings"

	"github.com/acltabontabon/katha/internal/domain"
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

type YearBrief struct {
	RangeLabel       string
	RawActivityCount int
	SourceCount      int
	Themes           []YearBriefTheme
	TopProjects      []string
	MinorThreads     []string
	DominantArc      string
}

func BuildYearBrief(ra domain.RangeActivity, provider string) (YearBrief, domain.ChapterSourceTouched, YearBriefDiagnostics) {
	return YearBrief{}, domain.ChapterSourceTouched{}, YearBriefDiagnostics{}
}

func (yb YearBrief) ToChapterMaterial() domain.ChapterMaterial {
	return domain.ChapterMaterial{}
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
