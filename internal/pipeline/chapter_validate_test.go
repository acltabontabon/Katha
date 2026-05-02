package pipeline

import (
	"testing"

	"Katha/internal/domain"
)

func strPtr(s string) *string { return &s }

const goodChapterBodyP1 = "First paragraph about public api and rate limits with enough sentences here. Second sentence stays concrete about endpoints."
const goodChapterBodyP2 = "Third paragraph about patterns on the public api here. Fourth sentence ties back to rate limiting polish."

func goodChapterNarrative(cf *domain.ChapterCarryForward) domain.ChapterNarrative {
	return domain.ChapterNarrative{
		Number:       1,
		Title:        "Shipping careful rate limits",
		OpeningLine:  "I spent this stretch tightening edges on our public API.",
		Body:         []string{goodChapterBodyP1, goodChapterBodyP2},
		ClosingLine:  strPtr("Edges before headlines"),
		Tags:         []string{"rate limits", "public api"},
		CarryForward: cf,
	}
}

func goodFrags() []domain.MaterialFragment {
	return []domain.MaterialFragment{
		{Source: "acme/api", Label: "api", Details: []string{"rate limiting polish"}},
	}
}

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

func v2ChapterCF() *domain.ChapterCarryForward {
	return &domain.ChapterCarryForward{
		Version:          domain.CarryForwardVersionV2,
		WhatMovedForward: "I tightened rate limits on the public API and kept the changes reviewable for bursts.",
		WhyItMattered:    "The public api mattered because callers feel surprise before they feel malice on rate limits.",
		WhatToContinue:   "I want to line up the same discipline on the internal admin routes after the api rate work.",
	}
}

func TestValidateGeneratedChapter_AcceptsWorkMemoryV2Chapter(t *testing.T) {
	cf := v2ChapterCF()
	ch := goodChapterNarrative(cf)
	thread := domain.MaterialThread{Label: "api", Summary: "I tightened rate limits on the public API and kept the changes reviewable for bursts."}
	iss := ValidateGeneratedChapter(ch, thread, goodFrags(), nil, nil, nil, "chapter")
	if iss.any() {
		t.Fatalf("unexpected issues: %+v", iss)
	}
}

func TestValidateGeneratedChapter_WorkMemoryCorporateFiller(t *testing.T) {
	cf := &domain.ChapterCarryForward{
		Version:          domain.CarryForwardVersionV2,
		WhatMovedForward: "We streamlined the robust API to deliver impact for stakeholders.",
		WhyItMattered:    "The public api mattered because callers feel surprise before they feel malice on rate limits.",
		WhatToContinue:   "I want to line up the same discipline on the internal admin routes after the api rate work.",
	}
	ch := goodChapterNarrative(cf)
	thread := domain.MaterialThread{Label: "x", Summary: cf.WhatMovedForward}
	iss := ValidateGeneratedChapter(ch, thread, goodFrags(), nil, nil, nil, "chapter")
	if len(iss.CarryForward) == 0 {
		t.Fatal("expected carryForward corporate filler issue")
	}
}

func TestValidateGeneratedChapter_WorkMemoryArcLineNotGrounded(t *testing.T) {
	cf := &domain.ChapterCarryForward{
		Version:               domain.CarryForwardVersionV2,
		OneSentence:           "This month I moved across several repos with steady setup work.",
		WhatMovedForwardLines: []string{"api: rate limiting polish", "public api: burst handling", "quantum dashboard invented elsewhere"},
		WhatThisSays:          "The strongest thread was careful boundary work on APIs I actually touched.",
		WhatToContinue:        "I want to finish the internal admin route guardrails next.",
	}
	ch := goodChapterNarrative(cf)
	thread := domain.MaterialThread{Label: "x", Summary: cf.OneSentence}
	iss := ValidateGeneratedChapter(ch, thread, goodFrags(), nil, nil, nil, "monthly_arc")
	if len(iss.CarryForward) == 0 {
		t.Fatal("expected carryForward arc grounding issue")
	}
}

func TestValidateGeneratedChapter_FieldNoteTakeawayCaveat(t *testing.T) {
	cf := &domain.ChapterCarryForward{
		Version:       domain.CarryForwardVersionV2,
		Takeaway:      "I tightened rate limits on the public API. Some pieces still felt preparatory.",
		KeepGoingWith: []string{"rate limiting polish", "public api review thread"},
	}
	ch := goodChapterNarrative(cf)
	thread := domain.MaterialThread{Label: "x", Summary: cf.Takeaway}
	iss := ValidateGeneratedChapter(ch, thread, goodFrags(), nil, nil, nil, "field_note")
	found := false
	for _, s := range iss.CarryForward {
		if s == "carryForward.takeaway contains caveat phrasing" {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("expected caveat issue, got %+v", iss.CarryForward)
	}
}

func TestScrubCarryForwardInPlace_RemovesCaveatFromTakeawayV2(t *testing.T) {
	cf := &domain.ChapterCarryForward{
		Version:       domain.CarryForwardVersionV2,
		Takeaway:      "I tightened rate limits on the public API. Some pieces still felt preparatory.",
		KeepGoingWith: []string{"a", "b"},
	}
	ch := domain.ChapterNarrative{CarryForward: cf}
	ScrubCarryForwardInPlace(&ch)
	want := "I tightened rate limits on the public API."
	if ch.CarryForward.Takeaway != want {
		t.Fatalf("takeaway got %q want %q", ch.CarryForward.Takeaway, want)
	}
}

func TestScrubCarryForwardInPlace_RemovesCaveatSentenceFromLegacySummary(t *testing.T) {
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

func TestValidateGeneratedChapter_WorkMemoryWhatToContinueVague(t *testing.T) {
	cf := &domain.ChapterCarryForward{
		Version:          domain.CarryForwardVersionV2,
		WhatMovedForward: "I tightened rate limits on the public API and kept the changes reviewable for bursts.",
		WhyItMattered:    "The public api mattered because callers feel surprise before they feel malice on rate limits.",
		WhatToContinue:   "Next I want to focus on local enhancements across the stack and tighten tests.",
	}
	ch := goodChapterNarrative(cf)
	thread := domain.MaterialThread{Label: "x", Summary: cf.WhatMovedForward}
	iss := ValidateGeneratedChapter(ch, thread, goodFrags(), nil, nil, nil, "chapter")
	found := false
	for _, s := range iss.CarryForward {
		if s == "carryForward.whatToContinue too vague" {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("expected vague whatToContinue issue, got %+v", iss.CarryForward)
	}
}

func TestScrubCarryForwardInPlace_ClearsVagueWhatToContinueV2(t *testing.T) {
	cf := &domain.ChapterCarryForward{
		Version:          domain.CarryForwardVersionV2,
		WhatMovedForward: "I tightened rate limits on the public API and kept the changes reviewable for bursts.",
		WhyItMattered:    "The edge mattered because callers feel surprise before they feel malice.",
		WhatToContinue:   "Next I want to focus on local enhancements across the stack and tighten tests.",
	}
	ch := domain.ChapterNarrative{CarryForward: cf}
	ScrubCarryForwardInPlace(&ch)
	if ch.CarryForward.WhatToContinue != "" {
		t.Fatalf("expected whatToContinue cleared, got %q", ch.CarryForward.WhatToContinue)
	}
}

func TestScrubCarryForwardInPlace_ClearsVagueLegacyNextThread(t *testing.T) {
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

func TestScrubCarryForwardInPlace_DropsCommitLikeKeepGoingWith(t *testing.T) {
	cf := &domain.ChapterCarryForward{
		Version:       domain.CarryForwardVersionV2,
		Takeaway:      "I kept the API edge calmer under bursts.",
		KeepGoingWith: []string{"feat: rate limits", "public api review"},
	}
	ch := domain.ChapterNarrative{CarryForward: cf}
	ScrubCarryForwardInPlace(&ch)
	if len(ch.CarryForward.KeepGoingWith) != 1 || ch.CarryForward.KeepGoingWith[0] != "public api review" {
		t.Fatalf("unexpected keepGoingWith after scrub: %#v", ch.CarryForward.KeepGoingWith)
	}
}
