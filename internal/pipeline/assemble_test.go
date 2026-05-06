package pipeline

import (
	"testing"
	"time"

	"github.com/acltabontabon/katha/internal/domain"
)

func TestAssemblePersistedKatha_setsRangeSourceAndGeneration(t *testing.T) {
	from := time.Date(2026, 4, 1, 0, 0, 0, 0, time.UTC)
	to := time.Date(2026, 4, 7, 0, 0, 0, 0, time.UTC)
	ra := domain.RangeActivity{
		Range: domain.TimeRange{Preset: domain.RangeWeekly, From: from, To: to},
	}
	ch := domain.ChapterNarrative{Title: "T", OpeningLine: "o", Body: []string{"p1. Two."}}
	mat := domain.ChapterMaterial{
		Fragments: []domain.MaterialFragment{{Source: "org/r", Label: "r", Details: []string{"alpha beta"}}},
		Thread:    domain.MaterialThread{Label: "shape", Summary: "S."},
	}
	src := domain.ChapterSourceTouched{Provider: "github", MainSources: 1, SmallerTouches: 0, ScannedSources: 1}
	diag := domain.GenerationDiagnostics{
		Provider:  "ollama",
		ModelName: "llama3",
		Endpoint:  "http://127.0.0.1:11434",
	}

	k := AssemblePersistedKatha(ra, ch, mat, src, diag)

	if !k.Range.From.Equal(from) || !k.Range.To.Equal(to) {
		t.Fatalf("Range: got %+v want From=%v To=%v", k.Range, from, to)
	}
	if k.Source.Provider != "github" || k.Source.MainSources != 1 {
		t.Fatalf("Source: %+v", k.Source)
	}
	if k.Generation.Provider != "ollama" || k.Generation.ModelName != "llama3" {
		t.Fatalf("Generation: %+v", k.Generation)
	}
	if k.Generation.Endpoint != diag.Endpoint {
		t.Fatalf("Endpoint: got %q", k.Generation.Endpoint)
	}
	if k.Generation.Diagnostics.Provider != "ollama" {
		t.Fatalf("nested diagnostics: %+v", k.Generation.Diagnostics)
	}
}
