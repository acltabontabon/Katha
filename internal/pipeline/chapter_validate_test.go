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
	iss := ValidateGeneratedChapter(ch, thread, frags, nil, nil, nil, "chapter")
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
	iss := ValidateGeneratedChapter(ch, thread, frags, nil, nil, nil, "chapter")
	if len(iss.Title) == 0 {
		t.Fatal("expected title issues")
	}
}

func TestValidateGeneratedChapter_AcceptsCarryForward(t *testing.T) {
	cf := &domain.ChapterCarryForward{
		Summary: "I tightened rate limits on the public API and kept the changes reviewable.",
		TalkingPoints: []string{
			"I reworked rate limiting on the public API so bursts fail closed without surprising callers.",
			"I left breadcrumbs in the review thread so the next change could pick up the same constraints.",
		},
		Evidence: []domain.ChapterEvidenceGroup{
			{Label: "rate limiting polish", Items: []string{"rate limiting polish"}},
		},
		Takeaway:   "Most of the stretch was guardrail work, but it made the edge feel safer to ship.",
		NextThread: "I want to line up the same discipline on the internal admin routes before expanding surface area.",
	}
	ch := domain.ChapterNarrative{
		Number:       1,
		Title:        "Shipping careful rate limits",
		OpeningLine:  "I spent this stretch tightening edges on our public API.",
		Body:         []string{"First paragraph about public api and rate limits with enough sentences here. Second sentence stays concrete about endpoints.", "Third paragraph about patterns on the public api here. Fourth sentence ties back to rate limiting polish."},
		ClosingLine:  strPtr("Edges before headlines"),
		Tags:         []string{"rate limits", "public api"},
		CarryForward: cf,
	}
	thread := domain.MaterialThread{Label: "api", Summary: cf.Summary}
	frags := []domain.MaterialFragment{
		{Source: "acme/api", Label: "api", Details: []string{"rate limiting polish"}},
	}
	iss := ValidateGeneratedChapter(ch, thread, frags, nil, nil, nil, "chapter")
	if iss.any() {
		t.Fatalf("unexpected issues: %+v", iss)
	}
}

func TestValidateGeneratedChapter_AcceptsCarryForwardSummaryOnly(t *testing.T) {
	cf := &domain.ChapterCarryForward{
		Summary: "I tightened rate limits on the public API and kept the changes reviewable.",
	}
	ch := domain.ChapterNarrative{
		Number:       1,
		Title:        "Shipping careful rate limits",
		OpeningLine:  "I spent this stretch tightening edges on our public API.",
		Body:         []string{"First paragraph about public api and rate limits with enough sentences here. Second sentence stays concrete about endpoints.", "Third paragraph about patterns on the public api here. Fourth sentence ties back to rate limiting polish."},
		ClosingLine:  strPtr("Edges before headlines"),
		Tags:         []string{"rate limits", "public api"},
		CarryForward: cf,
	}
	thread := domain.MaterialThread{Label: "x", Summary: cf.Summary}
	frags := []domain.MaterialFragment{
		{Source: "acme/api", Label: "api", Details: []string{"rate limiting polish"}},
	}
	iss := ValidateGeneratedChapter(ch, thread, frags, nil, nil, nil, "chapter")
	if iss.any() {
		t.Fatalf("unexpected issues: %+v", iss)
	}
}

func TestValidateGeneratedChapter_CarryForwardSummaryCorporateFiller(t *testing.T) {
	cf := &domain.ChapterCarryForward{
		Summary: "We streamlined the robust API to deliver impact for stakeholders.",
	}
	ch := domain.ChapterNarrative{
		Number:       1,
		Title:        "Shipping careful rate limits",
		OpeningLine:  "I spent this stretch tightening edges on our public API.",
		Body:         []string{"First paragraph about public api and rate limits with enough sentences here. Second sentence stays concrete about endpoints.", "Third paragraph about patterns on the public api here. Fourth sentence ties back to rate limiting polish."},
		ClosingLine:  strPtr("Edges before headlines"),
		Tags:         []string{"rate limits", "public api"},
		CarryForward: cf,
	}
	thread := domain.MaterialThread{Label: "x", Summary: cf.Summary}
	frags := []domain.MaterialFragment{
		{Source: "acme/api", Label: "api", Details: []string{"rate limiting polish"}},
	}
	iss := ValidateGeneratedChapter(ch, thread, frags, nil, nil, nil, "chapter")
	if len(iss.CarryForward) == 0 {
		t.Fatal("expected carryForward summary corporate filler issue")
	}
}

func TestValidateGeneratedChapter_CarryForwardEvidenceNotGrounded(t *testing.T) {
	cf := &domain.ChapterCarryForward{
		Summary:       "I tightened rate limits on the public API and kept the changes reviewable.",
		TalkingPoints: nil,
		Evidence: []domain.ChapterEvidenceGroup{
			{Label: "rate limiting polish", Items: []string{"invented quantum dashboard"}},
		},
	}
	ch := domain.ChapterNarrative{
		Number:       1,
		Title:        "Shipping careful rate limits",
		OpeningLine:  "I spent this stretch tightening edges on our public API.",
		Body:         []string{"First paragraph about public api and rate limits with enough sentences here. Second sentence stays concrete about endpoints.", "Third paragraph about patterns on the public api here. Fourth sentence ties back to rate limiting polish."},
		ClosingLine:  strPtr("Edges before headlines"),
		Tags:         []string{"rate limits", "public api"},
		CarryForward: cf,
	}
	thread := domain.MaterialThread{Label: "api", Summary: cf.Summary}
	frags := []domain.MaterialFragment{
		{Source: "acme/api", Label: "api", Details: []string{"rate limiting polish"}},
	}
	iss := ValidateGeneratedChapter(ch, thread, frags, nil, nil, nil, "chapter")
	if len(iss.CarryForward) == 0 {
		t.Fatal("expected carryForward evidence issues")
	}
}

func TestValidateGeneratedChapter_CarryForwardSummaryCaveat(t *testing.T) {
	cf := &domain.ChapterCarryForward{
		Summary: "I tightened rate limits on the public API. Some pieces still felt preparatory.",
	}
	ch := domain.ChapterNarrative{
		Number:       1,
		Title:        "Shipping careful rate limits",
		OpeningLine:  "I spent this stretch tightening edges on our public API.",
		Body:         []string{"First paragraph about public api and rate limits with enough sentences here. Second sentence stays concrete about endpoints.", "Third paragraph about patterns on the public api here. Fourth sentence ties back to rate limiting polish."},
		ClosingLine:  strPtr("Edges before headlines"),
		Tags:         []string{"rate limits", "public api"},
		CarryForward: cf,
	}
	thread := domain.MaterialThread{Label: "x", Summary: cf.Summary}
	frags := []domain.MaterialFragment{
		{Source: "acme/api", Label: "api", Details: []string{"rate limiting polish"}},
	}
	iss := ValidateGeneratedChapter(ch, thread, frags, nil, nil, nil, "chapter")
	found := false
	for _, s := range iss.CarryForward {
		if s == "carryForward.summary contains caveat phrasing" {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("expected caveat issue, got %+v", iss.CarryForward)
	}
}

func TestScrubCarryForwardInPlace_RemovesCaveatSentenceFromSummary(t *testing.T) {
	cf := &domain.ChapterCarryForward{
		Summary: "I tightened rate limits on the public API. Some pieces still felt preparatory.",
	}
	ch := domain.ChapterNarrative{CarryForward: cf}
	ScrubCarryForwardInPlace(&ch)
	want := "I tightened rate limits on the public API."
	if ch.CarryForward.Summary != want {
		t.Fatalf("summary got %q want %q", ch.CarryForward.Summary, want)
	}
}

func TestValidateGeneratedChapter_CarryForwardEvidenceLabelMalformed(t *testing.T) {
	cf := &domain.ChapterCarryForward{
		Summary: "I tightened rate limits on the public API and kept the changes reviewable.",
		Evidence: []domain.ChapterEvidenceGroup{
			{Label: "Team service-based", Items: []string{"rate limiting polish"}},
		},
	}
	ch := domain.ChapterNarrative{
		Number:       1,
		Title:        "Shipping careful rate limits",
		OpeningLine:  "I spent this stretch tightening edges on our public API.",
		Body:         []string{"First paragraph about public api and rate limits with enough sentences here. Second sentence stays concrete about endpoints.", "Third paragraph about patterns on the public api here. Fourth sentence ties back to rate limiting polish."},
		ClosingLine:  strPtr("Edges before headlines"),
		Tags:         []string{"rate limits", "public api"},
		CarryForward: cf,
	}
	thread := domain.MaterialThread{Label: "x", Summary: cf.Summary}
	frags := []domain.MaterialFragment{
		{Source: "acme/api", Label: "api", Details: []string{"rate limiting polish"}},
	}
	iss := ValidateGeneratedChapter(ch, thread, frags, nil, nil, nil, "chapter")
	found := false
	for _, s := range iss.CarryForward {
		if s == "carryForward.evidence label malformed" {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("expected label malformed issue, got %+v", iss.CarryForward)
	}
}

func TestScrubCarryForwardInPlace_DropsMalformedEvidenceGroup(t *testing.T) {
	cf := &domain.ChapterCarryForward{
		Summary: "I tightened rate limits on the public API and kept the changes reviewable.",
		Evidence: []domain.ChapterEvidenceGroup{
			{Label: "Team service-based", Items: []string{"rate limiting polish"}},
		},
	}
	ch := domain.ChapterNarrative{CarryForward: cf}
	ScrubCarryForwardInPlace(&ch)
	if len(ch.CarryForward.Evidence) != 0 {
		t.Fatalf("expected evidence cleared, got %#v", ch.CarryForward.Evidence)
	}
}

func TestValidateGeneratedChapter_CarryForwardEvidenceItemVerbAndLength(t *testing.T) {
	cf := &domain.ChapterCarryForward{
		Summary: "I tightened rate limits on the public API and kept the changes reviewable.",
		Evidence: []domain.ChapterEvidenceGroup{
			{Label: "rate limiting polish", Items: []string{"Added new modes to the graph view"}},
		},
	}
	ch := domain.ChapterNarrative{
		Number:       1,
		Title:        "Shipping careful rate limits",
		OpeningLine:  "I spent this stretch tightening edges on our public API.",
		Body:         []string{"First paragraph about public api and rate limits with enough sentences here. Second sentence stays concrete about endpoints.", "Third paragraph about patterns on the public api here. Fourth sentence ties back to rate limiting polish."},
		ClosingLine:  strPtr("Edges before headlines"),
		Tags:         []string{"rate limits", "public api"},
		CarryForward: cf,
	}
	thread := domain.MaterialThread{Label: "x", Summary: cf.Summary}
	frags := []domain.MaterialFragment{
		{Source: "acme/api", Label: "api", Details: []string{"rate limiting polish"}},
	}
	iss := ValidateGeneratedChapter(ch, thread, frags, nil, nil, nil, "chapter")
	if len(iss.CarryForward) == 0 {
		t.Fatal("expected carryForward evidence item issues")
	}
}

func TestScrubCarryForwardInPlace_DropsVerbLedAndLongEvidenceItems(t *testing.T) {
	cf := &domain.ChapterCarryForward{
		Summary: "I tightened rate limits on the public API and kept the changes reviewable.",
		Evidence: []domain.ChapterEvidenceGroup{
			{Label: "rate limiting polish", Items: []string{"Added new modes to the graph view", "burst handling"}},
		},
	}
	ch := domain.ChapterNarrative{CarryForward: cf}
	ScrubCarryForwardInPlace(&ch)
	if len(ch.CarryForward.Evidence) != 1 || len(ch.CarryForward.Evidence[0].Items) != 1 || ch.CarryForward.Evidence[0].Items[0] != "burst handling" {
		t.Fatalf("unexpected evidence after scrub: %#v", ch.CarryForward.Evidence)
	}
}

func TestValidateGeneratedChapter_CarryForwardNextThreadVague(t *testing.T) {
	cf := &domain.ChapterCarryForward{
		Summary:    "I tightened rate limits on the public API and kept the changes reviewable.",
		NextThread: "Next I want to focus on local enhancements across the stack and tighten tests.",
	}
	ch := domain.ChapterNarrative{
		Number:       1,
		Title:        "Shipping careful rate limits",
		OpeningLine:  "I spent this stretch tightening edges on our public API.",
		Body:         []string{"First paragraph about public api and rate limits with enough sentences here. Second sentence stays concrete about endpoints.", "Third paragraph about patterns on the public api here. Fourth sentence ties back to rate limiting polish."},
		ClosingLine:  strPtr("Edges before headlines"),
		Tags:         []string{"rate limits", "public api"},
		CarryForward: cf,
	}
	thread := domain.MaterialThread{Label: "x", Summary: cf.Summary}
	frags := []domain.MaterialFragment{
		{Source: "acme/api", Label: "api", Details: []string{"rate limiting polish"}},
	}
	iss := ValidateGeneratedChapter(ch, thread, frags, nil, nil, nil, "chapter")
	found := false
	for _, s := range iss.CarryForward {
		if s == "carryForward.nextThread too vague" {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("expected vague nextThread issue, got %+v", iss.CarryForward)
	}
}

func TestScrubCarryForwardInPlace_ClearsVagueNextThread(t *testing.T) {
	cf := &domain.ChapterCarryForward{
		Summary:    "I tightened rate limits on the public API and kept the changes reviewable.",
		NextThread: "Next I want to focus on local enhancements across the stack and tighten tests.",
	}
	ch := domain.ChapterNarrative{CarryForward: cf}
	ScrubCarryForwardInPlace(&ch)
	if ch.CarryForward.NextThread != "" {
		t.Fatalf("expected nextThread cleared, got %q", ch.CarryForward.NextThread)
	}
}
