package pipeline

import (
	"testing"

	"github.com/acltabontabon/katha/internal/domain"
)

// TestApplyContentRepairDiagnostics_NoFirstIssuesLeavesDiagUntouched locks in the contract that
// when the first validation pass surfaces no issues, no content-repair diagnostic is recorded —
// the failure card should not falsely advertise a repair attempt that never happened.
func TestApplyContentRepairDiagnostics_NoFirstIssuesLeavesDiagUntouched(t *testing.T) {
	diag := &domain.GenerationDiagnostics{}
	var before, after ChapterValidationIssues
	applyContentRepairDiagnostics(diag, before, after, nil)
	if diag.ContentRepairAttempted {
		t.Fatalf("ContentRepairAttempted must stay false when no first-pass issues")
	}
	if diag.ContentRepairFields != nil {
		t.Fatalf("ContentRepairFields must stay nil when no first-pass issues, got %v", diag.ContentRepairFields)
	}
	if diag.ValidationReasonsBeforeRepair != nil {
		t.Fatalf("ValidationReasonsBeforeRepair must stay nil when no first-pass issues, got %v", diag.ValidationReasonsBeforeRepair)
	}
	if diag.ValidationReasonsAfterRepair != nil {
		t.Fatalf("ValidationReasonsAfterRepair must stay nil when no first-pass issues, got %v", diag.ValidationReasonsAfterRepair)
	}
}

// TestApplyContentRepairDiagnostics_RepairFixesAllIssues covers the success path: before-repair has
// reasons, after-repair is clean, ContentRepairAttempted is true, and ContentRepairFields preserves
// the per-field repair list (used by the failure card to render which fields were touched).
func TestApplyContentRepairDiagnostics_RepairFixesAllIssues(t *testing.T) {
	diag := &domain.GenerationDiagnostics{}
	before := ChapterValidationIssues{
		Body: []string{"paragraph sentence count not 2–4"},
	}
	var after ChapterValidationIssues
	applyContentRepairDiagnostics(diag, before, after, []string{"body"})
	if !diag.ContentRepairAttempted {
		t.Fatalf("ContentRepairAttempted must be true when first-pass had issues")
	}
	if len(diag.ContentRepairFields) != 1 || diag.ContentRepairFields[0] != "body" {
		t.Fatalf("ContentRepairFields=%v want [body]", diag.ContentRepairFields)
	}
	if len(diag.ValidationReasonsBeforeRepair) == 0 {
		t.Fatalf("ValidationReasonsBeforeRepair must be populated, got empty")
	}
	if len(diag.ValidationReasonsAfterRepair) != 0 {
		t.Fatalf("ValidationReasonsAfterRepair must be empty when re-validation passes, got %v", diag.ValidationReasonsAfterRepair)
	}
	setContentRepairSucceeded(diag, after)
	if diag.ContentRepairSucceeded != "full" {
		t.Fatalf("ContentRepairSucceeded want full, got %q", diag.ContentRepairSucceeded)
	}
}

func TestSetContentRepairSucceeded_PartialWhenOptionalDropped(t *testing.T) {
	diag := &domain.GenerationDiagnostics{ContentRepairAttempted: true}
	diag.OptionalFieldsDropped = []string{"carryForward.whatThisSays"}
	var clean ChapterValidationIssues
	setContentRepairSucceeded(diag, clean)
	if diag.ContentRepairSucceeded != "partial" {
		t.Fatalf("want partial, got %q", diag.ContentRepairSucceeded)
	}
}

// TestApplyContentRepairDiagnostics_RepairLeavesIssuesAfterRebalance is the failure-after-repair
// case the new diagnostic fields exist for: the failure card should show what changed (before) and
// what is still failing (after). Empty repaired fields is allowed when no per-field branch ran.
func TestApplyContentRepairDiagnostics_RepairLeavesIssuesAfterRebalance(t *testing.T) {
	diag := &domain.GenerationDiagnostics{}
	before := ChapterValidationIssues{
		Body: []string{"paragraph sentence count not 2–4"},
	}
	after := ChapterValidationIssues{
		Body: []string{"paragraph too long for year_to_date (max 5 sentences)"},
	}
	applyContentRepairDiagnostics(diag, before, after, []string{"body"})
	if !diag.ContentRepairAttempted {
		t.Fatalf("ContentRepairAttempted must be true")
	}
	if len(diag.ValidationReasonsBeforeRepair) == 0 {
		t.Fatalf("ValidationReasonsBeforeRepair must be populated")
	}
	if len(diag.ValidationReasonsAfterRepair) == 0 {
		t.Fatalf("ValidationReasonsAfterRepair must be populated when validation still fails")
	}
}

// TestApplyContentRepairDiagnostics_NilDiagSafe guards against a nil receiver crash; the helper
// is called from chapter_generate.go where diag should always be non-nil, but the helper should
// not panic if a future caller forgets.
func TestApplyContentRepairDiagnostics_NilDiagSafe(t *testing.T) {
	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("nil diag must not panic, got %v", r)
		}
	}()
	applyContentRepairDiagnostics(nil, ChapterValidationIssues{Body: []string{"x"}}, ChapterValidationIssues{}, []string{"body"})
}
