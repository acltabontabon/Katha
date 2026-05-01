package store

import (
	"context"
	"testing"
	"time"

	"Katha/internal/domain"
)

func TestMemoryChapterRepositoryRecentAndGet(t *testing.T) {
	ctx := context.Background()
	r := NewMemoryChapterRepository()
	tr := domain.TimeRange{
		Preset: domain.RangeWeekly,
		From:   time.Now().Add(-time.Hour),
		To:     time.Now(),
	}
	k := domain.Katha{
		Title: "A", Range: tr, StoryType: "short_note", Summary: "s", Opening: "o",
		Generation: domain.GenerationInfo{
			Provider: "ollama", ModelName: "m",
			Diagnostics: domain.GenerationDiagnostics{},
		},
	}
	if err := r.SaveChapter(ctx, &k, domain.SourceActivityCounts{}); err != nil {
		t.Fatal(err)
	}
	sum, err := r.ListRecentChapters(ctx, 10)
	if err != nil || len(sum) != 1 {
		t.Fatalf("list %v err=%v", sum, err)
	}
	got, err := r.GetChapter(ctx, sum[0].ID)
	if err != nil || got.Title != "A" {
		t.Fatalf("get err=%v title=%q", err, got.Title)
	}
	titles, err := r.RecentChapterTitles(ctx, 5)
	if err != nil || len(titles) != 1 || titles[0] != "A" {
		t.Fatalf("titles %v err=%v", titles, err)
	}
}
