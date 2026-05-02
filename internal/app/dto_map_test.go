package app

import (
	"strings"
	"testing"
	"time"

	"github.com/acltabontabon/katha/internal/domain"
)

func TestToDTO_mapsChapterRangeFromDomain(t *testing.T) {
	from := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	to := time.Date(2026, 5, 3, 12, 0, 0, 0, time.UTC)
	tr := domain.TimeRange{Preset: domain.RangeYTD, From: from, To: to}
	wantStart, wantEnd, wantLabel := domain.ChapterRangePresentation(tr)

	dto := toDTO(domain.Katha{
		CreatedAt: time.Date(2026, 5, 3, 10, 0, 0, 0, time.UTC),
		Range:     tr,
		Source:    domain.ChapterSourceTouched{Provider: "github", MainSources: 2, SmallerTouches: 1, ScannedSources: 4},
		Chapter:   domain.ChapterNarrative{Title: "Y", OpeningLine: "o", Body: []string{"p1. Two."}},
		Material: domain.ChapterMaterial{
			Fragments: []domain.MaterialFragment{{Source: "a/b", Label: "b", Details: []string{"x y"}}},
			Thread:    domain.MaterialThread{Label: "L", Summary: "S"},
		},
		Generation: domain.GenerationInfo{
			Provider: "ollama", ModelName: "m",
			Diagnostics: domain.GenerationDiagnostics{},
		},
	})

	if dto.Range.Start != wantStart || dto.Range.End != wantEnd || dto.Range.Label != wantLabel {
		t.Fatalf("Range DTO: start=%q end=%q label=%q want start=%q end=%q label=%q",
			dto.Range.Start, dto.Range.End, dto.Range.Label, wantStart, wantEnd, wantLabel)
	}
	if dto.Range.Preset != "ytd" {
		t.Fatalf("preset: %q", dto.Range.Preset)
	}
}

func TestOllamaGenerationSuggestedAction_storyIncompleteCopy(t *testing.T) {
	t.Parallel()
	msg := ollamaGenerationSuggestedAction("story_incomplete")
	low := strings.ToLower(msg)
	if strings.Contains(low, "opening") || strings.Contains(low, "narrative summary") {
		t.Fatalf("copy should not frame opening or narrative summary as required: %q", msg)
	}
}
