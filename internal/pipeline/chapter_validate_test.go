package pipeline

import (
	"testing"

	"Katha/internal/domain"
)

func strPtr(s string) *string { return &s }

func TestValidateGeneratedChapter_AcceptsGroundedChapter(t *testing.T) {
	ch := domain.ChapterNarrative{
		Number:      1,
		Title:       "Shipping careful rate limits",
		OpeningLine: "I spent this stretch tightening edges on our public API.",
		Body: []string{
			"I moved between concrete surfaces on the public api without forcing one big release arc. The work stayed deliberate.",
			"The pattern I noticed was how small guardrails change what feels safe. I kept revisiting rate limits on the same endpoints anyway.",
		},
		ClosingLine: strPtr("Edges before headlines"),
		Tags:        []string{"rate limits", "public api"},
	}
	thread := domain.MaterialThread{
		Label:   "Care at the boundary",
		Summary: "Across the slips, the recurring theme was patience at the boundary before adding more surface area.",
	}
	frags := []domain.MaterialFragment{
		{Source: "acme/api", Label: "api", Details: []string{"rate limiting polish"}},
	}
	iss := ValidateGeneratedChapter(ch, thread, frags, nil, nil, nil)
	if iss.any() {
		t.Fatalf("unexpected issues: %+v", iss)
	}
}

func TestValidateGeneratedChapter_FlagsBannedTitlePrefix(t *testing.T) {
	ch := domain.ChapterNarrative{
		Number:      1,
		Title:       "A chapter of shipping things",
		OpeningLine: "I spent this stretch on careful API work.",
		Body: []string{
			"I moved between concrete surfaces on the public api without forcing one big release arc. The work stayed deliberate.",
			"The pattern I noticed was how small guardrails change what feels safe. I kept revisiting rate limits on the same endpoints anyway.",
		},
		ClosingLine: strPtr("Edges before headlines"),
		Tags:        []string{"rate limits", "public api"},
	}
	thread := domain.MaterialThread{
		Label:   "Care at the boundary",
		Summary: "Across the slips, the recurring theme was patience at the boundary before adding more surface area.",
	}
	frags := []domain.MaterialFragment{
		{Source: "acme/api", Label: "api", Details: []string{"rate limiting polish"}},
	}
	iss := ValidateGeneratedChapter(ch, thread, frags, nil, nil, nil)
	if len(iss.Title) == 0 {
		t.Fatal("expected title issues")
	}
}
