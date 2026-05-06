package pipeline

import (
	"testing"

	"github.com/acltabontabon/katha/internal/domain"
	"github.com/acltabontabon/katha/internal/quality"
)

func TestApplyContentRepairDiagnostics(t *testing.T) {
	diag := &domain.GenerationDiagnostics{}
	before := quality.ChapterValidationIssues{Title: []string{"too short"}}
	after := quality.ChapterValidationIssues{}
	repairedFields := []string{"title"}

	applyContentRepairDiagnostics(diag, before, after, repairedFields)

	if !diag.ContentRepairAttempted {
		t.Errorf("expected ContentRepairAttempted to be true")
	}
	if len(diag.ContentRepairFields) != 1 || diag.ContentRepairFields[0] != "title" {
		t.Errorf("unexpected ContentRepairFields: %v", diag.ContentRepairFields)
	}
}
