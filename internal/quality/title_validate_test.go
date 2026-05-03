package quality

import (
	"strings"
	"testing"
	"time"

	"github.com/acltabontabon/katha/internal/domain"
)

func threadAndFrags() (domain.MaterialThread, []domain.MaterialFragment) {
	return domain.MaterialThread{
			Label:   "activity",
			Summary: "Several repositories saw commits during the window.",
		}, []domain.MaterialFragment{
			{Source: "acme/katha", Label: "Katha", Details: []string{"local writer flow"}},
			{Source: "acme/litmus", Label: "Litmus", Details: []string{"encryptor path"}},
		}
}

func TestValidateChapterTitle_invalidRepoListsAndGeneric(t *testing.T) {
	thread, frags := threadAndFrags()
	cases := []struct {
		title string
	}{
		{"Katha, Litmus, and the Encryptor"},
		{"Katha, George, and the Setup"},
		{"Refactoring and Tooling Improvements"},
		{"Building the Foundations"},
		{"Progress Across Projects"},
		{"Quiet Refinement"},
	}
	for _, tc := range cases {
		ch := domain.ChapterNarrative{Title: tc.title, Body: []string{"p."}}
		iss := validateChapterTitle(ch, thread, frags, "chapter")
		if len(iss) == 0 {
			t.Fatalf("expected invalid title %q", tc.title)
		}
	}
}

func TestValidateChapterTitle_validExamples(t *testing.T) {
	thread, frags := threadAndFrags()
	valid := []string{
		"The Setup Started to Hold",
		"Making the Local Writer Feel Real",
		"When the Seams Became Visible",
		"The Tools Started to Connect",
		"Cleaning Up the Date Range Path",
	}
	for _, title := range valid {
		ch := domain.ChapterNarrative{Title: title, Body: []string{"p1.", "p2."}}
		iss := validateChapterTitle(ch, thread, frags, "chapter")
		if len(iss) > 0 {
			t.Fatalf("expected valid title %q, got %v", title, iss)
		}
	}
}

func TestValidateChapterTitle_oneProjectWithStoryAngle(t *testing.T) {
	thread, frags := threadAndFrags()
	ch := domain.ChapterNarrative{Title: "Katha's First Run Got Less Fragile", Body: []string{"x"}}
	iss := validateChapterTitle(ch, thread, frags, "chapter")
	if len(iss) > 0 {
		t.Fatalf("expected valid possessive arc title, got %v", iss)
	}
}

// Stateless contract: previously generated chapter titles must not influence
// validation. A title that exactly matches a hypothetical prior chapter is
// accepted as long as it satisfies the intrinsic rules.
func TestValidateChapterTitle_doesNotConsultPriorChapters(t *testing.T) {
	thread, frags := threadAndFrags()
	title := "The Setup Started to Hold"
	ch := domain.ChapterNarrative{Title: title, Body: []string{"p."}}
	iss := validateChapterTitle(ch, thread, frags, "chapter")
	if len(iss) > 0 {
		t.Fatalf("title should validate purely on its own merits, got %v", iss)
	}
}

func TestDeriveDeterministicChapterTitle_passesValidation(t *testing.T) {
	thread, frags := threadAndFrags()
	tr := domain.TimeRange{Preset: domain.RangeWeekly, From: time.Date(2026, 4, 1, 0, 0, 0, 0, time.UTC), To: time.Date(2026, 4, 7, 0, 0, 0, 0, time.UTC)}
	mat := domain.ChapterMaterial{Thread: thread, Fragments: frags}
	ch := domain.ChapterNarrative{Body: []string{"I tightened the writer path."}}
	for _, mode := range []string{"field_note", "chapter", "monthly_arc", "year_to_date"} {
		got := DeriveDeterministicChapterTitle(ch, mat, mode)
		if strings.TrimSpace(got) == "" {
			t.Fatalf("empty derive mode=%s", mode)
		}
		ch2 := ch
		ch2.Title = got
		iss := validateChapterTitle(ch2, thread, frags, mode)
		if len(iss) > 0 {
			t.Fatalf("derive title should validate mode=%s title=%q issues=%v", mode, got, iss)
		}
	}
	_ = tr
}
