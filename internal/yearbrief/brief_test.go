package yearbrief

import (
	"strings"
	"testing"
	"time"

	"github.com/acltabontabon/katha/internal/domain"
)

func TestBuildYearBrief_preservesRangeLabelAndMaterial(t *testing.T) {
	from := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	to := time.Date(2026, 5, 3, 23, 59, 59, 0, time.UTC)
	tr := domain.TimeRange{Preset: domain.RangeYTD, From: from, To: to}
	_, _, wantLabel := domain.ChapterRangePresentation(tr)

	ra := domain.RangeActivity{
		Range: tr,
		Activities: []domain.NormalizedActivity{
			{
				Repo: "acme/api", Kind: domain.ActivityCommit, Summary: "ship rate limiting for public endpoints",
				OccurredAt: time.Date(2026, 3, 15, 12, 0, 0, 0, time.UTC),
			},
			{
				Repo: "acme/api", Kind: domain.ActivityCommit, Summary: "tighten validation on checkout session",
				OccurredAt: time.Date(2026, 3, 20, 12, 0, 0, 0, time.UTC),
			},
			{
				Repo: "acme/web", Kind: domain.ActivityPR, Summary: "dashboard shows usage trends clearly",
				OccurredAt: time.Date(2026, 4, 1, 12, 0, 0, 0, time.UTC),
			},
		},
	}

	yb, src, diag := BuildYearBrief(ra, "github")
	if yb.RangeLabel != wantLabel {
		t.Fatalf("RangeLabel: got %q want %q", yb.RangeLabel, wantLabel)
	}
	if yb.RawActivityCount != 3 {
		t.Fatalf("RawActivityCount: %d", yb.RawActivityCount)
	}
	if src.ScannedSources < 1 || src.Provider != "github" {
		t.Fatalf("src: %+v", src)
	}
	mat := yb.ToChapterMaterial()
	if len(mat.Fragments) < 1 {
		t.Fatalf("expected fragments from material, got %d", len(mat.Fragments))
	}
	if diag.ThemeCount != len(yb.Themes) {
		t.Fatalf("diag.ThemeCount=%d themes=%d", diag.ThemeCount, len(yb.Themes))
	}
	if diag.FinalMaterialCount != len(mat.Fragments) {
		t.Fatalf("diag.FinalMaterialCount=%d fragments=%d", diag.FinalMaterialCount, len(mat.Fragments))
	}
	pb := yb.PromptBlock()
	for _, sub := range []string{"Year Brief", yb.RangeLabel, "acme"} {
		if !strings.Contains(pb, sub) {
			t.Fatalf("prompt block missing %q: %q", sub, pb)
		}
	}
}
