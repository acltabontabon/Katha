package pipeline

import (
	"strings"
	"testing"
)

func TestCompactStage3PayloadForBudget(t *testing.T) {
	var prep preparedInput
	prep.DateRange.From = "2026-01-01"
	prep.DateRange.To = "2026-01-31"
	prep.ActivitySummary.Total = 120
	prep.ActivitySummary.Commits = 100
	prep.ActivitySummary.PRs = 5
	prep.ActivitySummary.Issues = 10
	prep.ActivitySummary.RepoSize = 12
	for i := 0; i < 8; i++ {
		prep.TopRepositories = append(prep.TopRepositories, struct {
			Repo          string `json:"repo"`
			ActivityCount int    `json:"activityCount"`
		}{
			Repo:          "org/repo-" + string(rune('A'+i)),
			ActivityCount: 50 - i,
		})
	}
	var stage1 []repoInterpretation
	for i := 0; i < 8; i++ {
		ev := make([]string, 12)
		for j := range ev {
			ev[j] = strings.Repeat("x", 120) + " commit " + string(rune('0'+j%10))
		}
		stage1 = append(stage1, repoInterpretation{
			Repo:                prep.TopRepositories[i].Repo,
			PlainEnglishSummary: strings.Repeat("summary ", 200),
			Themes:              []string{"t1", "t2"},
			Evidence:            ev,
		})
	}
	var stage2 crossRepoSynthesis
	stage2.PeriodSummary = strings.Repeat("period ", 2000)
	stage2.DominantThemes = []string{"a", "b", "c", "d", "e", "f", "g", "h", "i", "j"}
	for i := 0; i < 6; i++ {
		for j := 0; j < 8; j++ {
			stage2.KeyMoments = append(stage2.KeyMoments, strings.Repeat("m", 80))
		}
	}
	jsonBudget := 800
	raw, ev, topN, before, after := compactStage3PayloadForBudget(prep, stage1, stage2, jsonBudget)
	if len(raw) > jsonBudget {
		t.Fatalf("payload len=%d want <= %d", len(raw), jsonBudget)
	}
	if topN > 3 {
		t.Fatalf("topN=%d want <=3", topN)
	}
	if ev > 6 {
		t.Fatalf("evidence lines=%d want <=6", ev)
	}
	if before <= after {
		t.Fatalf("expected compaction shrink: before=%d after=%d", before, after)
	}
}
