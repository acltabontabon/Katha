package domain

import (
	"testing"
	"time"
)

func mustParseRFC3339(t *testing.T, s string) time.Time {
	t.Helper()
	x, err := time.Parse(time.RFC3339, s)
	if err != nil {
		t.Fatal(err)
	}
	return x
}

func TestChapterRangePresentation_weekly(t *testing.T) {
	from := time.Date(2026, 4, 25, 0, 0, 0, 0, time.UTC)
	to := time.Date(2026, 5, 2, 23, 59, 59, 0, time.UTC)
	start, end, label := ChapterRangePresentation(TimeRange{Preset: RangeWeekly, From: from, To: to})
	if label != "CHAPTER · APR 25 - MAY 2, 2026" {
		t.Fatalf("label=%q", label)
	}
	if start == "" || end == "" {
		t.Fatalf("start/end empty")
	}
	if WritingModeForChapterPrompt(TimeRange{Preset: RangeWeekly, From: from, To: to}) != "chapter" {
		t.Fatal("writing mode")
	}
}

func TestChapterRangePresentation_monthly(t *testing.T) {
	from := time.Date(2026, 4, 2, 0, 0, 0, 0, time.UTC)
	to := time.Date(2026, 5, 2, 0, 0, 0, 0, time.UTC)
	_, _, label := ChapterRangePresentation(TimeRange{Preset: RangeMonthly, From: from, To: to})
	if label != "MONTHLY ARC · APR 2 - MAY 2, 2026" {
		t.Fatalf("label=%q", label)
	}
	if WritingModeForChapterPrompt(TimeRange{Preset: RangeMonthly, From: from, To: to}) != "monthly_arc" {
		t.Fatal("writing mode")
	}
}

func TestChapterRangePresentation_ytd(t *testing.T) {
	from := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	to := time.Date(2026, 5, 2, 12, 0, 0, 0, time.UTC)
	_, _, label := ChapterRangePresentation(TimeRange{Preset: RangeYTD, From: from, To: to})
	if label != "YEAR TO DATE · JAN 1 - MAY 2, 2026" {
		t.Fatalf("label=%q", label)
	}
	if WritingModeForChapterPrompt(TimeRange{Preset: RangeYTD, From: from, To: to}) != "year_to_date" {
		t.Fatal("writing mode")
	}
}

func TestChapterRangePresentation_fieldNote_customShort(t *testing.T) {
	from := mustParseRFC3339(t, "2026-04-29T08:00:00Z")
	to := mustParseRFC3339(t, "2026-04-30T18:00:00Z")
	_, _, label := ChapterRangePresentation(TimeRange{Preset: RangeCustom, From: from, To: to})
	if label != "FIELD NOTE · APR 29 - APR 30, 2026" {
		t.Fatalf("label=%q", label)
	}
	if WritingModeForChapterPrompt(TimeRange{Preset: RangeCustom, From: from, To: to}) != "field_note" {
		t.Fatal("writing mode")
	}
}

func TestChapterRangePresentation_chapter_customLong(t *testing.T) {
	from := mustParseRFC3339(t, "2026-04-25T00:00:00Z")
	to := mustParseRFC3339(t, "2026-05-02T00:00:00Z")
	_, _, label := ChapterRangePresentation(TimeRange{Preset: RangeCustom, From: from, To: to})
	if label != "CHAPTER · APR 25 - MAY 2, 2026" {
		t.Fatalf("label=%q", label)
	}
	if WritingModeForChapterPrompt(TimeRange{Preset: RangeCustom, From: from, To: to}) != "chapter" {
		t.Fatal("writing mode")
	}
}

func TestChapterRangePresentation_sameDay(t *testing.T) {
	d := time.Date(2026, 6, 1, 10, 0, 0, 0, time.UTC)
	_, _, label := ChapterRangePresentation(TimeRange{Preset: RangeWeekly, From: d, To: d})
	if label != "CHAPTER · JUN 1, 2026" {
		t.Fatalf("label=%q", label)
	}
}

func TestChapterRangePresentation_crossYear(t *testing.T) {
	from := time.Date(2025, 12, 28, 0, 0, 0, 0, time.UTC)
	to := time.Date(2026, 1, 3, 0, 0, 0, 0, time.UTC)
	_, _, label := ChapterRangePresentation(TimeRange{Preset: RangeCustom, From: from, To: to})
	if label != "CHAPTER · DEC 28, 2025 - JAN 3, 2026" {
		t.Fatalf("label=%q", label)
	}
}

func TestChapterRangePresentation_fieldNote_boundary72h(t *testing.T) {
	from := mustParseRFC3339(t, "2026-04-29T00:00:00Z")
	to := from.Add(FieldNoteMaxSpan)
	_, _, label := ChapterRangePresentation(TimeRange{Preset: RangeCustom, From: from, To: to})
	if label != "FIELD NOTE · APR 29 - MAY 2, 2026" {
		t.Fatalf("label=%q", label)
	}
}

func TestChapterRangePresentation_customJustOverFieldNote(t *testing.T) {
	from := mustParseRFC3339(t, "2026-04-29T00:00:00Z")
	to := from.Add(FieldNoteMaxSpan + time.Second)
	_, _, label := ChapterRangePresentation(TimeRange{Preset: RangeCustom, From: from, To: to})
	if want := "CHAPTER · APR 29 - MAY 2, 2026"; label != want {
		t.Fatalf("label=%q want %q", label, want)
	}
}
