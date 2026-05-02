package pipeline

import "testing"

func TestDeriveYTDTitleFromYearBrief_EmptyBrief(t *testing.T) {
	yb := YearBrief{}
	if _, ok := DeriveYTDTitleFromYearBrief(yb, nil, ""); ok {
		t.Fatal("expected no title from empty brief")
	}
}

func TestDeriveYTDTitleFromYearBrief_Deterministic(t *testing.T) {
	yb := YearBrief{
		Themes: []YearBriefTheme{
			{
				Title:    "date range cleanup",
				Evidence: []string{"journal path", "time range tabs"},
				Projects: []string{"acme/katha"},
			},
		},
	}
	a, okA := DeriveYTDTitleFromYearBrief(yb, nil, "")
	b, okB := DeriveYTDTitleFromYearBrief(yb, nil, "")
	if !okA || !okB {
		t.Fatalf("expected success, okA=%v okB=%v titles %q %q", okA, okB, a, b)
	}
	if a != b {
		t.Fatalf("deterministic mismatch: %q vs %q", a, b)
	}
	if len(validateTitleCore(a)) > 0 {
		t.Fatalf("derived title failed core validation: %v title=%q", validateTitleCore(a), a)
	}
}
