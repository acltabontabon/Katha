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
	tr := domain.TimeRange{Preset: domain.RangeWeekly, From: time.Date(2026, 4, 1, 0, 0, 0, 0, time.UTC), To: time.Date(2026, 4, 7, 0, 0, 0, 0, time.UTC)}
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
		iss := validateChapterTitle(ch, thread, frags, nil, nil, tr, "chapter")
		if len(iss) == 0 {
			t.Fatalf("expected invalid title %q", tc.title)
		}
	}
}

func TestValidateChapterTitle_validExamples(t *testing.T) {
	thread, frags := threadAndFrags()
	tr := domain.TimeRange{Preset: domain.RangeWeekly, From: time.Date(2026, 4, 1, 0, 0, 0, 0, time.UTC), To: time.Date(2026, 4, 7, 0, 0, 0, 0, time.UTC)}
	valid := []string{
		"The Setup Started to Hold",
		"Making the Local Writer Feel Real",
		"When the Seams Became Visible",
		"The Tools Started to Connect",
		"Cleaning Up the Date Range Path",
	}
	for _, title := range valid {
		ch := domain.ChapterNarrative{Title: title, Body: []string{"p1.", "p2."}}
		iss := validateChapterTitle(ch, thread, frags, nil, nil, tr, "chapter")
		if len(iss) > 0 {
			t.Fatalf("expected valid title %q, got %v", title, iss)
		}
	}
}

func TestValidateChapterTitle_oneProjectWithStoryAngle(t *testing.T) {
	thread, frags := threadAndFrags()
	tr := domain.TimeRange{Preset: domain.RangeWeekly, From: time.Date(2026, 4, 1, 0, 0, 0, 0, time.UTC), To: time.Date(2026, 4, 7, 0, 0, 0, 0, time.UTC)}
	ch := domain.ChapterNarrative{Title: "Katha's First Run Got Less Fragile", Body: []string{"x"}}
	iss := validateChapterTitle(ch, thread, frags, nil, nil, tr, "chapter")
	if len(iss) > 0 {
		t.Fatalf("expected valid possessive arc title, got %v", iss)
	}
}

func TestValidateChapterTitle_duplicateDisallowedAcrossWeeklyMonthly(t *testing.T) {
	thread, frags := threadAndFrags()
	from := time.Date(2026, 4, 1, 0, 0, 0, 0, time.UTC)
	toW := time.Date(2026, 4, 7, 0, 0, 0, 0, time.UTC)
	trWeek := domain.TimeRange{Preset: domain.RangeWeekly, From: from, To: toW}
	title := "The Setup Started to Hold"
	recent := []domain.RecentChapterDedup{{
		Title:           title,
		RangePreset:     domain.RangeMonthly,
		RangeStart:      from.Format(time.RFC3339Nano),
		RangeEnd:        time.Date(2026, 4, 30, 0, 0, 0, 0, time.UTC).Format(time.RFC3339Nano),
		MaterialSources: []string{"acme/katha", "acme/litmus"},
	}}
	ch := domain.ChapterNarrative{Title: title, Body: []string{"p."}}
	iss := validateChapterTitle(ch, thread, frags, nil, recent, trWeek, "chapter")
	if len(iss) == 0 {
		t.Fatal("expected duplicate-title issue for overlapping week vs month identity")
	}
}

func TestValidateChapterTitle_sameIdentityAllowsExactReuse(t *testing.T) {
	thread, frags := threadAndFrags()
	from := time.Date(2026, 4, 1, 0, 0, 0, 0, time.UTC)
	to := time.Date(2026, 4, 30, 0, 0, 0, 0, time.UTC)
	tr := domain.TimeRange{Preset: domain.RangeMonthly, From: from, To: to}
	title := "The Setup Started to Hold"
	recent := []domain.RecentChapterDedup{{
		Title:           title,
		RangePreset:     domain.RangeMonthly,
		RangeStart:      from.Format(time.RFC3339Nano),
		RangeEnd:        to.Format(time.RFC3339Nano),
		MaterialSources: []string{"acme/katha", "acme/litmus"},
	}}
	ch := domain.ChapterNarrative{Title: title, Body: []string{"p."}}
	iss := validateChapterTitle(ch, thread, frags, nil, recent, tr, "monthly_arc")
	if len(iss) > 0 {
		t.Fatalf("same chapter identity should allow exact title reuse, got %v", iss)
	}
}

func TestValidateChapterTitle_nearDuplicateVsRecent(t *testing.T) {
	thread, frags := threadAndFrags()
	tr := domain.TimeRange{Preset: domain.RangeWeekly, From: time.Date(2026, 4, 1, 0, 0, 0, 0, time.UTC), To: time.Date(2026, 4, 7, 0, 0, 0, 0, time.UTC)}
	prev := "The Local Writer Started Feeling Real"
	recent := []domain.RecentChapterDedup{{
		Title:           prev,
		RangePreset:     domain.RangeWeekly,
		RangeStart:      time.Date(2026, 3, 1, 0, 0, 0, 0, time.UTC).Format(time.RFC3339Nano),
		RangeEnd:        time.Date(2026, 3, 7, 0, 0, 0, 0, time.UTC).Format(time.RFC3339Nano),
		MaterialSources: []string{"other/repo"},
	}}
	ch := domain.ChapterNarrative{Title: prev + " Today", Body: []string{"p."}}
	iss := validateChapterTitle(ch, thread, frags, nil, recent, tr, "chapter")
	if len(iss) == 0 {
		t.Fatal("expected near-duplicate title vs recent chapter")
	}
}

func TestValidateChapterTitle_recentTitlesListWithoutDedup(t *testing.T) {
	thread, frags := threadAndFrags()
	tr := domain.TimeRange{Preset: domain.RangeWeekly, From: time.Date(2026, 4, 1, 0, 0, 0, 0, time.UTC), To: time.Date(2026, 4, 7, 0, 0, 0, 0, time.UTC)}
	title := "When the Seams Became Visible"
	ch := domain.ChapterNarrative{Title: title, Body: []string{"p."}}
	iss := validateChapterTitle(ch, thread, frags, []string{title}, nil, tr, "chapter")
	if len(iss) == 0 {
		t.Fatal("expected collision with recentTitles when no identity match in dedup")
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
		iss := validateChapterTitle(ch2, thread, frags, nil, nil, tr, mode)
		if len(iss) > 0 {
			t.Fatalf("derive title should validate mode=%s title=%q issues=%v", mode, got, iss)
		}
	}
}
