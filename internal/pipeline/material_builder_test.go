package pipeline

import (
	"testing"
	"time"

	"Katha/internal/domain"
)

func TestBuildChapterMaterial_GroupsByRepoAndCountsSources(t *testing.T) {
	now := time.Now().UTC()
	ra := domain.RangeActivity{
		Range: domain.TimeRange{
			Preset: domain.RangeWeekly,
			From:   now.Add(-7 * 24 * time.Hour),
			To:     now,
		},
		Activities: []domain.NormalizedActivity{
			{Repo: "acme/api", Kind: domain.ActivityCommit, Summary: "ship rate limiting for public endpoints"},
			{Repo: "acme/api", Kind: domain.ActivityCommit, Summary: "tighten validation on checkout session"},
			{Repo: "acme/web", Kind: domain.ActivityPR, Summary: "dashboard shows usage trends clearly"},
		},
	}
	mat, src := BuildChapterMaterial(ra, "github")
	if src.Provider != "github" {
		t.Fatalf("provider %q", src.Provider)
	}
	if src.ScannedSources != 2 {
		t.Fatalf("ScannedSources=%d want 2", src.ScannedSources)
	}
	if len(mat.Fragments) < 1 {
		t.Fatalf("expected at least one fragment, got %d", len(mat.Fragments))
	}
	if mat.Thread.Label == "" || mat.Thread.Summary == "" {
		t.Fatalf("thread should be populated: %#v", mat.Thread)
	}
}
