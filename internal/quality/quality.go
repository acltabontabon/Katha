package quality

import (
	"github.com/acltabontabon/katha/internal/domain"
)

type ChapterValidationIssues struct {
	Title             []string
	OpeningLine       []string
	Body              []string
	ClosingLine       []string
	Tags              []string
	ThreadLabel       []string
	ThreadSummary     []string
	MaterialFragments []string
	CarryForward      []string
}

func (c *ChapterValidationIssues) Any() bool {
	return len(c.Title) > 0 || len(c.OpeningLine) > 0 || len(c.Body) > 0 || len(c.ClosingLine) > 0 ||
		len(c.Tags) > 0 || len(c.ThreadLabel) > 0 || len(c.ThreadSummary) > 0 || len(c.MaterialFragments) > 0 ||
		len(c.CarryForward) > 0
}

type ChapterValidateOpts struct {
	AllowEmptyYTDWhatThisSays bool
}

type SimilarityRelaxContext struct {
	RelaxRecentSimilarity bool
}

func ValidateGeneratedChapter(ch domain.ChapterNarrative, thread domain.MaterialThread, frags []domain.MaterialFragment, recentTitles []string, recentClosing []string, recentHints []string, recentDedup []domain.RecentChapterDedup, currentRange domain.TimeRange, writingMode string, relax SimilarityRelaxContext, opts *ChapterValidateOpts) ChapterValidationIssues {
	_ = recentClosing
	_ = recentHints
	_ = relax
	_ = opts
	var iss ChapterValidationIssues
	iss.Title = validateChapterTitle(ch, thread, frags, recentTitles, recentDedup, currentRange, writingMode)
	iss.ClosingLine = validateClosingLine(ch, thread, frags, recentDedup, currentRange, writingMode)
	return iss
}

func FlattenChapterValidationIssues(iss ChapterValidationIssues) []string {
	var out []string
	out = append(out, iss.Title...)
	out = append(out, iss.OpeningLine...)
	out = append(out, iss.Body...)
	out = append(out, iss.ClosingLine...)
	out = append(out, iss.Tags...)
	out = append(out, iss.ThreadLabel...)
	out = append(out, iss.ThreadSummary...)
	out = append(out, iss.MaterialFragments...)
	out = append(out, iss.CarryForward...)
	return out
}

func ComputeSimilarityRelaxContext(current domain.TimeRange, currentFrags []domain.MaterialFragment, recent []domain.RecentChapterDedup) SimilarityRelaxContext {
	return SimilarityRelaxContext{}
}

func NormalizeChapterCarryForwardInPlace(ch *domain.ChapterNarrative) {}
func ScrubCarryForwardInPlace(ch *domain.ChapterNarrative) {}
