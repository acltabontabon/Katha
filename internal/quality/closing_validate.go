package quality

import (
	"regexp"
	"strings"
	"unicode"

	"github.com/acltabontabon/katha/internal/domain"
)

const (
	closingLineMinWords              = 8
	closingLineMaxWords              = 28
	closingLineNearDuplicateJaccard  = 0.85
	closingLineSimilarTitleJaccard   = 0.75
	closingLineSimilarCarryJaccard   = 0.72
	closingMaterialOverlapMin        = 0.16
)

var monthlyWordingRE = regexp.MustCompile(`(?i)\b(the month|this month)\b`)

// interiorSentenceBoundaryRE matches end of one sentence and start of another inside the string.
var interiorSentenceBoundaryRE = regexp.MustCompile(`[.!?]["']?\s+\p{L}`)

var closingAlwaysBannedSubstrings = []string{
	"quiet promise",
	"quiet shaping",
	"felt real",
	"began to take shape",
	"pieces started to connect",
	"laying groundwork",
	"laying the groundwork",
	"foundation was laid",
	"the foundation was laid",
	"progress was made",
	"meaningful progress",
	"clear path forward",
	"tools began to take shape",
	"the tools began to take shape",
	"progress was made across projects",
	"could be trusted",
	"someone could follow",
	"the setup felt",
	"the work was about",
}

var closingAlwaysBannedRegex = []*regexp.Regexp{
	regexp.MustCompile(`(?i)\bjourney\b`),
	regexp.MustCompile(`(?i)\bmoved forward\b`),
}

// closingStructuralBannedRegex matches repetitive closingLine templates (validator rejects with a dedicated message).
var closingStructuralBannedRegex = []*regexp.Regexp{
	regexp.MustCompile(`(?i)\bstopped being\b.*\bstarted\b`),
	regexp.MustCompile(`(?i)\bmattered because\b`),
	regexp.MustCompile(`(?i)\bpath\b[^.?!]{0,40}\bcould follow\b`),
	regexp.MustCompile(`(?i)\bpieces\b[^.?!]{0,30}\bfit\b`),
	regexp.MustCompile(`(?i)\bthe real work was not\b[^.?!]*\bit was\b`),
	regexp.MustCompile(`(?i)\b\w+\s+only\s+works\s+when\b`),
	regexp.MustCompile(`(?i)\bI understood\b[^.?!]*\bonce\b`),
}

// closingFakeDepthWeakPatterns match stock “reflection” shapes; allowed only when closingHasConcreteHinge is true.
var closingFakeDepthWeakPatterns = []*regexp.Regexp{
	regexp.MustCompile(`(?i)\bfelt like\b`),
	regexp.MustCompile(`(?i)\bbecame real\b`),
	regexp.MustCompile(`(?i)\bit was a reminder that\b`),
	regexp.MustCompile(`(?i)\bthis showed that\b`),
	regexp.MustCompile(`(?i)\bthe chapter was about\b`),
}

var closingVacuousImprovementRE = regexp.MustCompile(`(?i)\b(improved|got better)\b`)

var closingHingeTokenREs = []*regexp.Regexp{
	regexp.MustCompile(`(?i)\bbecause\b`),
	regexp.MustCompile(`(?i)\bwhen\b`),
	regexp.MustCompile(`(?i)\bonce\b`),
	regexp.MustCompile(`(?i)\bafter\b`),
	regexp.MustCompile(`(?i)\bby\b`),
	regexp.MustCompile(`(?i)\binstead of\b`),
}

// normalizeClosing collapses whitespace and lowercases for duplicate detection.
func normalizeClosing(s string) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return ""
	}
	fields := strings.Fields(s)
	for i := range fields {
		fields[i] = strings.TrimFunc(fields[i], func(r rune) bool {
			return unicode.IsPunct(r) || unicode.IsSymbol(r)
		})
		fields[i] = strings.ToLower(fields[i])
	}
	return strings.Join(fields, " ")
}

func closingWordCount(s string) int {
	s = strings.TrimSpace(s)
	if s == "" {
		return 0
	}
	return len(strings.Fields(s))
}

func wordTokens(s string) []string {
	s = strings.ToLower(s)
	var out []string
	for _, w := range strings.Fields(s) {
		w = strings.TrimFunc(w, func(r rune) bool {
			return unicode.IsPunct(r) || unicode.IsSymbol(r)
		})
		if w != "" {
			out = append(out, w)
		}
	}
	return out
}

func jaccardWordSets(a, b []string) float64 {
	if len(a) == 0 && len(b) == 0 {
		return 1
	}
	if len(a) == 0 || len(b) == 0 {
		return 0
	}
	setA := map[string]struct{}{}
	for _, w := range a {
		setA[w] = struct{}{}
	}
	inter := 0
	for _, w := range b {
		if _, ok := setA[w]; ok {
			inter++
		}
	}
	union := len(setA)
	for _, w := range b {
		if _, ok := setA[w]; !ok {
			union++
		}
	}
	if union == 0 {
		return 0
	}
	return float64(inter) / float64(union)
}

// materialAnchors returns lowercased substrings that anchor a closing line to concrete work (repos, labels, details).
func materialAnchors(thread domain.MaterialThread, frags []domain.MaterialFragment) []string {
	var anchors []string
	add := func(s string) {
		s = strings.ToLower(strings.TrimSpace(s))
		if len(s) < 2 {
			return
		}
		anchors = append(anchors, s)
	}
	add(thread.Label)
	for _, p := range strings.Fields(thread.Summary) {
		if len(p) >= 4 {
			add(strings.Trim(p, ".,;:!?\"'"))
		}
	}
	for _, f := range frags {
		add(f.Label)
		src := strings.TrimSpace(f.Source)
		if i := strings.LastIndex(src, "/"); i >= 0 && i+1 < len(src) {
			add(src[i+1:])
		}
		add(src)
		for _, d := range f.Details {
			d = strings.TrimSpace(d)
			if len(d) >= 3 {
				add(d)
			}
			for _, w := range strings.Fields(d) {
				w = strings.Trim(w, ".,;:!?\"'")
				if len(w) >= 4 {
					add(strings.ToLower(w))
				}
			}
		}
	}
	return anchors
}

func closingAnchoredInMaterial(lowerClosing string, anchors []string) bool {
	for _, a := range anchors {
		if a != "" && strings.Contains(lowerClosing, a) {
			return true
		}
	}
	return false
}

func closingHasConcreteHinge(lower string) bool {
	for _, re := range closingHingeTokenREs {
		if re.MatchString(lower) {
			return true
		}
	}
	return closingHasNotButHinge(lower)
}

func closingHasNotButHinge(lower string) bool {
	toks := wordTokens(lower)
	for i := 0; i < len(toks); i++ {
		if toks[i] != "not" {
			continue
		}
		for j := i + 1; j < len(toks) && j <= i+14; j++ {
			if toks[j] == "but" {
				return true
			}
		}
	}
	return false
}

func closingMatchesFakeDepthWeak(lower string) bool {
	for _, re := range closingFakeDepthWeakPatterns {
		if re.MatchString(lower) {
			return true
		}
	}
	return false
}

func closingAlwaysBanned(lower string) bool {
	for _, p := range closingAlwaysBannedSubstrings {
		if strings.Contains(lower, p) {
			return true
		}
	}
	for _, re := range closingAlwaysBannedRegex {
		if re.MatchString(lower) {
			return true
		}
	}
	return false
}

func closingMatchesStructuralBan(lower string) bool {
	for _, re := range closingStructuralBannedRegex {
		if re.MatchString(lower) {
			return true
		}
	}
	return false
}

func closingGroundedInMaterial(raw string, thread domain.MaterialThread, frags []domain.MaterialFragment) bool {
	lower := strings.ToLower(raw)
	anchors := materialAnchors(thread, frags)
	if closingAnchoredInMaterial(lower, anchors) {
		return true
	}
	toks := titleMaterialContentTokens(thread, frags)
	return titleConcreteOverlapScore(raw, toks) >= closingMaterialOverlapMin
}

func closingMoreThanOneSentence(s string) bool {
	s = strings.TrimSpace(s)
	if s == "" {
		return false
	}
	loc := interiorSentenceBoundaryRE.FindStringIndex(s)
	return loc != nil
}

var genericClosingPhrases = []string{
	"paths, puzzles",
	"puzzles, and quiet",
	"quiet shaping",
	"laying groundwork",
	"laying the groundwork",
	"pieces of a larger story",
	"quiet refinement",
	"piece of a larger",
	"larger story",
}

func genericStockClosing(lower string, anchored bool) bool {
	if anchored {
		return false
	}
	for _, p := range genericClosingPhrases {
		if strings.Contains(lower, p) {
			return true
		}
	}
	return false
}

func validateClosingLine(
	ch domain.ChapterNarrative,
	thread domain.MaterialThread,
	frags []domain.MaterialFragment,
	recentDedup []domain.RecentChapterDedup,
	currentRange domain.TimeRange,
	writingMode string,
) []string {
	if ch.ClosingLine == nil {
		return nil
	}
	raw := strings.TrimSpace(*ch.ClosingLine)
	if raw == "" {
		return nil
	}
	var issues []string
	lower := strings.ToLower(raw)
	n := closingWordCount(raw)
	if n < closingLineMinWords {
		issues = append(issues, "closingLine: below min word count for this field")
	}
	if n > closingLineMaxWords {
		issues = append(issues, "closingLine: exceeds max word count for this field")
	}

	if closingMoreThanOneSentence(raw) {
		issues = append(issues, "closingLine: must be exactly one sentence")
	}

	if writingMode != "monthly_arc" && monthlyWordingRE.MatchString(raw) {
		issues = append(issues, "closingLine: monthly framing is only allowed in monthly_arc mode")
	}

	if closingMatchesStructuralBan(lower) {
		issues = append(issues, "closingLine: matches a banned repetitive sentence shape")
	}

	if closingAlwaysBanned(lower) {
		issues = append(issues, "closingLine: banned stock or fake-poetic phrasing")
	}

	if closingMatchesFakeDepthWeak(lower) && !closingHasConcreteHinge(lower) {
		issues = append(issues, "closingLine: fake-depth phrasing without a concrete hinge (because, when, once, after, by, instead of, or not … but)")
	}

	if closingVacuousImprovementRE.MatchString(lower) && !closingHasConcreteHinge(lower) {
		issues = append(issues, "closingLine: vague improvement without a concrete hinge")
	}

	if regexp.MustCompile(`(?i)\brefinement\b`).MatchString(lower) && !closingHasConcreteHinge(lower) {
		issues = append(issues, "closingLine: refinement wording without a concrete hinge")
	}

	anchors := materialAnchors(thread, frags)
	if genericStockClosing(lower, closingAnchoredInMaterial(lower, anchors)) {
		issues = append(issues, "closingLine: generic stock phrasing without concrete anchor from this chapter's material")
	}

	if !closingGroundedInMaterial(raw, thread, frags) {
		issues = append(issues, "closingLine: not grounded in concrete terms from this chapter's material")
	}

	title := strings.TrimSpace(ch.Title)
	if title != "" {
		if j := jaccardWordSets(wordTokens(raw), wordTokens(title)); j >= closingLineSimilarTitleJaccard {
			issues = append(issues, "closingLine: too similar to chapter title")
		}
	}

	opening := strings.TrimSpace(ch.OpeningLine)
	if opening != "" {
		if j := jaccardWordSets(wordTokens(raw), wordTokens(opening)); j >= closingLineSimilarTitleJaccard {
			issues = append(issues, "closingLine: too similar to chapter.openingLine")
		}
	}

	if cf := ch.CarryForward; cf != nil && cf.IsCarryForwardV2() {
		os := strings.TrimSpace(cf.OneSentence)
		if os != "" {
			if normalizeClosing(os) == normalizeClosing(raw) {
				issues = append(issues, "closingLine: must not repeat carryForward.oneSentence")
			} else if j := jaccardWordSets(wordTokens(raw), wordTokens(os)); j >= closingLineSimilarCarryJaccard {
				issues = append(issues, "closingLine: too similar to carryForward.oneSentence")
			}
		}
		if writingMode == "field_note" {
			ta := strings.TrimSpace(cf.Takeaway)
			if ta != "" {
				if normalizeClosing(ta) == normalizeClosing(raw) {
					issues = append(issues, "closingLine: must not repeat carryForward.takeaway")
				} else if j := jaccardWordSets(wordTokens(raw), wordTokens(ta)); j >= closingLineSimilarCarryJaccard {
					issues = append(issues, "closingLine: too similar to carryForward.takeaway")
				}
			}
		}
	}

	norm := normalizeClosing(raw)
	if norm == "" {
		return issues
	}

	for _, prev := range recentDedup {
		prevLine := strings.TrimSpace(prev.ClosingLine)
		if prevLine == "" {
			continue
		}
		if domain.SameChapterIdentity(currentRange, frags, prev) {
			continue
		}
		prevNorm := normalizeClosing(prevLine)
		if prevNorm == "" {
			continue
		}
		if norm == prevNorm {
			issues = append(issues, "closingLine: duplicates a recent chapter line for a different range or preset")
			break
		}
		if j := jaccardWordSets(wordTokens(raw), wordTokens(prevLine)); j >= closingLineNearDuplicateJaccard {
			issues = append(issues, "closingLine: too similar to a recent chapter line for a different range or preset")
			break
		}
	}

	return issues
}
