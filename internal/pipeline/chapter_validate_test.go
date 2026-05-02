package pipeline

import (
	"strings"
	"testing"

	"github.com/acltabontabon/katha/internal/domain"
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

// ytdTwoLineCarryForwardFixture is a minimal year_to_date carryForward that passes validation with goodFrags()
// (one compressed theme): two grounded bullets, no padding, no near-duplicate issues.
func ytdTwoLineCarryForwardFixture() *domain.ChapterCarryForward {
	return &domain.ChapterCarryForward{
		Version:     domain.CarryForwardVersionV2,
		OneSentence: "The stretch centered on careful rate limiting polish on acme api.",
		WhatMovedForwardLines: []string{
			"Rate limiting polish acme api rate limiting polish acme api rate limiting polish.",
			"Acme api rate limiting polish acme api rate limiting polish acme api rate limiting polish.",
		},
		WhatThisSays:   "The through-line was patience at the acme api boundary on rate limiting polish before widening surface area.",
		WhatToContinue: "I want to carry the same rate limiting polish discipline to acme api endpoints next.",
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
	iss := ValidateGeneratedChapter(ch, thread, frags, nil, nil, nil, nil, "chapter", SimilarityRelaxContext{}, nil)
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
	iss := ValidateGeneratedChapter(ch, thread, frags, nil, nil, nil, nil, "chapter", SimilarityRelaxContext{}, nil)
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
	iss := ValidateGeneratedChapter(ch, thread, goodFrags(), nil, nil, nil, nil, "chapter", SimilarityRelaxContext{}, nil)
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
	iss := ValidateGeneratedChapter(ch, thread, goodFrags(), nil, nil, nil, nil, "chapter", SimilarityRelaxContext{}, nil)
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
	iss := ValidateGeneratedChapter(ch, thread, goodFrags(), nil, nil, nil, nil, "monthly_arc", SimilarityRelaxContext{}, nil)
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
	iss := ValidateGeneratedChapter(ch, thread, goodFrags(), nil, nil, nil, nil, "field_note", SimilarityRelaxContext{}, nil)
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

func TestValidateGeneratedChapter_YTD_EmptyWhatThisSaysStrictWithoutOpt(t *testing.T) {
	cf := ytdTwoLineCarryForwardFixture()
	cf.WhatThisSays = ""
	ch := goodChapterNarrative(cf)
	iss := ValidateGeneratedChapter(ch, domain.MaterialThread{}, goodFrags(), nil, nil, nil, nil, "year_to_date", SimilarityRelaxContext{}, nil)
	found := false
	for _, s := range iss.CarryForward {
		if s == "carryForward.whatThisSays empty" {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("expected whatThisSays empty without opt, got %v", iss.CarryForward)
	}
}

func TestValidateGeneratedChapter_TitleSimilarityWarningWhenRelaxed(t *testing.T) {
	cf := v2ChapterCF()
	ch := goodChapterNarrative(cf)
	thread := domain.MaterialThread{Label: "x", Summary: cf.WhatMovedForward}
	recent := []string{ch.Title}
	relax := SimilarityRelaxContext{RelaxRecentSimilarity: true}
	iss := ValidateGeneratedChapter(ch, thread, goodFrags(), recent, nil, nil, nil, "chapter", relax, nil)
	if iss.any() {
		t.Fatalf("expected no hard issues, got %+v", iss)
	}
	found := false
	for _, w := range iss.SimilarityWarnings {
		if strings.HasPrefix(w, "title:") {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("expected title similarity warning, got warnings=%v", iss.SimilarityWarnings)
	}
}

func TestValidateGeneratedChapter_YTD_IgnoresTitleSimilarityWithOpt(t *testing.T) {
	cf := ytdTwoLineCarryForwardFixture()
	ch := goodChapterNarrative(cf)
	recent := []string{ch.Title}
	iss := ValidateGeneratedChapter(ch, domain.MaterialThread{}, goodFrags(), recent, nil, nil, nil, "year_to_date", SimilarityRelaxContext{}, nil)
	if len(iss.Title) == 0 {
		t.Fatalf("expected title similarity without opt, got %v", iss.Title)
	}
	opts := &ChapterValidateOpts{YTDIgnoreTitleSimilarity: true}
	iss2 := ValidateGeneratedChapter(ch, domain.MaterialThread{}, goodFrags(), recent, nil, nil, nil, "year_to_date", SimilarityRelaxContext{}, opts)
	if len(iss2.Title) > 0 {
		t.Fatalf("expected no title issues with YTDIgnoreTitleSimilarity, got %v", iss2.Title)
	}
}

func TestValidateGeneratedChapter_YTD_AllowsEmptyWhatThisSaysWithOpt(t *testing.T) {
	cf := ytdTwoLineCarryForwardFixture()
	cf.WhatThisSays = ""
	ch := goodChapterNarrative(cf)
	opts := &ChapterValidateOpts{AllowEmptyYTDWhatThisSays: true}
	iss := ValidateGeneratedChapter(ch, domain.MaterialThread{}, goodFrags(), nil, nil, nil, nil, "year_to_date", SimilarityRelaxContext{}, opts)
	for _, s := range iss.CarryForward {
		if strings.Contains(s, "whatThisSays") {
			t.Fatalf("unexpected whatThisSays issue with opt: %q in %v", s, iss.CarryForward)
		}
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
	iss := ValidateGeneratedChapter(ch, thread, goodFrags(), nil, nil, nil, nil, "chapter", SimilarityRelaxContext{}, nil)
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

func TestValidateBody_YearToDateCapsAtThreeParagraphs(t *testing.T) {
	frags := goodFrags()
	threeParas := []string{
		"First paragraph about public api and rate limits with two sentences. Second sentence stays grounded on the api.",
		"Second paragraph keeps grounded with rate limiting polish concrete. It points back to api edges.",
		"Third paragraph wraps without a giant arc on the api. It stays close to rate limiting polish.",
	}
	if iss := validateBody(threeParas, frags, "year_to_date"); len(iss) != 0 {
		t.Fatalf("expected no body issues for 3 paragraphs in year_to_date, got %v", iss)
	}
	fourParas := append(threeParas, "Fourth paragraph here on the api edges. With another sentence on rate limiting polish.")
	iss := validateBody(fourParas, frags, "year_to_date")
	found := false
	for _, s := range iss {
		if s == "body must have 2–3 paragraphs" {
			found = true
		}
	}
	if !found {
		t.Fatalf("expected 2–3 paragraph cap for year_to_date, got %v", iss)
	}
	if iss := validateBody(fourParas, frags, "chapter"); len(iss) > 0 {
		for _, s := range iss {
			if s == "body must have 2–3 paragraphs" {
				t.Fatalf("chapter mode should not enforce 2-3 cap, got %v", iss)
			}
		}
	}
}

// TestValidateWorkMemoryCarryForward_YTDFlagsChapterModeFields locks in the contract relied on by the
// soft-parse fix: when the model emits a chapter-mode carryForward (whatMovedForward / whyItMattered /
// whatToContinue) while writingMode is year_to_date, validation must flag the missing YTD fields so the
// per-field repairCarryForward branch in chapter_generate.go fires instead of silently passing.
func TestValidateWorkMemoryCarryForward_YTDFlagsChapterModeFields(t *testing.T) {
	cf := &domain.ChapterCarryForward{
		Version:          domain.CarryForwardVersionV2,
		WhatMovedForward: "I tightened rate limits on the public API and kept the changes reviewable for bursts.",
		WhyItMattered:    "The public api mattered because callers feel surprise before they feel malice on rate limits.",
		WhatToContinue:   "I want to line up the same discipline on the internal admin routes after the api rate work.",
	}
	chapterText := goodChapterBodyP1 + " " + goodChapterBodyP2
	out := validateWorkMemoryCarryForward(cf, chapterText, goodFrags(), "year_to_date", nil)
	if len(out) == 0 {
		t.Fatal("expected YTD validation to flag missing oneSentence / whatMovedForwardLines / whatThisSays")
	}
	hasOneSentenceIssue := false
	hasMovedForwardLinesIssue := false
	hasWhatThisSaysIssue := false
	for _, s := range out {
		switch {
		case s == "carryForward.oneSentence empty":
			hasOneSentenceIssue = true
		case s == "carryForward.whatMovedForwardLines must have at least 2 items for year_to_date",
			s == "carryForward.whatMovedForwardLines must have at least 3 items when the compressed brief has 3+ themes":
			hasMovedForwardLinesIssue = true
		case s == "carryForward.whatThisSays empty":
			hasWhatThisSaysIssue = true
		}
	}
	if !hasOneSentenceIssue {
		t.Fatalf("expected oneSentence empty issue, got %v", out)
	}
	if !hasMovedForwardLinesIssue {
		t.Fatalf("expected whatMovedForwardLines length issue, got %v", out)
	}
	if !hasWhatThisSaysIssue {
		t.Fatalf("expected whatThisSays empty issue, got %v", out)
	}
}

// TestValidateWorkMemoryCarryForward_YTDAcceptsProperShape confirms the symmetric case: a properly shaped
// YTD carryForward passes validation cleanly, so the repair branch does NOT fire on good output.
func TestValidateWorkMemoryCarryForward_YTDAcceptsProperShape(t *testing.T) {
	cf := ytdTwoLineCarryForwardFixture()
	cf.OneSentence = "I tightened rate limiting polish on acme api edges this stretch."
	cf.WhatThisSays = "The strongest thread was patience at the acme api boundary on rate limiting polish."
	cf.WhatToContinue = "I want to take the same patience to the rate limiting polish on acme api endpoints."
	chapterText := goodChapterBodyP1 + " " + goodChapterBodyP2
	out := validateWorkMemoryCarryForward(cf, chapterText, goodFrags(), "year_to_date", nil)
	if len(out) > 0 {
		t.Fatalf("expected no carryForward validation issues, got %v", out)
	}
}

func ytdThreeThemeFrags() []domain.MaterialFragment {
	return []domain.MaterialFragment{
		{Source: "acme/katha", Label: "katha", Details: []string{"setup wizard", "ollama bootstrapper"}},
		{Source: "acme/litmus", Label: "litmus", Details: []string{"graph view modes", "localstack"}},
		{Source: "acme/george", Label: "george encryptor", Details: []string{"sftp service", "key management"}},
	}
}

// TestValidateWorkMemoryCarryForward_YTD_OneThemeLowActivityAcceptsTwoStrongLines allows 2 grounded bullets
// when the compressed brief has fewer than 3 theme fragments (single dominant arc).
func TestValidateWorkMemoryCarryForward_YTD_OneThemeLowActivityAcceptsTwoStrongLines(t *testing.T) {
	cf := ytdTwoLineCarryForwardFixture()
	chapterText := goodChapterBodyP1 + " " + goodChapterBodyP2
	out := validateWorkMemoryCarryForward(cf, chapterText, goodFrags(), "year_to_date", nil)
	if len(out) > 0 {
		t.Fatalf("expected no validation issues for two strong YTD lines with one theme fragment, got %v", out)
	}
}

// TestValidateWorkMemoryCarryForward_YTD_ThreeStrongThemesAcceptsThreeOrFourLines requires at least 3 bullets
// when the brief has 3+ theme fragments, and still allows a fourth concrete line.
func TestValidateWorkMemoryCarryForward_YTD_ThreeStrongThemesAcceptsThreeOrFourLines(t *testing.T) {
	frags := ytdThreeThemeFrags()
	chapterText := goodChapterBodyP1 + " " + goodChapterBodyP2
	cf3 := &domain.ChapterCarryForward{
		Version:     domain.CarryForwardVersionV2,
		OneSentence: "Katha, Litmus, and George Encryptor each moved from setup noise into clearer first-run paths.",
		WhatMovedForwardLines: []string{
			"Katha setup wizard ollama bootstrapper on katha setup wizard ollama bootstrapper.",
			"Litmus graph view modes localstack on litmus graph view modes localstack.",
			"George encryptor sftp service key management on george encryptor sftp service key management.",
		},
		WhatThisSays:   "The year showed a shift from scattered setup into calmer tool foundations across repos.",
		WhatToContinue: "I want to finish George Encryptor onboarding with the SFTP key flow next.",
	}
	if out := validateWorkMemoryCarryForward(cf3, chapterText, frags, "year_to_date", nil); len(out) > 0 {
		t.Fatalf("expected no issues for 3 grounded lines with 3 themes, got %v", out)
	}
	cf4 := &domain.ChapterCarryForward{
		Version:     domain.CarryForwardVersionV2,
		OneSentence: "Katha, Litmus, and George Encryptor each moved from setup noise into clearer first-run paths.",
		WhatMovedForwardLines: []string{
			"Katha setup wizard ollama bootstrapper on katha setup wizard ollama bootstrapper.",
			"Litmus graph view modes localstack on litmus graph view modes localstack.",
			"George encryptor sftp service key management on george encryptor sftp service key management.",
			"Sftp service key management george encryptor graph view modes localstack litmus setup wizard ollama katha.",
		},
		WhatThisSays:   "The year showed a shift from scattered setup into calmer tool foundations across repos.",
		WhatToContinue: "I want to finish George Encryptor onboarding with the SFTP key flow next.",
	}
	if out := validateWorkMemoryCarryForward(cf4, chapterText, frags, "year_to_date", nil); len(out) > 0 {
		t.Fatalf("expected no issues for 4 grounded lines with 3 themes, got %v", out)
	}
}

// TestValidateWorkMemoryCarryForward_YTD_RejectsThreePaddedGenericLines rejects thin padding even when the
// line count satisfies the 3-theme minimum.
func TestValidateWorkMemoryCarryForward_YTD_RejectsThreePaddedGenericLines(t *testing.T) {
	frags := ytdThreeThemeFrags()
	cf := &domain.ChapterCarryForward{
		Version:     domain.CarryForwardVersionV2,
		OneSentence: "Work moved across Katha, Litmus, and George Encryptor toward clearer first-run paths on each repo.",
		WhatMovedForwardLines: []string{
			"Katha setup wizard saw steady progress across multiple areas with ongoing work.",
			"Litmus graph view had miscellaneous work here and there across several projects.",
			"George Encryptor sftp service picked up incremental progress with various improvements.",
		},
		WhatThisSays:   "The tools needed patience while setup stayed scattered across repos this stretch.",
		WhatToContinue: "I want to tighten the George Encryptor SFTP key path after the Litmus graph work.",
	}
	chapterText := goodChapterBodyP1 + " " + goodChapterBodyP2
	out := validateWorkMemoryCarryForward(cf, chapterText, frags, "year_to_date", nil)
	foundPad := false
	for _, s := range out {
		if s == "carryForward.whatMovedForwardLines item too vague or padded for year_to_date" {
			foundPad = true
			break
		}
	}
	if !foundPad {
		t.Fatalf("expected padded-line rejection, got %v", out)
	}
}

// TestPruneUngroundedYTDLinesIfMinKept_DropsWhenSafe: with three theme fragments the YTD minimum is 3.
// Starting from four lines (3 grounded + 1 ungrounded) the prune drops the ungrounded one and keeps
// 3 grounded -> returns true.
func TestPruneUngroundedYTDLinesIfMinKept_DropsWhenSafe(t *testing.T) {
	frags := ytdThreeThemeFrags()
	cf := &domain.ChapterCarryForward{
		Version: domain.CarryForwardVersionV2,
		WhatMovedForwardLines: []string{
			"Katha setup wizard ollama bootstrapper on katha setup wizard ollama bootstrapper.",
			"Litmus graph view modes localstack on litmus graph view modes localstack.",
			"George encryptor sftp service key management on george encryptor sftp service key management.",
			"Quantum dashboard rolled out across the universe.",
		},
	}
	if !PruneUngroundedYTDLinesIfMinKept(cf, frags) {
		t.Fatal("expected prune to drop the ungrounded line and return true")
	}
	if got := len(cf.WhatMovedForwardLines); got != 3 {
		t.Fatalf("expected 3 lines after prune, got %d: %v", got, cf.WhatMovedForwardLines)
	}
	for _, ln := range cf.WhatMovedForwardLines {
		if strings.Contains(strings.ToLower(ln), "quantum dashboard") {
			t.Fatalf("ungrounded line was not dropped: %q", ln)
		}
	}
}

// TestPruneUngroundedYTDLinesIfMinKept_RefusesWhenMinWouldBreak: with one theme fragment the YTD
// minimum is 2; if both lines are ungrounded the prune must NOT drop them (would leave 0 < 2)
// and must return false so the caller surfaces the failure honestly.
func TestPruneUngroundedYTDLinesIfMinKept_RefusesWhenMinWouldBreak(t *testing.T) {
	frags := goodFrags() // single theme: api / rate limiting polish; min = 2
	cf := &domain.ChapterCarryForward{
		Version: domain.CarryForwardVersionV2,
		WhatMovedForwardLines: []string{
			"Quantum dashboard rolled out across the universe.",
			"Hyperloop pizza analytics tightened the conveyor belt loops.",
		},
	}
	if PruneUngroundedYTDLinesIfMinKept(cf, frags) {
		t.Fatal("expected prune to refuse when dropping would break the YTD minimum")
	}
	if got := len(cf.WhatMovedForwardLines); got != 2 {
		t.Fatalf("expected lines untouched on refused prune, got %d: %v", got, cf.WhatMovedForwardLines)
	}
}

// TestPruneUngroundedYTDLinesIfMinKept_NoOpWhenAllGrounded: well-grounded YTD CF must report no prune.
func TestPruneUngroundedYTDLinesIfMinKept_NoOpWhenAllGrounded(t *testing.T) {
	frags := ytdThreeThemeFrags()
	cf := &domain.ChapterCarryForward{
		Version: domain.CarryForwardVersionV2,
		WhatMovedForwardLines: []string{
			"Katha setup wizard ollama bootstrapper on katha setup wizard ollama bootstrapper.",
			"Litmus graph view modes localstack on litmus graph view modes localstack.",
			"George encryptor sftp service key management on george encryptor sftp service key management.",
		},
	}
	if PruneUngroundedYTDLinesIfMinKept(cf, frags) {
		t.Fatal("expected no prune when all lines are grounded")
	}
	if got := len(cf.WhatMovedForwardLines); got != 3 {
		t.Fatalf("expected lines untouched, got %d", got)
	}
}

func TestMaterialAnchorListForPrompt_ReturnsRepoLabelAndDetails(t *testing.T) {
	frags := []domain.MaterialFragment{
		{Source: "user/katha", Label: "Katha first run", Details: []string{"setup wizard ollama", "github integration"}},
		{Source: "user/litmus", Label: "Litmus graph view", Details: []string{"graph view modes"}},
	}
	got := MaterialAnchorListForPrompt(frags, 12)
	if len(got) == 0 {
		t.Fatal("expected at least one anchor")
	}
	joined := strings.Join(got, " | ")
	for _, want := range []string{"katha first run", "setup wizard ollama", "litmus graph view"} {
		if !strings.Contains(joined, want) {
			t.Fatalf("expected anchor %q in %q", want, joined)
		}
	}
}

func TestValidateFragments_YearToDateAllowsSixGroups(t *testing.T) {
	make1 := func(name string) domain.MaterialFragment {
		return domain.MaterialFragment{Source: name, Label: name, Details: []string{"setup wizard ollama"}}
	}
	six := []domain.MaterialFragment{make1("a"), make1("b"), make1("c"), make1("d"), make1("e"), make1("f")}
	if iss := validateFragments(six, "year_to_date"); len(iss) > 0 {
		for _, s := range iss {
			if s == "fragment group count not 1–6" {
				t.Fatalf("YTD must allow 6 groups, got %v", iss)
			}
		}
	}
	seven := append(six, make1("g"))
	iss := validateFragments(seven, "year_to_date")
	found := false
	for _, s := range iss {
		if s == "fragment group count not 1–6" {
			found = true
		}
	}
	if !found {
		t.Fatalf("YTD must reject 7 groups, got %v", iss)
	}
}

// containsIssue is a small test helper so individual YTD body validation tests can assert the
// presence/absence of a specific issue without coupling to slice ordering.
func containsIssue(issues []string, want string) bool {
	for _, s := range issues {
		if s == want {
			return true
		}
	}
	return false
}

// TestValidateBody_YTDAccepts1Open5Mid1Close locks in the rebalance: a 1-sentence opening, a
// 5-sentence middle (cap), and a 1-sentence closing should pass for year_to_date even though the
// non-YTD per-paragraph rule would reject the 1-sentence paragraphs.
func TestValidateBody_YTDAccepts1Open5Mid1Close(t *testing.T) {
	frags := goodFrags()
	paras := []string{
		"I started the year on the public api.",
		"The acme api saw rate limiting polish on the noisy endpoints. I kept the retries gentle around the same boundary. I came back to the public api when the burst tests went quiet again. The same rate limiting polish stayed honest about edges. I left the burst smoothing in place where it earned its keep.",
		"Rate limiting polish sat at the center of the year.",
	}
	if iss := validateBody(paras, frags, "year_to_date"); len(iss) != 0 {
		t.Fatalf("expected no body issues for 1+5+1 in YTD, got %v", iss)
	}
}

// TestValidateBody_YTDAcceptsBoundaries checks total=4 (2+2) and total=9 (3+3+3) both pass, so
// the whole-body band is inclusive on both ends.
func TestValidateBody_YTDAcceptsBoundaries(t *testing.T) {
	frags := goodFrags()
	low := []string{
		"The acme api saw rate limiting polish on the noisy endpoints. The api edges stayed honest under bursts.",
		"Rate limiting polish on the public api stayed the through-line. The api work earned its keep.",
	}
	if iss := validateBody(low, frags, "year_to_date"); len(iss) != 0 {
		t.Fatalf("YTD must accept 2+2 (total 4), got %v", iss)
	}
	high := []string{
		"The acme api saw rate limiting polish on the noisy endpoints. The api edges stayed honest under bursts. The same rate limiting polish carried into the calmer weeks.",
		"Rate limiting polish on the public api stayed the through-line. The api work earned its keep around the same endpoints. I kept the retries gentle when traffic spiked.",
		"Rate limiting polish on the acme api held the pattern. The api edges stayed honest under bursts. I left the rate limiting polish in place where it helped.",
	}
	if iss := validateBody(high, frags, "year_to_date"); len(iss) != 0 {
		t.Fatalf("YTD must accept 3+3+3 (total 9), got %v", iss)
	}
}

// TestValidateBody_YTDRejectsTotalUnder4 enforces the lower bound of the whole-body band.
func TestValidateBody_YTDRejectsTotalUnder4(t *testing.T) {
	frags := goodFrags()
	paras := []string{
		"Rate limiting polish on the acme api.",
		"The acme api edges stayed honest. The work earned its keep.",
	}
	iss := validateBody(paras, frags, "year_to_date")
	if !containsIssue(iss, "body too thin for year_to_date (need 4–9 total sentences)") {
		t.Fatalf("YTD must flag total < 4, got %v", iss)
	}
}

// TestValidateBody_YTDRejectsTotalOver9 enforces the upper bound of the whole-body band.
func TestValidateBody_YTDRejectsTotalOver9(t *testing.T) {
	frags := goodFrags()
	paras := []string{
		"The acme api saw rate limiting polish on the noisy endpoints. The api edges stayed honest under bursts. The same rate limiting polish carried into the calmer weeks. I kept the retries gentle when traffic spiked.",
		"Rate limiting polish on the public api stayed the through-line. The api work earned its keep around the same endpoints. I kept the retries gentle when traffic spiked again.",
		"Rate limiting polish on the acme api held the pattern. The api edges stayed honest under bursts. I left the rate limiting polish in place where it helped.",
	}
	iss := validateBody(paras, frags, "year_to_date")
	if !containsIssue(iss, "body too long for year_to_date (need 4–9 total sentences)") {
		t.Fatalf("YTD must flag total > 9, got %v", iss)
	}
}

// TestValidateBody_YTDRejectsParagraphOverFive enforces the per-paragraph cap (>5 sentences) even
// inside the whole-body 4–9 band.
func TestValidateBody_YTDRejectsParagraphOverFive(t *testing.T) {
	frags := goodFrags()
	paras := []string{
		"The acme api saw rate limiting polish on the noisy endpoints. The api edges stayed honest under bursts. The same rate limiting polish carried into the calmer weeks. I kept the retries gentle when traffic spiked. The acme api work earned its keep around the same boundary. The rate limiting polish stayed the through-line.",
		"Rate limiting polish on the acme api held the pattern.",
	}
	iss := validateBody(paras, frags, "year_to_date")
	if !containsIssue(iss, "paragraph too long for year_to_date (max 5 sentences)") {
		t.Fatalf("YTD must flag a paragraph > 5 sentences, got %v", iss)
	}
}

// TestValidateBody_NonYTDStillRequires2to4PerParagraph guards against accidentally widening the
// rebalance to chapter / monthly_arc / field_note. A 1-sentence paragraph that would pass YTD must
// still fail in chapter mode under the existing rule.
func TestValidateBody_NonYTDStillRequires2to4PerParagraph(t *testing.T) {
	frags := goodFrags()
	paras := []string{
		"Rate limiting polish on the acme api.",
		"The acme api saw rate limiting polish on the noisy endpoints. The api edges stayed honest under bursts.",
	}
	iss := validateBody(paras, frags, "chapter")
	if !containsIssue(iss, "paragraph sentence count not 2–4") {
		t.Fatalf("chapter mode must keep per-paragraph 2–4 rule, got %v", iss)
	}
	if containsIssue(iss, "body too thin for year_to_date (need 4–9 total sentences)") ||
		containsIssue(iss, "paragraph too long for year_to_date (max 5 sentences)") {
		t.Fatalf("chapter mode must not surface YTD-specific reasons, got %v", iss)
	}
}
