package domain

import (
	"strings"
	"time"
)

// FieldNoteMaxSpan is the maximum inclusive duration for a custom range to use the FIELD NOTE label.
const FieldNoteMaxSpan = 72 * time.Hour

// ChapterSourceTouched is persisted provenance for how many sources shaped the chapter.
type ChapterSourceTouched struct {
	Provider       string `json:"provider"` // github | gitlab | mixed
	MainSources    int    `json:"mainSources"`
	SmallerTouches int    `json:"smallerTouches"`
	ScannedSources int    `json:"scannedSources"`
}

// ChapterEvidenceGroup is one labeled cluster under carryForward.evidence.
type ChapterEvidenceGroup struct {
	Label string   `json:"label"`
	Items []string `json:"items"`
}

// ChapterCarryForward is reusable post-story value (1:1, reviews, retros).
type ChapterCarryForward struct {
	Summary       string                 `json:"summary"`
	TalkingPoints []string               `json:"talkingPoints"`
	Evidence      []ChapterEvidenceGroup `json:"evidence"`
	Takeaway      string                 `json:"takeaway"`
	NextThread    string                 `json:"nextThread"`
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

// ChapterRangePresentation builds API-facing range strings plus a human label.
func ChapterRangePresentation(tr TimeRange) (start, end, label string) {
	start = tr.From.UTC().Format(time.RFC3339)
	end = tr.To.UTC().Format(time.RFC3339)
	label = formatChapterRangeLabel(tr)
	return start, end, label
}

func chapterStoryModeUpper(tr TimeRange) string {
	from, to := tr.From.UTC(), tr.To.UTC()
	switch tr.Preset {
	case RangeMonthly:
		return "MONTHLY ARC"
	case RangeYTD:
		return "YEAR TO DATE"
	case RangeCustom:
		if !from.IsZero() && !to.IsZero() && to.Sub(from) <= FieldNoteMaxSpan {
			return "FIELD NOTE"
		}
		return "CHAPTER"
	case RangeWeekly:
		return "CHAPTER"
	default:
		return "CHAPTER"
	}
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
	mode := chapterStoryModeUpper(tr)
	dates := formatChapterRangeDates(from, to)
	if dates == "" {
		return mode
	}
	return mode + " · " + dates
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
