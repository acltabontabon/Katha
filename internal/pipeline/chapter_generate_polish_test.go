package pipeline

import (
	"testing"

	"github.com/acltabontabon/katha/internal/domain"
)

func TestPolishWhatToContinueIfUnsalvageable_ClearsCorporate(t *testing.T) {
	ch := goodChapterNarrative(v2ChapterCF())
	ch.CarryForward.WhatToContinue = "Continue improving the user experience and driving better outcomes."
	mat := domain.ChapterMaterial{Fragments: goodFrags(), Thread: domain.MaterialThread{}}
	diag := &domain.GenerationDiagnostics{}
	opts := polishWhatToContinueIfUnsalvageable(&ch, &mat, diag)
	if opts == nil || !opts.AllowEmptyWhatToContinue {
		t.Fatalf("expected opts with AllowEmptyWhatToContinue, got %+v", opts)
	}
	if ch.CarryForward.WhatToContinue != "" {
		t.Fatalf("expected cleared whatToContinue, got %q", ch.CarryForward.WhatToContinue)
	}
	if len(diag.OptionalFieldsDropped) != 1 || diag.OptionalFieldsDropped[0] != "carryForward.whatToContinue" {
		t.Fatalf("diag: %+v", diag.OptionalFieldsDropped)
	}
	iss := ValidateGeneratedChapter(ch, mat.Thread, mat.Fragments, nil, nil, nil, nil, "chapter", SimilarityRelaxContext{}, opts)
	if iss.any() {
		t.Fatalf("expected pass after opts, got %+v", iss)
	}
}

func TestMergeChapterValidateOpts(t *testing.T) {
	a := &ChapterValidateOpts{AllowEmptyYTDWhatThisSays: true}
	b := &ChapterValidateOpts{AllowEmptyWhatToContinue: true}
	m := mergeChapterValidateOpts(a, b)
	if m == nil || !m.AllowEmptyYTDWhatThisSays || !m.AllowEmptyWhatToContinue {
		t.Fatalf("merge: %+v", m)
	}
}
