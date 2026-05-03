package quality

import (
	"github.com/acltabontabon/katha/internal/domain"
)

// ApplyClosingLineOptionalDrop clears closingLine when validation still rejects it, records diagnostics,
// and must not fail the overall chapter.
func ApplyClosingLineOptionalDrop(
	ch *domain.ChapterNarrative,
	diag *domain.GenerationDiagnostics,
	thread domain.MaterialThread,
	frags []domain.MaterialFragment,
	writingMode string,
	relax SimilarityRelaxContext,
	opts *ChapterValidateOpts,
) {
	if ch == nil {
		return
	}
	iss := ValidateGeneratedChapter(*ch, thread, frags, writingMode, relax, opts)
	if len(iss.ClosingLine) == 0 {
		return
	}
	ch.ClosingLine = nil
	if diag != nil {
		diag.OptionalFieldsDropped = append(diag.OptionalFieldsDropped, "closingLine")
	}
}
