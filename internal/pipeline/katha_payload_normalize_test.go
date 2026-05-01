package pipeline

import (
	"testing"

	"Katha/internal/domain"
)

func TestNormalizeKathaPayload_duplicateParagraphs(t *testing.T) {
	t.Parallel()
	m := map[string]interface{}{
		"opening": "First paragraph about r/a work with concrete detail.\n\nFirst paragraph about r/a work with concrete detail.\n\nThird adds new angle on shipping.",
	}
	d := NormalizeKathaPayload(m)
	if d.RemovedDuplicateParagraphs < 1 {
		t.Fatalf("expected duplicate removal, diag=%+v opening=%q", d, m["opening"])
	}
}

func TestIsNearDuplicate_similarButDistinct(t *testing.T) {
	t.Parallel()
	a := "Shipped the auth hardening end to end with tests."
	b := "The hardest part was deciding what not to automate yet."
	if IsNearDuplicate(a, b) {
		t.Fatal("expected distinct paragraphs")
	}
}

func TestNormalizationDiagnosticsSignificant(t *testing.T) {
	t.Parallel()
	if NormalizationDiagnosticsSignificant(domain.NormalizationDiagnostics{}) {
		t.Fatal("empty should not be significant")
	}
	if !NormalizationDiagnosticsSignificant(domain.NormalizationDiagnostics{RemovedDuplicateParagraphs: 1}) {
		t.Fatal("expected significant")
	}
}
