package quality

import (
	"strings"
	"testing"
	"time"

	"github.com/acltabontabon/katha/internal/domain"
)

// Stateless contract: prior chapter closing lines must not influence
// validation. A closing that exactly matches a hypothetical prior chapter is
// accepted, as long as the intrinsic rules pass.
func TestValidateClosing_doesNotConsultPriorChapters(t *testing.T) {
	line := "Setup wizard became the seam between Katha and Ollama after the first run started to feel obvious."
	tr := domain.TimeRange{Preset: domain.RangeWeekly, From: time.Date(2026, 4, 7, 0, 0, 0, 0, time.UTC), To: time.Date(2026, 4, 13, 0, 0, 0, 0, time.UTC)}
	frags := []domain.MaterialFragment{{Source: "acme/katha", Label: "Katha", Details: []string{"setup wizard", "Ollama"}}}
	thread := domain.MaterialThread{Label: "Katha", Summary: "Local Katha setup."}
	ch := domain.ChapterNarrative{
		Title:       "Wizard Edges",
		OpeningLine: "I kept circling the same seam in Katha setup this week.",
		ClosingLine: ptr(line),
		CarryForward: &domain.ChapterCarryForward{
			Version:     domain.CarryForwardVersionV2,
			OneSentence: "A different panoramic sentence about Katha and weekly edges.",
		},
	}
	iss := ValidateGeneratedChapter(ch, thread, frags, "chapter", SimilarityRelaxContext{}, nil)
	for _, msg := range iss.ClosingLine {
		if strings.Contains(msg, "duplicate") || strings.Contains(msg, "recent") {
			t.Fatalf("validator should not reference prior chapters, got: %v", iss.ClosingLine)
		}
	}
	_ = tr
}

func TestValidateClosing_monthlyWordingRejectedOutsideMonthlyArc(t *testing.T) {
	line := "The month was short but dense with Katha setup work and Ollama edges I could not ignore this whole week."
	ch := domain.ChapterNarrative{
		Title:       "Weekly edges title",
		OpeningLine: "I treated the week as a narrow band of fixes and surprises.",
		ClosingLine: ptr(line),
		CarryForward: &domain.ChapterCarryForward{
			Version:     domain.CarryForwardVersionV2,
			OneSentence: "A different panoramic sentence about Katha and weekly edges.",
		},
	}
	frags := []domain.MaterialFragment{{Source: "acme/katha", Label: "Katha", Details: []string{"Ollama"}}}
	thread := domain.MaterialThread{Label: "Katha", Summary: "Katha Ollama setup"}
	iss := ValidateGeneratedChapter(ch, thread, frags, "chapter", SimilarityRelaxContext{}, nil)
	found := false
	for _, m := range iss.ClosingLine {
		if m != "" {
			found = true
			break
		}
	}
	if !found {
		t.Fatal("expected monthly wording rejection for non-monthly_arc mode")
	}
}

func TestApplyClosingLineOptionalDrop_clearsWhenInvalid(t *testing.T) {
	line := "The month was a mix of paths, puzzles, and quiet shaping."
	ch := domain.ChapterNarrative{
		ClosingLine: ptr(line),
		CarryForward: &domain.ChapterCarryForward{
			Version: domain.CarryForwardVersionV2,
		},
	}
	diag := domain.GenerationDiagnostics{}
	thread := domain.MaterialThread{Label: "x", Summary: "y"}
	frags := []domain.MaterialFragment{{Source: "acme/z", Label: "z"}}
	ApplyClosingLineOptionalDrop(&ch, &diag, thread, frags, "chapter", SimilarityRelaxContext{}, nil)
	if ch.ClosingLine != nil {
		t.Fatal("expected closingLine cleared")
	}
	if len(diag.OptionalFieldsDropped) != 1 || diag.OptionalFieldsDropped[0] != "closingLine" {
		t.Fatalf("expected OptionalFieldsDropped closingLine, got %#v", diag.OptionalFieldsDropped)
	}
}

func ptr(s string) *string { return &s }
