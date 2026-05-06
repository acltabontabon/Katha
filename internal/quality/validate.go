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

// ValidateGeneratedChapter checks a freshly generated chapter against the
// current run's material only. It does not consult prior chapter titles,
// closings, or dedup metadata: every Katha generation is stateless toward
// previous runs.
func ValidateGeneratedChapter(ch domain.ChapterNarrative, thread domain.MaterialThread, frags []domain.MaterialFragment, writingMode string, relax SimilarityRelaxContext, opts *ChapterValidateOpts) ChapterValidationIssues {
	_ = relax
	_ = opts
	var iss ChapterValidationIssues
	iss.Title = validateChapterTitle(ch, thread, frags, writingMode)
	iss.ClosingLine = validateClosingLine(ch, thread, frags, writingMode)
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

// ComputeSimilarityRelaxContext is retained for forward-compatibility but no
// longer consults prior chapters: with stateless generation, similarity to
// previously generated chapters is not part of validation.
func ComputeSimilarityRelaxContext(current domain.TimeRange, currentFrags []domain.MaterialFragment) SimilarityRelaxContext {
	return SimilarityRelaxContext{}
}

func NormalizeChapterCarryForwardInPlace(ch *domain.ChapterNarrative) {}
func ScrubCarryForwardInPlace(ch *domain.ChapterNarrative)            {}
