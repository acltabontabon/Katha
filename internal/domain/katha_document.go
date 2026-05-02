package domain

import (
	"fmt"
	"strings"
	"time"
)

// ChapterSourceTouched is persisted provenance for how many sources shaped the chapter.
type ChapterSourceTouched struct {
	Provider         string `json:"provider"` // github | gitlab | mixed
	MainSources      int    `json:"mainSources"`
	SmallerTouches   int    `json:"smallerTouches"`
	ScannedSources   int    `json:"scannedSources"`
}

// ChapterNarrative is the validated main story block (first-person journal voice).
type ChapterNarrative struct {
	Number       int      `json:"number"`
	Title        string   `json:"title"`
	OpeningLine  string   `json:"openingLine"`
	Body         []string `json:"body"`
	ClosingLine  *string  `json:"closingLine"`
	Tags         []string `json:"tags"`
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

func formatChapterRangeLabel(tr TimeRange) string {
	from := tr.From
	to := tr.To
	if from.IsZero() || to.IsZero() {
		return ""
	}
	switch tr.Preset {
	case RangeWeekly:
		return "Past week"
	case RangeMonthly:
		return "Past month"
	case RangeYTD:
		return fmt.Sprintf("%d to date", from.Year())
	case RangeCustom:
		if from.Year() == to.Year() {
			if from.Format("2006-01-02") == to.Format("2006-01-02") {
				return from.Format("January 2, 2006")
			}
			return fmt.Sprintf("%s – %s", from.Format("Jan 2"), to.Format("Jan 2, 2006"))
		}
		return fmt.Sprintf("%s – %s", from.Format("Jan 2, 2006"), to.Format("Jan 2, 2006"))
	default:
		if from.Year() == to.Year() {
			return fmt.Sprintf("%s – %s", from.Format("Jan 2"), to.Format("Jan 2, 2006"))
		}
		return fmt.Sprintf("%s – %s", from.Format("Jan 2, 2006"), to.Format("Jan 2, 2006"))
	}
}
