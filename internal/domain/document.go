package domain

import (
	"context"
	"strings"
	"time"
)

type JournalGenerator interface {
	Generate(ctx context.Context, rangeActivity RangeActivity, weekly WeeklyActivity, rawActivities []RawActivity, req GenerationRequest) (Katha, error)
}

type JournalStore interface {
	Save(ctx context.Context, story Katha) error
	List(ctx context.Context) ([]Katha, error)
}

// FieldNoteMaxSpan is the maximum inclusive duration for a custom range to use field_note writing mode.
const FieldNoteMaxSpan = 72 * time.Hour

// CarryForwardVersionV2 is the JSON version for range-aware post-chapter work memory.
const CarryForwardVersionV2 = 2

// SourceActivityCounts is persisted with a chapter (GitHub fetch summary, not secrets).
type SourceActivityCounts struct {
	Activity int
	Commits  int
	PRs      int
	Issues   int
	Repos    int
}

// SourceMetadata describes where chapter evidence came from (persisted, non-secret).
type SourceMetadata struct {
	Provider string `json:"provider"`
	Host     string `json:"host"`
	Scope    string `json:"scope,omitempty"`
}

// ChapterSummary is a lightweight row for chapter lists (SQLite source of truth).
type ChapterSummary struct {
	ID         string
	Title      string
	RangeType  string
	RangeStart string
	RangeEnd   string
	CreatedAt  time.Time
}

// RecentChapterDedup is a snapshot of a saved chapter used for overlap-aware similarity checks.
type RecentChapterDedup struct {
	Title           string
	ClosingLine     string
	RangePreset     RangePreset // persisted chapters.range_type
	RangeStart      string
	RangeEnd        string
	MaterialSources []string // fragment Source values from persisted material (deduped, lowercased)
	OpeningLine     string   // for thread-vs-recent similarity
	ThreadSummary   string   // material.thread.summary when present
}

// ChapterSourceTouched is persisted provenance for how many sources shaped the chapter.
type ChapterSourceTouched struct {
	Provider       string `json:"provider"` // github | gitlab | mixed
	MainSources    int    `json:"mainSources"`
	SmallerTouches int    `json:"smallerTouches"`
	ScannedSources int    `json:"scannedSources"`
}

// ChapterEvidenceGroup is legacy v1 carry-forward evidence (SQLite may still contain it).
type ChapterEvidenceGroup struct {
	Label string   `json:"label"`
	Items []string `json:"items"`
}

// ChapterCarryForward is post-chapter work memory (v2) or legacy v1 shape when Version != CarryForwardVersionV2.
type ChapterCarryForward struct {
	Version int `json:"version,omitempty"`

	// Legacy v1 (omitted in new generation)
	Summary       string                 `json:"summary,omitempty"`
	TalkingPoints []string               `json:"talkingPoints,omitempty"`
	Evidence      []ChapterEvidenceGroup `json:"evidence,omitempty"`
	Takeaway      string                 `json:"takeaway,omitempty"`
	NextThread    string                 `json:"nextThread,omitempty"`

	// v2 field_note: Takeaway (1–2 sentences) + KeepGoingWith (2–4 short items)
	KeepGoingWith []string `json:"keepGoingWith,omitempty"`

	// v2 chapter (4–14d / weekly)
	WhatMovedForward string `json:"whatMovedForward,omitempty"`
	WhyItMattered    string `json:"whyItMattered,omitempty"`
	WhatToContinue   string `json:"whatToContinue,omitempty"`

	// v2 monthly_arc / year_to_date (WhatToContinue shared with chapter shape)
	OneSentence           string   `json:"oneSentence,omitempty"`
	WhatMovedForwardLines []string `json:"whatMovedForwardLines,omitempty"`
	WhatThisSays          string   `json:"whatThisSays,omitempty"`
}

// IsCarryForwardV2 reports whether this block uses the v2 work-memory schema.
func (cf *ChapterCarryForward) IsCarryForwardV2() bool {
	return cf != nil && cf.Version == CarryForwardVersionV2
}

// WorkMemoryPlainText concatenates all v2 strings and bullets for overlap / stock-phrase checks.
func (cf *ChapterCarryForward) WorkMemoryPlainText() string {
	if cf == nil {
		return ""
	}
	var b strings.Builder
	if cf.Version == CarryForwardVersionV2 {
		b.WriteString(cf.Takeaway)
		b.WriteByte(' ')
		b.WriteString(strings.Join(cf.KeepGoingWith, " "))
		b.WriteByte(' ')
		b.WriteString(cf.WhatMovedForward)
		b.WriteByte(' ')
		b.WriteString(cf.WhyItMattered)
		b.WriteByte(' ')
		b.WriteString(cf.WhatToContinue)
		b.WriteByte(' ')
		b.WriteString(cf.OneSentence)
		b.WriteByte(' ')
		b.WriteString(strings.Join(cf.WhatMovedForwardLines, " "))
		b.WriteByte(' ')
		b.WriteString(cf.WhatThisSays)
		return b.String()
	}
	b.WriteString(cf.Summary)
	b.WriteByte(' ')
	b.WriteString(strings.Join(cf.TalkingPoints, " "))
	b.WriteByte(' ')
	b.WriteString(cf.Takeaway)
	b.WriteByte(' ')
	b.WriteString(cf.NextThread)
	for _, g := range cf.Evidence {
		b.WriteByte(' ')
		b.WriteString(g.Label)
		for _, it := range g.Items {
			b.WriteByte(' ')
			b.WriteString(it)
		}
	}
	return b.String()
}

// ChapterNarrative is the validated main story block (first-person journal voice).
type ChapterNarrative struct {
	Number       int                  `json:"number"`
	Title        string               `json:"title"`
	OpeningLine  string               `json:"openingLine"`
	Body         []string             `json:"body"`
	ClosingLine  *string              `json:"closingLine"`
	Tags         []string             `json:"tags"`
	CarryForward *ChapterCarryForward `json:"carryForward,omitempty"`
	Thread       MaterialThread       `json:"thread,omitempty"`
	RangeLabel   string               `json:"rangeLabel,omitempty"`
}

// MaterialFragment groups evidence slips by source/theme.
type MaterialFragment struct {
	Source  string   `json:"source"`
	Label   string   `json:"label"`
	Details []string `json:"details"`
}

// MaterialThread is the reflective “shape behind the work”.
type MaterialThread struct {
	Label   string `json:"label"`
	Summary string `json:"summary"`
}

// ChapterMaterial holds pre-story fragments and the thread summary.
type ChapterMaterial struct {
	Fragments []MaterialFragment `json:"fragments"`
	Thread    MaterialThread     `json:"thread"`
}

// Katha is one generated chapter: normalized narrative plus material for the UI.
type Katha struct {
	ID        string    `json:"id"`
	CreatedAt time.Time `json:"createdAt"`
	Range     TimeRange `json:"-"`

	Source         ChapterSourceTouched `json:"source"`
	Chapter        ChapterNarrative     `json:"chapter"`
	Material       ChapterMaterial      `json:"material"`
	Generation     GenerationInfo       `json:"generation"`
	SourceMetadata SourceMetadata       `json:"sourceMetadata,omitempty"`
}

// ChapterTitle returns the display title (SQLite title column, archive rail).
func (k Katha) ChapterTitle() string {
	return strings.TrimSpace(k.Chapter.Title)
}

// ChapterRangePresentation builds API-facing range strings plus a human label (date span only, no preset prefix).
func ChapterRangePresentation(tr TimeRange) (start, end, label string) {
	start = tr.From.UTC().Format(time.RFC3339)
	end = tr.To.UTC().Format(time.RFC3339)
	label = formatChapterRangeLabel(tr)
	return start, end, label
}

// formatChapterRangeDates returns e.g. "APR 29 - APR 30, 2026" or "JAN 1 - MAY 2, 2026" (months uppercased).
func formatChapterRangeDates(from, to time.Time) string {
	from = from.UTC()
	to = to.UTC()
	if from.IsZero() || to.IsZero() {
		return ""
	}
	sameDay := from.Year() == to.Year() && from.Month() == to.Month() && from.Day() == to.Day()
	if sameDay {
		return strings.ToUpper(to.Format("Jan 2, 2006"))
	}
	if from.Year() == to.Year() {
		left := strings.ToUpper(from.Format("Jan 2"))
		right := strings.ToUpper(to.Format("Jan 2, 2006"))
		return left + " - " + right
	}
	left := strings.ToUpper(from.Format("Jan 2, 2006"))
	right := strings.ToUpper(to.Format("Jan 2, 2006"))
	return left + " - " + right
}

func formatChapterRangeLabel(tr TimeRange) string {
	from := tr.From.UTC()
	to := tr.To.UTC()
	if from.IsZero() || to.IsZero() {
		return ""
	}
	return formatChapterRangeDates(from, to)
}

// WritingModeForChapterPrompt selects tone guidance for the chapter writer (field_note | chapter | monthly_arc | year_to_date).
func WritingModeForChapterPrompt(tr TimeRange) string {
	from, to := tr.From.UTC(), tr.To.UTC()
	switch tr.Preset {
	case RangeMonthly:
		return "monthly_arc"
	case RangeYTD:
		return "year_to_date"
	case RangeCustom:
		if !from.IsZero() && !to.IsZero() && to.Sub(from) <= FieldNoteMaxSpan {
			return "field_note"
		}
		return "chapter"
	case RangeWeekly:
		return "chapter"
	default:
		return "chapter"
	}
}
