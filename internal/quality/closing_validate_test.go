package quality

import (
	"strings"
	"testing"
	"time"

	"github.com/acltabontabon/katha/internal/domain"
)

func TestValidateClosing_duplicateAcrossDifferentRangePreset(t *testing.T) {
	line := "Concrete line for overlap test here in Katha setup work today again"
	fromM := time.Date(2026, 4, 1, 0, 0, 0, 0, time.UTC)
	toM := time.Date(2026, 4, 30, 0, 0, 0, 0, time.UTC)
	fromW := time.Date(2026, 4, 7, 0, 0, 0, 0, time.UTC)
	toW := time.Date(2026, 4, 13, 0, 0, 0, 0, time.UTC)
	recent := []domain.RecentChapterDedup{{
		ClosingLine:     line,
		RangePreset:     domain.RangeMonthly,
		RangeStart:      fromM.UTC().Format(time.RFC3339Nano),
		RangeEnd:        toM.UTC().Format(time.RFC3339Nano),
		MaterialSources: []string{"acme/katha"},
	}}
	tr := domain.TimeRange{Preset: domain.RangeWeekly, From: fromW, To: toW}
	frags := []domain.MaterialFragment{{Source: "acme/katha", Label: "Katha"}}
	ch := domain.ChapterNarrative{
		Title:       "Overlap test chapter title",
		OpeningLine: "I kept circling the same seam in Katha setup this week.",
		ClosingLine: ptr(line),
		CarryForward: &domain.ChapterCarryForward{
			Version:     domain.CarryForwardVersionV2,
			OneSentence: "Different panoramic sentence about Katha and weekly edges.",
		},
	}
	thread := domain.MaterialThread{Label: "Katha", Summary: "Work on Katha."}
	iss := ValidateGeneratedChapter(ch, thread, frags, nil, nil, nil, recent, tr, "chapter", SimilarityRelaxContext{}, nil)
	if len(iss.ClosingLine) == 0 {
		t.Fatal("expected duplicate closingLine issue for different range/preset")
	}
}

func TestValidateClosing_monthlyWordingRejectedOutsideMonthlyArc(t *testing.T) {
	line := "The month was short but dense with Katha setup work and Ollama edges I could not ignore this whole week."
	tr := domain.TimeRange{Preset: domain.RangeWeekly, From: time.Now(), To: time.Now().Add(6 * 24 * time.Hour)}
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
	iss := ValidateGeneratedChapter(ch, thread, frags, nil, nil, nil, nil, tr, "chapter", SimilarityRelaxContext{}, nil)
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

func TestValidateClosing_sameChapterIdentityAllowsDuplicateClosing(t *testing.T) {
	line := "Allowed repeat for same chapter identity with Katha setup work spanning the full monthly range here."
	from := time.Date(2026, 4, 1, 0, 0, 0, 0, time.UTC)
	to := time.Date(2026, 4, 30, 0, 0, 0, 0, time.UTC)
	tr := domain.TimeRange{Preset: domain.RangeMonthly, From: from, To: to}
	frags := []domain.MaterialFragment{{Source: "acme/katha"}}
	recent := []domain.RecentChapterDedup{{
		ClosingLine:     line,
		RangePreset:     domain.RangeMonthly,
		RangeStart:      from.UTC().Format(time.RFC3339Nano),
		RangeEnd:        to.UTC().Format(time.RFC3339Nano),
		MaterialSources: []string{"acme/katha"},
	}}
	ch := domain.ChapterNarrative{
		Title:       "April arc title",
		OpeningLine: "The month kept returning me to the same few seams in Katha.",
		ClosingLine: ptr(line),
		CarryForward: &domain.ChapterCarryForward{
			Version:     domain.CarryForwardVersionV2,
			OneSentence: "A different panoramic sentence about the month.",
		},
	}
	thread := domain.MaterialThread{Label: "Katha", Summary: "Summary about Katha repo."}
	iss := ValidateGeneratedChapter(ch, thread, frags, nil, nil, nil, recent, tr, "monthly_arc", SimilarityRelaxContext{}, nil)
	for _, msg := range iss.ClosingLine {
		if msg != "" && strings.Contains(msg, "duplicate") {
			t.Fatalf("same chapter identity should allow same closingLine, got: %v", iss.ClosingLine)
		}
	}
}

func TestApplyClosingLineOptionalDrop_clearsWhenInvalid(t *testing.T) {
	line := "The month was a mix of paths, puzzles, and quiet shaping."
	tr := domain.TimeRange{Preset: domain.RangeWeekly, From: time.Now(), To: time.Now().Add(6 * 24 * time.Hour)}
	ch := domain.ChapterNarrative{
		ClosingLine: ptr(line),
		CarryForward: &domain.ChapterCarryForward{
			Version: domain.CarryForwardVersionV2,
		},
	}
	diag := domain.GenerationDiagnostics{}
	thread := domain.MaterialThread{Label: "x", Summary: "y"}
	frags := []domain.MaterialFragment{{Source: "acme/z", Label: "z"}}
	ApplyClosingLineOptionalDrop(&ch, &diag, thread, frags, nil, nil, nil, nil, tr, "chapter", SimilarityRelaxContext{}, nil)
	if ch.ClosingLine != nil {
		t.Fatal("expected closingLine cleared")
	}
	if len(diag.OptionalFieldsDropped) != 1 || diag.OptionalFieldsDropped[0] != "closingLine" {
		t.Fatalf("expected OptionalFieldsDropped closingLine, got %#v", diag.OptionalFieldsDropped)
	}
}

func TestValidateClosing_distinctLinesNoDuplicateIssue(t *testing.T) {
	recent := []domain.RecentChapterDedup{{
		ClosingLine:     "First distilled line about Katha.",
		RangePreset:     domain.RangeMonthly,
		RangeStart:      time.Date(2026, 4, 1, 0, 0, 0, 0, time.UTC).Format(time.RFC3339Nano),
		RangeEnd:        time.Date(2026, 4, 30, 0, 0, 0, 0, time.UTC).Format(time.RFC3339Nano),
		MaterialSources: []string{"acme/katha"},
	}}
	fromW := time.Date(2026, 4, 7, 0, 0, 0, 0, time.UTC)
	toW := time.Date(2026, 4, 13, 0, 0, 0, 0, time.UTC)
	tr := domain.TimeRange{Preset: domain.RangeWeekly, From: fromW, To: toW}
	frags := []domain.MaterialFragment{{Source: "acme/katha", Label: "Katha"}}
	line := "Setup wizard became the seam between Katha and Ollama."
	ch := domain.ChapterNarrative{
		ClosingLine: ptr(line),
		CarryForward: &domain.ChapterCarryForward{
			Version:     domain.CarryForwardVersionV2,
			OneSentence: "Different sentence.",
		},
	}
	thread := domain.MaterialThread{Label: "Katha", Summary: "Katha local writer."}
	iss := ValidateGeneratedChapter(ch, thread, frags, nil, nil, nil, recent, tr, "chapter", SimilarityRelaxContext{}, nil)
	for _, msg := range iss.ClosingLine {
		if msg != "" && (strings.Contains(msg, "duplicate") || strings.Contains(msg, "similar")) {
			t.Fatalf("unexpected duplicate/similar issue: %v", iss.ClosingLine)
		}
	}
}

func ptr(s string) *string { return &s }
