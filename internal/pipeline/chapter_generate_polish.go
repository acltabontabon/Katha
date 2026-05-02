package pipeline

import (
	"strings"

	"github.com/acltabontabon/katha/internal/domain"
)

func mergeChapterValidateOpts(a, b *ChapterValidateOpts) *ChapterValidateOpts {
	if a == nil && b == nil {
		return nil
	}
	var out ChapterValidateOpts
	if a != nil {
		out = *a
	}
	if b != nil {
		out.AllowEmptyYTDWhatThisSays = out.AllowEmptyYTDWhatThisSays || b.AllowEmptyYTDWhatThisSays
		out.YTDIgnoreTitleSimilarity = out.YTDIgnoreTitleSimilarity || b.YTDIgnoreTitleSimilarity
		out.AllowEmptyWhatToContinue = out.AllowEmptyWhatToContinue || b.AllowEmptyWhatToContinue
	}
	return &out
}

// polishWhatToContinueIfUnsalvageable clears corporate or vague whatToContinue after repair so the chapter can pass.
func polishWhatToContinueIfUnsalvageable(ch *domain.ChapterNarrative, material *domain.ChapterMaterial, diag *domain.GenerationDiagnostics) *ChapterValidateOpts {
	if ch == nil || material == nil || ch.CarryForward == nil || !ch.CarryForward.IsCarryForwardV2() {
		return nil
	}
	wtc := strings.TrimSpace(ch.CarryForward.WhatToContinue)
	if wtc == "" {
		return nil
	}
	low := strings.ToLower(wtc)
	genericFiller := strings.Contains(low, "continue improving") ||
		strings.Contains(low, "enhance the workflow") ||
		strings.Contains(low, "drive better outcomes")
	bad := carryForwardHasCorporateFiller(wtc) || carryForwardHasHRFiller(wtc) || nextThreadContainsVague(wtc) || genericFiller
	if !bad {
		return nil
	}
	ch.CarryForward.WhatToContinue = ""
	normalizeChapterCarryForwardInPlace(ch)
	material.Thread = SynthesizeThreadFromCarryForward(ch.CarryForward)
	if diag != nil {
		diag.OptionalFieldsDropped = append(diag.OptionalFieldsDropped, "carryForward.whatToContinue")
		diag.ValidationWarnings = append(diag.ValidationWarnings, "carryForward.whatToContinue omitted (generic after repair)")
	}
	return &ChapterValidateOpts{AllowEmptyWhatToContinue: true}
}

func applyOverlapDiagnostics(diag *domain.GenerationDiagnostics, relax SimilarityRelaxContext, iss ChapterValidationIssues) {
	if diag == nil {
		return
	}
	diag.RangeOverlapMax = relax.RangeOverlapMax
	diag.MaterialOverlapMax = relax.MaterialOverlapMax
	if len(iss.SimilarityWarnings) > 0 {
		diag.SimilarityWarnings = append([]string(nil), iss.SimilarityWarnings...)
		diag.SimilarityIgnoredDueToOverlap = relax.RelaxRecentSimilarity && len(iss.SimilarityWarnings) > 0
	}
}
