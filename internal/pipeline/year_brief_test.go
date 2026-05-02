package pipeline

import (
	"strings"
	"testing"
	"time"

	"github.com/acltabontabon/katha/internal/domain"
)

func ytdRange(now time.Time) domain.TimeRange {
	from := time.Date(now.Year(), time.January, 1, 0, 0, 0, 0, time.UTC)
	return domain.TimeRange{Preset: domain.RangeYTD, From: from, To: now}
}

func TestBuildYearBrief_DropsLowSignalCommits(t *testing.T) {
	now := time.Now().UTC()
	ra := domain.RangeActivity{
		Range: ytdRange(now),
		Activities: []domain.NormalizedActivity{
			{Repo: "acme/api", Kind: domain.ActivityCommit, Summary: "Merge pull request #42 from feature/x", OccurredAt: now.AddDate(0, -1, 0)},
			{Repo: "acme/api", Kind: domain.ActivityCommit, Summary: "Merge branch 'main' into feature", OccurredAt: now.AddDate(0, -1, 0)},
			{Repo: "acme/api", Kind: domain.ActivityCommit, Summary: "bump react from 18.2.0 to 18.3.0", OccurredAt: now.AddDate(0, -1, 0)},
			{Repo: "acme/api", Kind: domain.ActivityCommit, Summary: "v1.2.3", OccurredAt: now.AddDate(0, -1, 0)},
			{Repo: "acme/api", Kind: domain.ActivityCommit, Summary: "fix lint", OccurredAt: now.AddDate(0, -1, 0)},
			{Repo: "acme/api", Kind: domain.ActivityCommit, Summary: "wip", OccurredAt: now.AddDate(0, -1, 0)},
			{Repo: "acme/api", Kind: domain.ActivityCommit, Summary: "add setup wizard for ollama", OccurredAt: now.AddDate(0, -1, 0)},
			{Repo: "acme/api", Kind: domain.ActivityCommit, Summary: "add github integration flow", OccurredAt: now.AddDate(0, -1, 0)},
		},
	}
	yb, _, diag := BuildYearBrief(ra, "github")
	if diag.RawActivityCount != 8 {
		t.Fatalf("RawActivityCount=%d want 8", diag.RawActivityCount)
	}
	if diag.CleanedCount > 4 {
		t.Fatalf("CleanedCount=%d should drop low-signal commits", diag.CleanedCount)
	}
	for _, theme := range yb.Themes {
		for _, ev := range theme.Evidence {
			low := strings.ToLower(ev)
			if strings.Contains(low, "merge") || strings.Contains(low, "bump") || low == "wip" {
				t.Fatalf("low-signal evidence leaked: %q", ev)
			}
		}
	}
}

func TestBuildYearBrief_ClustersByTokenOverlap(t *testing.T) {
	now := time.Now().UTC()
	ra := domain.RangeActivity{
		Range: ytdRange(now),
		Activities: []domain.NormalizedActivity{
			{Repo: "user/katha", Kind: domain.ActivityCommit, Summary: "add setup wizard with ollama", OccurredAt: now.AddDate(0, 0, -10)},
			{Repo: "user/katha", Kind: domain.ActivityCommit, Summary: "add ollama bootstrapper service", OccurredAt: now.AddDate(0, 0, -8)},
			{Repo: "user/katha", Kind: domain.ActivityCommit, Summary: "improve setup wizard", OccurredAt: now.AddDate(0, 0, -6)},
			{Repo: "user/katha", Kind: domain.ActivityCommit, Summary: "add github integration", OccurredAt: now.AddDate(0, 0, -5)},
			{Repo: "user/litmus", Kind: domain.ActivityCommit, Summary: "add graph view modes", OccurredAt: now.AddDate(0, -1, 0)},
			{Repo: "user/litmus", Kind: domain.ActivityCommit, Summary: "switch to graph view service", OccurredAt: now.AddDate(0, -1, -2)},
		},
	}
	yb, _, _ := BuildYearBrief(ra, "github")
	if len(yb.Themes) == 0 {
		t.Fatalf("expected at least one theme, got 0")
	}
	combinedTitles := strings.ToLower(strings.Join(themeTitles(yb.Themes), " "))
	if !strings.Contains(combinedTitles, "setup") && !strings.Contains(combinedTitles, "ollama") {
		t.Fatalf("expected setup/ollama theme to surface, titles=%v", themeTitles(yb.Themes))
	}
}

func TestBuildYearBrief_CapsTotalEvidence(t *testing.T) {
	now := time.Now().UTC()
	acts := make([]domain.NormalizedActivity, 0, 60)
	for i := 0; i < 30; i++ {
		acts = append(acts, domain.NormalizedActivity{
			Repo: "user/katha", Kind: domain.ActivityCommit,
			Summary:    "add ollama bootstrapper " + uniqueSuffix(i),
			OccurredAt: now.AddDate(0, 0, -i),
		})
	}
	for i := 0; i < 30; i++ {
		acts = append(acts, domain.NormalizedActivity{
			Repo: "user/litmus", Kind: domain.ActivityCommit,
			Summary:    "add graph view " + uniqueSuffix(i),
			OccurredAt: now.AddDate(0, 0, -i),
		})
	}
	ra := domain.RangeActivity{Range: ytdRange(now), Activities: acts}
	yb, _, diag := BuildYearBrief(ra, "github")
	if diag.FinalMaterialCount > YearBriefMaxTotalEvidence {
		t.Fatalf("FinalMaterialCount=%d > cap %d", diag.FinalMaterialCount, YearBriefMaxTotalEvidence)
	}
	if len(yb.Themes) > YearBriefMaxThemes {
		t.Fatalf("len(Themes)=%d > cap %d", len(yb.Themes), YearBriefMaxThemes)
	}
	for _, t2 := range yb.Themes {
		if len(t2.Evidence) > YearBriefMaxEvidencePerTheme {
			t.Fatalf("theme %q evidence=%d > cap %d", t2.Title, len(t2.Evidence), YearBriefMaxEvidencePerTheme)
		}
	}
}

func TestBuildYearBrief_DominantArcOnlyWhenDominant(t *testing.T) {
	now := time.Now().UTC()
	balanced := domain.RangeActivity{
		Range: ytdRange(now),
		Activities: []domain.NormalizedActivity{
			{Repo: "user/katha", Kind: domain.ActivityCommit, Summary: "add setup wizard ollama", OccurredAt: now.AddDate(0, 0, -10)},
			{Repo: "user/katha", Kind: domain.ActivityCommit, Summary: "add setup wizard polish", OccurredAt: now.AddDate(0, 0, -8)},
			{Repo: "user/litmus", Kind: domain.ActivityCommit, Summary: "add graph view modes", OccurredAt: now.AddDate(0, -1, 0)},
			{Repo: "user/litmus", Kind: domain.ActivityCommit, Summary: "improve graph view service", OccurredAt: now.AddDate(0, -1, -2)},
		},
	}
	yb, _, _ := BuildYearBrief(balanced, "github")
	if yb.DominantArc != "" && len(yb.Themes) >= 2 && yb.Themes[0].Score < int(1.5*float64(yb.Themes[1].Score)) {
		t.Fatalf("expected no dominant arc when scores close: %+v", yb)
	}

	dominant := domain.RangeActivity{
		Range: ytdRange(now),
		Activities: []domain.NormalizedActivity{
			{Repo: "user/katha", Kind: domain.ActivityPR, Summary: "add setup wizard ollama", OccurredAt: now.AddDate(0, 0, -1)},
			{Repo: "user/katha", Kind: domain.ActivityPR, Summary: "add setup wizard polish", OccurredAt: now.AddDate(0, 0, -2)},
			{Repo: "user/katha", Kind: domain.ActivityPR, Summary: "improve setup wizard", OccurredAt: now.AddDate(0, 0, -3)},
			{Repo: "user/katha", Kind: domain.ActivityPR, Summary: "tune setup wizard ux", OccurredAt: now.AddDate(0, 0, -4)},
			{Repo: "user/katha", Kind: domain.ActivityPR, Summary: "tighten setup wizard validation", OccurredAt: now.AddDate(0, 0, -5)},
			{Repo: "user/litmus", Kind: domain.ActivityCommit, Summary: "small graph tweak", OccurredAt: now.AddDate(0, -2, 0)},
		},
	}
	ybd, _, _ := BuildYearBrief(dominant, "github")
	if ybd.DominantArc == "" {
		t.Fatalf("expected dominant arc when one theme dominates: %+v", ybd)
	}
}

func TestBuildYearBrief_ToChapterMaterial_ProducesValidFragments(t *testing.T) {
	now := time.Now().UTC()
	ra := domain.RangeActivity{
		Range: ytdRange(now),
		Activities: []domain.NormalizedActivity{
			{Repo: "user/katha", Kind: domain.ActivityCommit, Summary: "add setup wizard ollama", OccurredAt: now.AddDate(0, 0, -10)},
			{Repo: "user/katha", Kind: domain.ActivityCommit, Summary: "improve setup wizard", OccurredAt: now.AddDate(0, 0, -8)},
		},
	}
	yb, _, _ := BuildYearBrief(ra, "github")
	mat := yb.ToChapterMaterial()
	if len(mat.Fragments) == 0 {
		t.Fatalf("expected at least one fragment")
	}
	for _, f := range mat.Fragments {
		if f.Source == "" || f.Label == "" {
			t.Fatalf("fragment missing source/label: %+v", f)
		}
		if len(f.Details) == 0 {
			t.Fatalf("fragment missing details: %+v", f)
		}
	}
}

func TestBuildYearBrief_DeterministicOrdering(t *testing.T) {
	now := time.Now().UTC()
	ra := domain.RangeActivity{
		Range: ytdRange(now),
		Activities: []domain.NormalizedActivity{
			{Repo: "user/katha", Kind: domain.ActivityCommit, Summary: "add setup wizard ollama", OccurredAt: now.AddDate(0, 0, -10)},
			{Repo: "user/katha", Kind: domain.ActivityCommit, Summary: "improve setup wizard", OccurredAt: now.AddDate(0, 0, -8)},
			{Repo: "user/litmus", Kind: domain.ActivityCommit, Summary: "add graph view modes", OccurredAt: now.AddDate(0, 0, -5)},
		},
	}
	a, _, _ := BuildYearBrief(ra, "github")
	b, _, _ := BuildYearBrief(ra, "github")
	if !themeOrderEqual(a.Themes, b.Themes) {
		t.Fatalf("expected deterministic theme order")
	}
}

func themeTitles(ts []YearBriefTheme) []string {
	out := make([]string, 0, len(ts))
	for _, t := range ts {
		out = append(out, t.Title)
	}
	return out
}

func themeOrderEqual(a, b []YearBriefTheme) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i].Title != b[i].Title {
			return false
		}
	}
	return true
}

func uniqueSuffix(i int) string {
	return string(rune('a'+i%26)) + string(rune('a'+(i/26)%26))
}
