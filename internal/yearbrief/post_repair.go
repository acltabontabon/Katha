package yearbrief

import (
	"github.com/acltabontabon/katha/internal/domain"
	"github.com/acltabontabon/katha/internal/quality"
)

// PolishYTDAfterContentRepair is a no-op stub retained for the pipeline call
// site. Generation is stateless, so prior chapter context is never consulted.
func PolishYTDAfterContentRepair(ch *domain.ChapterNarrative, mat *domain.ChapterMaterial, brief *YearBrief, after quality.ChapterValidationIssues, diag *domain.GenerationDiagnostics) *quality.ChapterValidateOpts {
	return nil
}
