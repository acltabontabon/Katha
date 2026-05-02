package pipeline

import (
	"strings"

	"github.com/acltabontabon/katha/internal/domain"
)

func carryForwardIssuesOnlyWhatThisSays(issues []string) bool {
	if len(issues) == 0 {
		return false
	}
	for _, s := range issues {
		if !strings.HasPrefix(s, "carryForward.whatThisSays ") {
			return false
		}
	}
	return true
}

func titleIssuesOnlySimilarity(issues []string) bool {
	if len(issues) == 0 {
		return false
	}
	for _, s := range issues {
		if s != "title too similar to recent" && s != "title too similar in meaning to recent" {
			return false
		}
	}
	return true
}

// polishYTDAfterContentRepair applies YTD-only deterministic omissions and title fallback after the
// single content-repair loop. It mutates ch and material when appropriate and returns validation opts
// for a final ValidateGeneratedChapter pass (nil means strict defaults).
func polishYTDAfterContentRepair(
	ch *domain.ChapterNarrative,
	material *domain.ChapterMaterial,
	brief *YearBrief,
	recentTitles, recentClosing []string,
	afterRepair ChapterValidationIssues,
	diag *domain.GenerationDiagnostics,
) *ChapterValidateOpts {
	if ch == nil || material == nil || brief == nil {
		return nil
	}
	var opts ChapterValidateOpts
	changed := false

	if carryForwardIssuesOnlyWhatThisSays(afterRepair.CarryForward) && ch.CarryForward != nil {
		ch.CarryForward.WhatThisSays = ""
		normalizeChapterCarryForwardInPlace(ch)
		material.Thread = SynthesizeThreadFromCarryForward(ch.CarryForward)
		if diag != nil {
			diag.OptionalFieldsDropped = append(diag.OptionalFieldsDropped, "carryForward.whatThisSays")
		}
		opts.AllowEmptyYTDWhatThisSays = true
		changed = true
	}

	if len(afterRepair.Title) > 0 && titleIssuesOnlySimilarity(afterRepair.Title) {
		if t, ok := DeriveYTDTitleFromYearBrief(*brief, recentTitles, ch.Title); ok && strings.TrimSpace(t) != "" {
			ch.Title = t
			if diag != nil {
				diag.DeterministicFieldsAdjusted = append(diag.DeterministicFieldsAdjusted, "title")
			}
			changed = true
		} else if len(validateTitleCore(ch.Title)) == 0 {
			opts.YTDIgnoreTitleSimilarity = true
			if diag != nil {
				diag.ValidationWarnings = append(diag.ValidationWarnings,
					"title: similarity retained after repair; see Year Brief themes")
			}
			changed = true
		}
	}

	if ch.ClosingLine != nil {
		cur := strings.TrimSpace(*ch.ClosingLine)
		if cur != "" && len(validateClosingLine(cur, recentClosing)) > 0 {
			ch.ClosingLine = nil
			if diag != nil {
				diag.OptionalFieldsDropped = append(diag.OptionalFieldsDropped, "closingLine")
			}
			changed = true
		}
	}

	if !changed {
		return nil
	}
	if opts.AllowEmptyYTDWhatThisSays || opts.YTDIgnoreTitleSimilarity {
		return &opts
	}
	return nil
}
