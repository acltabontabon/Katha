package pipeline

import (
	"testing"

	"github.com/acltabontabon/katha/internal/domain"
)

func TestCarryForwardIssuesOnlyWhatThisSays(t *testing.T) {
	if carryForwardIssuesOnlyWhatThisSays(nil) {
		t.Fatal("empty slice")
	}
	if carryForwardIssuesOnlyWhatThisSays([]string{"carryForward.oneSentence empty"}) {
		t.Fatal("mixed prefix")
	}
	if !carryForwardIssuesOnlyWhatThisSays([]string{"carryForward.whatThisSays lacks material anchor"}) {
		t.Fatal("expected true for single wts issue")
	}
	if !carryForwardIssuesOnlyWhatThisSays([]string{
		"carryForward.whatThisSays lacks material anchor",
		"carryForward.whatThisSays too generic",
	}) {
		t.Fatal("expected true for multiple wts-only issues")
	}
}

func TestPolishYTDAfterContentRepair_DropsWhatThisSays(t *testing.T) {
	ch := goodChapterNarrative(ytdTwoLineCarryForwardFixture())
	mat := domain.ChapterMaterial{
		Fragments: goodFrags(),
		Thread:    domain.MaterialThread{Label: "Year arc", Summary: "x"},
	}
	brief := &YearBrief{
		Themes: []YearBriefTheme{{Title: "api work", Evidence: []string{"rate limits"}}},
	}
	after := ChapterValidationIssues{
		CarryForward: []string{"carryForward.whatThisSays lacks material anchor"},
	}
	diag := &domain.GenerationDiagnostics{}
	opts := polishYTDAfterContentRepair(&ch, &mat, brief, nil, nil, after, diag)
	if opts == nil || !opts.AllowEmptyYTDWhatThisSays {
		t.Fatalf("expected AllowEmptyYTDWhatThisSays opts, got %+v", opts)
	}
	if ch.CarryForward == nil || ch.CarryForward.WhatThisSays != "" {
		t.Fatalf("expected cleared whatThisSays, got %q", ch.CarryForward.WhatThisSays)
	}
	if len(diag.OptionalFieldsDropped) != 1 || diag.OptionalFieldsDropped[0] != "carryForward.whatThisSays" {
		t.Fatalf("diag optional dropped: %v", diag.OptionalFieldsDropped)
	}
	iss := ValidateGeneratedChapter(ch, mat.Thread, mat.Fragments, nil, nil, nil, nil, "year_to_date", SimilarityRelaxContext{}, opts)
	if len(iss.CarryForward) > 0 {
		t.Fatalf("expected clean carryForward after polish+opts validate, got %v", iss.CarryForward)
	}
}
