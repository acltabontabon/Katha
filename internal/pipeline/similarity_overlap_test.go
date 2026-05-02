package pipeline

import (
	"testing"
	"time"

	"github.com/acltabontabon/katha/internal/domain"
)

func TestRangeOverlapFraction_identical(t *testing.T) {
	from := time.Date(2025, 3, 1, 0, 0, 0, 0, time.UTC)
	to := time.Date(2025, 3, 8, 0, 0, 0, 0, time.UTC)
	curDur := to.Sub(from)
	got := rangeOverlapFraction(from, to, curDur, from.Format(time.RFC3339), to.Format(time.RFC3339))
	if got < 0.99 {
		t.Fatalf("expected ~1 overlap, got %v", got)
	}
}

func TestRangeOverlapFraction_encompassing(t *testing.T) {
	innerFrom := time.Date(2025, 3, 2, 0, 0, 0, 0, time.UTC)
	innerTo := time.Date(2025, 3, 5, 0, 0, 0, 0, time.UTC)
	outerFrom := time.Date(2025, 3, 1, 0, 0, 0, 0, time.UTC)
	outerTo := time.Date(2025, 3, 10, 0, 0, 0, 0, time.UTC)
	curDur := innerTo.Sub(innerFrom)
	// Recent is outer; current is inner — fraction is inner/inner = 1 vs outer shorter? min(inner, outer) = inner
	got := rangeOverlapFraction(innerFrom, innerTo, curDur, outerFrom.Format(time.RFC3339), outerTo.Format(time.RFC3339))
	if got < 0.99 {
		t.Fatalf("expected full coverage of shorter range, got %v", got)
	}
}

func TestRangeOverlapFraction_disjoint(t *testing.T) {
	a0 := time.Date(2025, 3, 1, 0, 0, 0, 0, time.UTC)
	a1 := time.Date(2025, 3, 2, 0, 0, 0, 0, time.UTC)
	b0 := time.Date(2025, 4, 1, 0, 0, 0, 0, time.UTC)
	b1 := time.Date(2025, 4, 2, 0, 0, 0, 0, time.UTC)
	curDur := a1.Sub(a0)
	got := rangeOverlapFraction(a0, a1, curDur, b0.Format(time.RFC3339), b1.Format(time.RFC3339))
	if got != 0 {
		t.Fatalf("expected 0, got %v", got)
	}
}

func TestRangeOverlapFraction_half(t *testing.T) {
	// Current: 4 days; recent: last 2 days overlap → intersection 2 / min(4,4)=0.5 if same length windows
	curFrom := time.Date(2025, 3, 1, 0, 0, 0, 0, time.UTC)
	curTo := time.Date(2025, 3, 5, 0, 0, 0, 0, time.UTC)
	oldFrom := time.Date(2025, 3, 3, 0, 0, 0, 0, time.UTC)
	oldTo := time.Date(2025, 3, 7, 0, 0, 0, 0, time.UTC)
	curDur := curTo.Sub(curFrom)
	got := rangeOverlapFraction(curFrom, curTo, curDur, oldFrom.Format(time.RFC3339), oldTo.Format(time.RFC3339))
	// intersection Mar3-Mar5 = 2d, min(cur,old)=4d → 0.5
	if got < 0.49 || got > 0.51 {
		t.Fatalf("expected ~0.5 overlap, got %v", got)
	}
}

func TestMaterialSourceJaccard(t *testing.T) {
	a := []string{"repo/a", "repo/b"}
	b := []string{"repo/a", "repo/c"}
	// inter=1, union=3
	got := materialSourceJaccard(a, b)
	want := 1.0 / 3.0
	if got < want-1e-6 || got > want+1e-6 {
		t.Fatalf("got %v want %v", got, want)
	}
}

func TestComputeSimilarityRelaxContext_byMaterial(t *testing.T) {
	tr := domain.TimeRange{From: time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC), To: time.Date(2025, 1, 2, 0, 0, 0, 0, time.UTC)}
	frags := []domain.MaterialFragment{{Source: "org/foo"}}
	recent := []domain.RecentChapterDedup{{
		RangeStart:      time.Date(2024, 6, 1, 0, 0, 0, 0, time.UTC).Format(time.RFC3339),
		RangeEnd:        time.Date(2024, 6, 2, 0, 0, 0, 0, time.UTC).Format(time.RFC3339),
		MaterialSources: []string{"org/foo"},
	}}
	ctx := ComputeSimilarityRelaxContext(tr, frags, recent)
	if !ctx.RelaxRecentSimilarity {
		t.Fatal("expected relax due to material Jaccard 1.0")
	}
	if ctx.MaterialOverlapMax < 0.99 {
		t.Fatalf("MaterialOverlapMax=%v", ctx.MaterialOverlapMax)
	}
}

func TestComputeSimilarityRelaxContext_byRange(t *testing.T) {
	from := time.Date(2025, 3, 1, 0, 0, 0, 0, time.UTC)
	to := time.Date(2025, 3, 8, 0, 0, 0, 0, time.UTC)
	tr := domain.TimeRange{From: from, To: to}
	ctx := ComputeSimilarityRelaxContext(tr, nil, []domain.RecentChapterDedup{{
		RangeStart: from.Add(48 * time.Hour).Format(time.RFC3339),
		RangeEnd:   to.Format(time.RFC3339),
	}})
	// Overlap ~5 days on current 7d, recent 5d → intersection 5 / min(7,5)=1.0
	if !ctx.RelaxRecentSimilarity {
		t.Fatal("expected relax due to range overlap")
	}
}
