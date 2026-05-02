package pipeline

import (
	"regexp"
	"sort"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/acltabontabon/katha/internal/domain"
)

var bannedAnalystSubstrings = []string{
	"the repository focused",
	"the period saw",
	"the work centered",
	"the effort emphasized",
	"these changes suggest",
	"production impact",
	"stakeholders",
	"robust and scalable",
	"user experience improvements",
	"incremental progress",
	"across multiple repositories",
}

var bannedTitlePrefixes = []string{
	"a chapter of",
	"refactoring and",
	"improvements to",
	"updates and",
}

var bannedTitleWords = map[string]bool{
	"quiet": true, "refinement": true, "improvements": true, "construction": true,
	"alignment": true, "tooling": true,
}

var bannedTagWords = map[string]bool{
	"github": true, "gitlab": true, "test": true, "fix": true, "update": true,
	"commit": true, "refactor": true, "work": true, "repo": true,
}

var genericClosingPhrases = []string{
	"less friction earns more trust",
	"small steps add up",
	"steady progress forward",
}

var penaltyPhrases = []string{
	"quiet", "refinement", "groundwork", "less friction earns more trust",
}

// prepTitleTokens: if two titles each hit several of these, treat as same "prep" meaning family.
var prepTitleTokens = []string{
	"groundwork", "foundation", "foundations", "laying", "setting up", "edges", "edge work",
	"skeleton", "bones", "puzzle", "setup", "preparatory",
}

var heavyStockPhrases = []string{
	"no single headline", "not flashy but necessary", "quiet work", "laying the groundwork",
	"setting up for something else", "setting things up for later", "piece by piece", "future features", "solid base",
}

var falseCreationPhrases = []string{
	"i introduced the", "i started the project", "i created the tool", "i created the core",
	"we introduced the", "i invented the",
}

var inventedDoubtPhrases = []string{
	"not sure if i was building", "not sure if i was making", "not sure if this was the right",
}

var bannedThreadLabelSubstrings = []string{
	"threads across work", "work in motion", "foundations laid", "edges without walls",
	"threads across", "quiet stretch", "steady thread",
}

var bannedParagraphStarts = []string{
	"the repository", "the period", "the work", "the effort", "these changes",
}

// ChapterValidationIssues lists semantic problems after schema parse.
type ChapterValidationIssues struct {
	Title              []string
	OpeningLine        []string
	Body               []string
	ClosingLine        []string
	Tags               []string
	ThreadLabel        []string
	ThreadSummary      []string
	MaterialFragments  []string
	CarryForward       []string
	SimilarityWarnings []string // overlap-aware soft issues; ignored by any()
}

func (c *ChapterValidationIssues) any() bool {
	return len(c.Title) > 0 || len(c.OpeningLine) > 0 || len(c.Body) > 0 || len(c.ClosingLine) > 0 ||
		len(c.Tags) > 0 || len(c.ThreadLabel) > 0 || len(c.ThreadSummary) > 0 || len(c.MaterialFragments) > 0 ||
		len(c.CarryForward) > 0
}

// ChapterValidateOpts toggles strict checks for the YTD post-repair polish path only. A nil opts
// value means strict validation (default for all tests and the first validation pass).
type ChapterValidateOpts struct {
	AllowEmptyYTDWhatThisSays bool
	YTDIgnoreTitleSimilarity  bool
	AllowEmptyWhatToContinue  bool
}

// ValidateGeneratedChapter checks narrative + carryForward or legacy thread + tags; fragments are checked lightly (deterministic path).
func ValidateGeneratedChapter(
	ch domain.ChapterNarrative,
	thread domain.MaterialThread,
	frags []domain.MaterialFragment,
	recentTitles, recentClosing, recentHints []string,
	recentDedup []domain.RecentChapterDedup,
	writingMode string,
	relax SimilarityRelaxContext,
	opts *ChapterValidateOpts,
) ChapterValidationIssues {
	var iss ChapterValidationIssues
	ignoreTitleSim := opts != nil && opts.YTDIgnoreTitleSimilarity
	titleHard, titleWarn := validateTitleSplit(ch.Title, recentTitles, ignoreTitleSim, relax)
	iss.Title = titleHard
	iss.SimilarityWarnings = append(iss.SimilarityWarnings, titleWarn...)
	openingFC, bodyFC := validateFalseCreationDoubtSplit(ch.OpeningLine, ch.Body)
	iss.OpeningLine = dedupeIssues(append(validateOpeningLine(ch.OpeningLine), openingFC...))
	iss.Body = dedupeIssues(append(append(validateBody(ch.Body, frags, writingMode), bodyFC...), validateStockPhraseBudget(ch, thread)...))
	if ch.ClosingLine != nil {
		cur := strings.TrimSpace(*ch.ClosingLine)
		iss.ClosingLine = dedupeIssues(validateClosingLineCore(cur))
		if dup := validateClosingLineDuplicateRecent(cur, recentClosing); len(dup) > 0 {
			if relax.RelaxRecentSimilarity {
				iss.SimilarityWarnings = append(iss.SimilarityWarnings, "closingLine: "+dup[0])
			} else {
				iss.ClosingLine = dedupeIssues(append(iss.ClosingLine, dup...))
			}
		}
	}
	iss.Tags = validateTags(ch.Tags)
	chapterText := narrativeChapterText(ch)
	if ch.CarryForward != nil {
		if ch.CarryForward.IsCarryForwardV2() {
			iss.CarryForward = validateWorkMemoryCarryForward(ch.CarryForward, chapterText, frags, writingMode, opts)
		}
	} else {
		iss.ThreadLabel = validateThreadLabel(thread.Label)
		iss.ThreadSummary = validateThreadSummary(thread.Summary)
		iss.ThreadSummary = append(iss.ThreadSummary, validateThreadAgainstChapter(thread, chapterText, frags)...)
	}
	if sim := validateThreadSummaryVsRecent(thread.Summary, recentHints, recentDedup); len(sim) > 0 {
		if relax.RelaxRecentSimilarity {
			for _, s := range sim {
				iss.SimilarityWarnings = append(iss.SimilarityWarnings, "thread.summary: "+s)
			}
		} else {
			if ch.CarryForward != nil && ch.CarryForward.IsCarryForwardV2() {
				iss.CarryForward = append(iss.CarryForward, sim...)
			} else {
				iss.ThreadSummary = append(iss.ThreadSummary, sim...)
			}
		}
	}
	iss.MaterialFragments = validateFragments(frags, writingMode)
	iss.SimilarityWarnings = dedupeIssues(iss.SimilarityWarnings)
	return iss
}

func narrativeChapterText(ch domain.ChapterNarrative) string {
	var b strings.Builder
	b.WriteString(ch.Title)
	b.WriteByte(' ')
	b.WriteString(ch.OpeningLine)
	for _, p := range ch.Body {
		b.WriteByte(' ')
		b.WriteString(p)
	}
	return b.String()
}

func validateFalseCreationDoubtSplit(opening string, body []string) (openingIss, bodyIss []string) {
	lowOpen := strings.ToLower(opening)
	lowBody := strings.ToLower(strings.Join(body, " "))
	for _, p := range falseCreationPhrases {
		if strings.Contains(lowOpen, p) {
			openingIss = append(openingIss, "false creation claim phrasing")
			break
		}
		if strings.Contains(lowBody, p) {
			bodyIss = append(bodyIss, "false creation claim phrasing")
			break
		}
	}
	for _, p := range inventedDoubtPhrases {
		if strings.Contains(lowOpen, p) {
			openingIss = append(openingIss, "invented doubt phrasing")
			break
		}
		if strings.Contains(lowBody, p) {
			bodyIss = append(bodyIss, "invented doubt phrasing")
			break
		}
	}
	return dedupeIssues(openingIss), dedupeIssues(bodyIss)
}

func validateStockPhraseBudget(ch domain.ChapterNarrative, thread domain.MaterialThread) []string {
	var b strings.Builder
	b.WriteString(ch.Title)
	b.WriteByte(' ')
	b.WriteString(ch.OpeningLine)
	b.WriteByte(' ')
	b.WriteString(strings.Join(ch.Body, " "))
	if cf := ch.CarryForward; cf != nil {
		b.WriteByte(' ')
		b.WriteString(cf.WorkMemoryPlainText())
	} else {
		b.WriteByte(' ')
		b.WriteString(thread.Summary)
		b.WriteByte(' ')
		b.WriteString(thread.Label)
	}
	low := strings.ToLower(b.String())
	n := 0
	for _, ph := range heavyStockPhrases {
		if strings.Contains(low, strings.ToLower(ph)) {
			n++
		}
	}
	if n >= 2 {
		return []string{"too many stock phrases in chapter"}
	}
	return nil
}

func prepTokenHits(s string) map[string]struct{} {
	low := strings.ToLower(s)
	hit := map[string]struct{}{}
	for _, tok := range prepTitleTokens {
		if strings.Contains(low, strings.ToLower(tok)) {
			hit[tok] = struct{}{}
		}
	}
	return hit
}

func prepTokenIntersection(a, b string) int {
	ha := prepTokenHits(a)
	hb := prepTokenHits(b)
	n := 0
	for k := range ha {
		if _, ok := hb[k]; ok {
			n++
		}
	}
	return n
}

// validateTitleCore runs title checks excluding similarity-to-recent (used for deterministic titles
// and for deciding when similarity alone may be ignored after YTD polish).
func validateTitleCore(title string) []string {
	t := strings.TrimSpace(title)
	if t == "" {
		return []string{"empty title"}
	}
	var out []string
	words := strings.Fields(t)
	if len(words) < 3 || len(words) > 8 {
		out = append(out, "title word count not 3–8")
	}
	low := strings.ToLower(t)
	for _, p := range bannedTitlePrefixes {
		if strings.HasPrefix(low, p+" ") || low == p {
			out = append(out, "title uses banned prefix")
			break
		}
	}
	for _, w := range words {
		if bannedTitleWords[strings.ToLower(strings.Trim(w, ".,;:\"'"))] {
			out = append(out, "title uses overused word")
			break
		}
	}
	for _, pen := range penaltyPhrases {
		if strings.Contains(low, pen) {
			out = append(out, "title contains penalized phrase")
			break
		}
	}
	return out
}

func validateTitleRecentSimilarity(title string, recent []string) []string {
	t := strings.TrimSpace(title)
	if t == "" {
		return nil
	}
	var out []string
	for _, rt := range recent {
		if titleTokenOverlap(t, rt) > 0.7 {
			out = append(out, "title too similar to recent")
			break
		}
		if prepTokenIntersection(t, rt) >= 2 {
			out = append(out, "title too similar in meaning to recent")
			break
		}
	}
	return out
}

func validateTitleSplit(title string, recent []string, ignoreSimilarity bool, relax SimilarityRelaxContext) (hard []string, warn []string) {
	hard = validateTitleCore(title)
	if ignoreSimilarity {
		return dedupeIssues(hard), nil
	}
	t := strings.TrimSpace(title)
	if t == "" {
		return dedupeIssues(hard), nil
	}
	sim := validateTitleRecentSimilarity(t, recent)
	if relax.RelaxRecentSimilarity {
		for _, s := range sim {
			warn = append(warn, "title: "+s)
		}
		return dedupeIssues(hard), dedupeIssues(warn)
	}
	hard = append(hard, sim...)
	return dedupeIssues(hard), nil
}

func titleTokenOverlap(a, b string) float64 {
	ta := normalizeTitleTokens(a)
	tb := normalizeTitleTokens(b)
	if len(ta) == 0 || len(tb) == 0 {
		return 0
	}
	set := map[string]int{}
	for _, w := range ta {
		set[w]++
	}
	inter := 0
	for _, w := range tb {
		if set[w] > 0 {
			inter++
			set[w]--
		}
	}
	union := len(ta) + len(tb) - inter
	if union == 0 {
		return 0
	}
	return float64(inter) / float64(union)
}

func normalizeTitleTokens(s string) []string {
	var out []string
	for _, w := range strings.Fields(strings.ToLower(s)) {
		w = strings.Trim(w, ".,;:\"'")
		if w != "" {
			out = append(out, w)
		}
	}
	return out
}

func validateOpeningLine(s string) []string {
	var out []string
	t := strings.TrimSpace(s)
	if t == "" {
		return []string{"empty openingLine"}
	}
	if sentenceCount(t) != 1 {
		out = append(out, "openingLine must be one sentence")
	}
	if wordCount(t) > 30 {
		out = append(out, "openingLine over 30 words")
	}
	return out
}

func materialAnchors(frags []domain.MaterialFragment) []string {
	seen := map[string]struct{}{}
	add := func(s string) {
		s = strings.TrimSpace(strings.ToLower(s))
		if len(s) >= 3 {
			seen[s] = struct{}{}
		}
	}
	for _, f := range frags {
		parts := strings.Split(f.Source, "/")
		if len(parts) > 0 {
			add(parts[len(parts)-1])
		}
		add(f.Label)
		for _, d := range f.Details {
			add(d)
			for _, w := range strings.Fields(d) {
				w = strings.Trim(strings.ToLower(w), ".,;:\"'")
				if len(w) >= 3 {
					add(w)
				}
			}
		}
	}
	out := make([]string, 0, len(seen))
	for s := range seen {
		out = append(out, s)
	}
	sort.Slice(out, func(i, j int) bool { return len(out[i]) > len(out[j]) })
	return out
}

// PruneUngroundedYTDLinesIfMinKept drops carryForward.whatMovedForwardLines items that fail
// evidencePhraseGrounded against the supplied material fragments, but only while the resulting
// count stays >= ytdMinWhatMovedForwardLines(frags). Returns true if any line was dropped.
// This is deterministic post-repair pruning, not invention: weak evidence is removed rather
// than padded to satisfy a count.
func PruneUngroundedYTDLinesIfMinKept(cf *domain.ChapterCarryForward, frags []domain.MaterialFragment) bool {
	if cf == nil || len(cf.WhatMovedForwardLines) == 0 {
		return false
	}
	blob := materialEvidenceBlob(frags)
	vocab := materialEvidenceVocab(frags)
	min := ytdMinWhatMovedForwardLines(frags)
	grounded := make([]string, 0, len(cf.WhatMovedForwardLines))
	dropped := make([]string, 0)
	for _, ln := range cf.WhatMovedForwardLines {
		trim := strings.TrimSpace(ln)
		if trim == "" {
			continue
		}
		if len(frags) == 0 || evidencePhraseGrounded(trim, blob, vocab) {
			grounded = append(grounded, ln)
		} else {
			dropped = append(dropped, ln)
		}
	}
	if len(dropped) == 0 {
		return false
	}
	if len(grounded) < min {
		return false
	}
	cf.WhatMovedForwardLines = grounded
	return true
}

// MaterialAnchorListForPrompt returns up to maxItems compact anchor terms suitable for prompt grounding.
// It prefers multi-word labels and detail phrases (which are the strongest grounding evidence) and only
// falls back to single tokens when needed. Output is lower-cased, deduped, and stable-ordered.
func MaterialAnchorListForPrompt(frags []domain.MaterialFragment, maxItems int) []string {
	if maxItems <= 0 {
		return nil
	}
	seen := map[string]struct{}{}
	multiWord := make([]string, 0, len(frags))
	singleWord := make([]string, 0, len(frags))
	add := func(s string, multi bool) {
		s = strings.TrimSpace(strings.ToLower(s))
		if len(s) < 3 {
			return
		}
		if _, ok := seen[s]; ok {
			return
		}
		seen[s] = struct{}{}
		if multi {
			multiWord = append(multiWord, s)
		} else {
			singleWord = append(singleWord, s)
		}
	}
	for _, f := range frags {
		parts := strings.Split(f.Source, "/")
		if len(parts) > 0 {
			add(parts[len(parts)-1], strings.Contains(parts[len(parts)-1], " "))
		}
		add(f.Label, strings.Contains(strings.TrimSpace(f.Label), " "))
		for _, d := range f.Details {
			d = strings.TrimSpace(d)
			if d == "" {
				continue
			}
			add(d, strings.Contains(d, " "))
		}
	}
	// Stable: longer first within each bucket so the most-specific anchors land in the prompt first.
	sort.SliceStable(multiWord, func(i, j int) bool {
		if len(multiWord[i]) != len(multiWord[j]) {
			return len(multiWord[i]) > len(multiWord[j])
		}
		return multiWord[i] < multiWord[j]
	})
	sort.SliceStable(singleWord, func(i, j int) bool {
		if len(singleWord[i]) != len(singleWord[j]) {
			return len(singleWord[i]) > len(singleWord[j])
		}
		return singleWord[i] < singleWord[j]
	})
	out := make([]string, 0, maxItems)
	for _, s := range multiWord {
		if len(out) >= maxItems {
			return out
		}
		out = append(out, s)
	}
	for _, s := range singleWord {
		if len(out) >= maxItems {
			return out
		}
		out = append(out, s)
	}
	return out
}

func paragraphHasMaterialAnchor(p string, anchors []string) bool {
	low := strings.ToLower(p)
	for _, a := range anchors {
		if a != "" && strings.Contains(low, a) {
			return true
		}
	}
	return false
}

func validateBody(paras []string, frags []domain.MaterialFragment, writingMode string) []string {
	if writingMode == "year_to_date" {
		return validateBodyYTD(paras, frags)
	}
	return validateBodyDefault(paras, frags, writingMode)
}

// validateBodyDefault enforces the strict per-paragraph 2–4 sentence rule used by chapter,
// monthly_arc, and field_note. Behavior is byte-identical to the pre-rebalance rule.
func validateBodyDefault(paras []string, frags []domain.MaterialFragment, _ string) []string {
	var out []string
	if len(paras) < 2 || len(paras) > 4 {
		out = append(out, "body must have 2–4 paragraphs")
	}
	anchors := materialAnchors(frags)
	for _, p := range paras {
		out = append(out, validateParagraphContent(p, anchors)...)
		if strings.TrimSpace(p) == "" {
			continue
		}
		sc := sentenceCountInParagraph(p)
		if sc < 2 || sc > 4 {
			out = append(out, "paragraph sentence count not 2–4")
		}
	}
	return dedupeIssues(out)
}

// validateBodyYTD applies the year_to_date whole-body sentence rule: 2–3 paragraphs,
// total 4–9 sentences, no paragraph longer than 5 sentences. A 1-sentence opening or
// closing paragraph is allowed so YTD writing can shape an arc without padding.
// Per-paragraph anchor / banned-phrase / empty checks remain identical to default mode.
func validateBodyYTD(paras []string, frags []domain.MaterialFragment) []string {
	var out []string
	if len(paras) < 2 || len(paras) > 3 {
		out = append(out, "body must have 2–3 paragraphs")
	}
	anchors := materialAnchors(frags)
	total := 0
	hasNonEmpty := false
	for _, p := range paras {
		out = append(out, validateParagraphContent(p, anchors)...)
		trim := strings.TrimSpace(p)
		if trim == "" {
			continue
		}
		hasNonEmpty = true
		sc := sentenceCountInParagraph(p)
		total += sc
		if sc > 5 {
			out = append(out, "paragraph too long for year_to_date (max 5 sentences)")
		}
	}
	if hasNonEmpty {
		if total < 4 {
			out = append(out, "body too thin for year_to_date (need 4–9 total sentences)")
		} else if total > 9 {
			out = append(out, "body too long for year_to_date (need 4–9 total sentences)")
		}
	}
	return dedupeIssues(out)
}

// validateParagraphContent runs the shared per-paragraph checks (empty, banned analyst
// stems / phrases, missing material anchor) used by both YTD and default body rules.
func validateParagraphContent(p string, anchors []string) []string {
	var out []string
	trim := strings.TrimSpace(p)
	if trim == "" {
		out = append(out, "empty body paragraph")
		return out
	}
	low := strings.ToLower(trim)
	for _, pre := range bannedParagraphStarts {
		if strings.HasPrefix(low, pre) {
			out = append(out, "body paragraph starts with analyst stem")
			break
		}
	}
	for _, b := range bannedAnalystSubstrings {
		if strings.Contains(low, b) {
			out = append(out, "body contains analyst phrase")
			break
		}
	}
	if len(anchors) > 0 && !paragraphHasMaterialAnchor(trim, anchors) {
		out = append(out, "body paragraph missing concrete anchor from material")
	}
	return out
}

func validateThreadAgainstChapter(thread domain.MaterialThread, chapterText string, frags []domain.MaterialFragment) []string {
	var out []string
	if lineJaccard(thread.Summary, chapterText) > 0.52 {
		out = append(out, "thread summary overlaps main chapter")
	}
	lowSum := strings.ToLower(thread.Summary)
	anchors := materialAnchors(frags)
	hasAnchor := false
	for _, a := range anchors {
		if a != "" && strings.Contains(lowSum, a) {
			hasAnchor = true
			break
		}
	}
	patternOK, _ := regexp.MatchString(`(?i)\b(across|between|common thread|returning|stretch|fragments?)\b`, thread.Summary)
	if !hasAnchor && !patternOK && len(frags) > 0 {
		out = append(out, "thread summary lacks concrete anchor from material")
	}
	return dedupeIssues(out)
}

func validateClosingLineCore(s string) []string {
	var out []string
	t := strings.TrimSpace(s)
	if t == "" {
		return nil
	}
	if wordCount(t) > 8 {
		out = append(out, "closingLine over 8 words")
	}
	low := strings.ToLower(t)
	for _, g := range genericClosingPhrases {
		if strings.Contains(low, g) {
			out = append(out, "closingLine is generic")
			break
		}
	}
	for _, pen := range penaltyPhrases {
		if strings.Contains(low, pen) {
			out = append(out, "closingLine penalized phrase")
			break
		}
	}
	return out
}

func validateClosingLineDuplicateRecent(s string, recent []string) []string {
	t := strings.TrimSpace(s)
	if t == "" {
		return nil
	}
	for _, prev := range recent {
		if lineJaccard(t, prev) >= 0.6 {
			return []string{"closingLine duplicates recent"}
		}
	}
	return nil
}

func validateClosingLine(s string, recent []string) []string {
	out := validateClosingLineCore(s)
	out = append(out, validateClosingLineDuplicateRecent(s, recent)...)
	return dedupeIssues(out)
}

const threadSummarySimilarRecentJaccard = 0.6

// validateThreadSummaryVsRecent flags synthesized thread summaries that closely match a recent chapter line.
func validateThreadSummaryVsRecent(summary string, recentHints []string, recentDedup []domain.RecentChapterDedup) []string {
	s := strings.TrimSpace(summary)
	if s == "" {
		return nil
	}
	for _, h := range recentHints {
		h = strings.TrimSpace(h)
		if h != "" && lineJaccard(s, h) >= threadSummarySimilarRecentJaccard {
			return []string{"thread summary too similar to recent"}
		}
	}
	for _, ch := range recentDedup {
		if ch.ThreadSummary != "" && lineJaccard(s, ch.ThreadSummary) >= threadSummarySimilarRecentJaccard {
			return []string{"thread summary too similar to recent"}
		}
		h := domain.NarrativeExcerptHint(ch.Title, "", ch.OpeningLine, nil)
		if h != "" && lineJaccard(s, h) >= threadSummarySimilarRecentJaccard {
			return []string{"thread summary too similar to recent"}
		}
		if ch.Title != "" && lineJaccard(s, ch.Title) >= threadSummarySimilarRecentJaccard {
			return []string{"thread summary too similar to recent"}
		}
	}
	return nil
}

func validateTags(tags []string) []string {
	var out []string
	if len(tags) < 2 || len(tags) > 5 {
		out = append(out, "tags count not 2–5")
	}
	seen := map[string]struct{}{}
	for _, t := range tags {
		t = strings.TrimSpace(strings.ToLower(t))
		if t == "" {
			continue
		}
		if strings.Contains(t, "...") || strings.Contains(t, "…") {
			out = append(out, "tag has ellipsis")
		}
		if wordCount(t) > 3 {
			out = append(out, "tag over 3 words")
		}
		if bannedTagWords[t] {
			out = append(out, "generic tag")
		}
		if _, ok := seen[t]; ok {
			out = append(out, "duplicate tag")
		}
		seen[t] = struct{}{}
	}
	return dedupeIssues(out)
}

func validateThreadLabel(s string) []string {
	var out []string
	t := strings.TrimSpace(s)
	if t == "" {
		return []string{"empty thread label"}
	}
	n := wordCount(t)
	if n < 2 || n > 5 {
		out = append(out, "thread label not 2–5 words")
	}
	low := strings.ToLower(t)
	for _, ban := range bannedThreadLabelSubstrings {
		if strings.Contains(low, ban) {
			out = append(out, "thread label too generic")
			break
		}
	}
	return dedupeIssues(out)
}

func validateThreadSummary(s string) []string {
	var out []string
	t := strings.TrimSpace(s)
	if t == "" {
		return []string{"empty thread summary"}
	}
	r0, _ := utf8.DecodeRuneInString(t)
	if !unicode.IsUpper(r0) && r0 != '"' {
		out = append(out, "thread summary must start uppercase")
	}
	last := strings.TrimRight(t, " \t\n")
	if last == "" {
		return append(out, "thread summary empty")
	}
	c := last[len(last)-1]
	if c != '.' && c != '?' && c != '!' {
		out = append(out, "thread summary must end with . ? or !")
	}
	n := sentenceCount(t)
	if n < 1 || n > 2 {
		out = append(out, "thread summary not 1–2 sentences")
	}
	return dedupeIssues(out)
}

func validateFragments(frags []domain.MaterialFragment, writingMode string) []string {
	var out []string
	maxFrags := 5
	maxLabel := "1–5"
	if writingMode == "year_to_date" {
		maxFrags = 6
		maxLabel = "1–6"
	}
	if len(frags) < 1 || len(frags) > maxFrags {
		out = append(out, "fragment group count not "+maxLabel)
	}
	for _, f := range frags {
		for _, d := range f.Details {
			d = strings.TrimSpace(d)
			if strings.Contains(d, "...") || strings.Contains(d, "…") {
				out = append(out, "fragment detail has ellipsis")
			}
			wc := wordCount(d)
			if wc < 2 || wc > 4 {
				out = append(out, "fragment detail word count")
			}
			flds := strings.Fields(d)
			if len(flds) > 0 && weakDetailWord[strings.ToLower(flds[0])] && wc <= 2 {
				out = append(out, "fragment detail too generic")
			}
		}
	}
	return dedupeIssues(out)
}

func dedupeIssues(in []string) []string {
	seen := map[string]struct{}{}
	var out []string
	for _, s := range in {
		if s == "" {
			continue
		}
		if _, ok := seen[s]; ok {
			continue
		}
		seen[s] = struct{}{}
		out = append(out, s)
	}
	return out
}

func wordCount(s string) int {
	return len(strings.Fields(strings.TrimSpace(s)))
}

var sentenceEndRE = regexp.MustCompile(`[.!?]+`)

func sentenceCount(s string) int {
	s = strings.TrimSpace(s)
	if s == "" {
		return 0
	}
	parts := sentenceEndRE.Split(s, -1)
	n := 0
	for _, p := range parts {
		if strings.TrimSpace(p) != "" {
			n++
		}
	}
	return n
}

func sentenceCountInParagraph(p string) int {
	return sentenceCount(p)
}

func lineJaccard(a, b string) float64 {
	ta := strings.Fields(strings.ToLower(a))
	tb := strings.Fields(strings.ToLower(b))
	if len(ta) == 0 || len(tb) == 0 {
		return 0
	}
	set := map[string]struct{}{}
	for _, w := range ta {
		set[w] = struct{}{}
	}
	inter := 0
	for _, w := range tb {
		if _, ok := set[w]; ok {
			inter++
		}
	}
	union := len(ta) + len(tb) - inter
	if union == 0 {
		return 0
	}
	return float64(inter) / float64(union)
}

var carryForwardCorporateFillerRE = regexp.MustCompile(
	`(?i)\b(improved|enhanced|enabled|streamlined|robust|scalable|impact|stakeholders)\b|` +
		`\bbetter\s+user\s+experience\b|\buser\s+experience\s+improvements?\b|` +
		`\bstreamlined\s+workflows?\b|\brobust\s+and\s+scalable\b|\bstakeholder\s+impact\b|\bstakeholder\s+value\b|` +
		`\benhanced\s+productivity\b|\bsignificant\s+improvements?\b|\boverall\s+usability\b|` +
		`\breusable\s+summary\b|\bcontinuous\s+improvement\b|\bproductivity\s+improvements?\b`,
)

func carryForwardHasCorporateFiller(s string) bool {
	return carryForwardCorporateFillerRE.MatchString(s)
}

func carryForwardHasHRFiller(s string) bool {
	low := strings.ToLower(s)
	for _, sub := range []string{
		"manager summary", "performance review", "status-ready", "status ready",
		"achievement summary", "proof points", "proof point",
	} {
		if strings.Contains(low, sub) {
			return true
		}
	}
	return false
}

// summaryCaveatSubstrings: reflection/hedging that belongs in takeaway, not summary.
var summaryCaveatSubstrings = []string{
	"still felt preparatory",
	"kept moving forward",
	"solid enough",
	"no single clean headline",
	"but the structure",
	"but it was",
	"but it kept",
}

func summaryContainsCaveat(s string) bool {
	low := strings.ToLower(s)
	for _, sub := range summaryCaveatSubstrings {
		if strings.Contains(low, sub) {
			return true
		}
	}
	return false
}

var evidenceItemLeadingVerbRE = regexp.MustCompile(
	`(?i)^(added|ensured|checked|aligned|updated|made|implemented|refactored|introduced|created)\b`,
)

var vagueNextThreadSubstrings = []string{
	"local enhancements",
	"improve the system",
	"continue refinement",
	"continue to refine",
}

func nextThreadContainsVague(s string) bool {
	low := strings.ToLower(strings.TrimSpace(s))
	for _, sub := range vagueNextThreadSubstrings {
		if strings.Contains(low, sub) {
			return true
		}
	}
	return false
}

var bannedCarryForwardAbstractions = []string{
	"shared signal",
	"careful separation",
	"pattern of setup-heavy tasks",
}

var vagueTalkingPointSubstrings = []string{
	"improved user experience",
	"improve user experience",
	"worked on refactoring",
	"user experience",
	"robust and scalable",
	"robust, scalable",
	"made the system",
	"continue improving",
}

// ytdMovedForwardPaddedSubstrings catches thin list-padding bullets that pass word-count but add no real detail.
var ytdMovedForwardPaddedSubstrings = []string{
	"various improvements",
	"multiple areas",
	"several projects",
	"general improvements",
	"miscellaneous work",
	"ongoing work",
	"across the board",
	"here and there",
	"small fixes",
	"tidying up",
	"keeping things moving",
	"incremental progress",
	"steady progress",
}

const ytdMovedForwardLinesMax = 4

// ytdMovedForwardNearDuplicateJaccard: two YTD bullets often share repo/tool tokens; keep high so real pairs pass,
// while three thin padded lines still tend to cluster above this.
const ytdMovedForwardNearDuplicateJaccard = 0.82

func ytdMinWhatMovedForwardLines(frags []domain.MaterialFragment) int {
	if len(frags) >= 3 {
		return 3
	}
	return 2
}

func ytdMovedForwardLineLooksPaddedOrGeneric(ln string) bool {
	low := strings.ToLower(strings.TrimSpace(ln))
	for _, sub := range vagueTalkingPointSubstrings {
		if strings.Contains(low, strings.ToLower(sub)) {
			return true
		}
	}
	for _, sub := range ytdMovedForwardPaddedSubstrings {
		if strings.Contains(low, sub) {
			return true
		}
	}
	return false
}

var impactClaimSubstrings = []string{
	"production impact",
	"millions of users",
	"user growth",
	"revenue",
	"drove conversion",
	"increased revenue",
}

func validateArcWhatMovedForwardLine(ln string, lowChapter string, frags []domain.MaterialFragment, blob string, vocab map[string]struct{}) []string {
	var out []string
	ln = strings.TrimSpace(ln)
	if ln == "" {
		return []string{"carryForward.whatMovedForwardLines empty item"}
	}
	if wordCount(ln) < 3 || wordCount(ln) > 28 {
		out = append(out, "carryForward.whatMovedForwardLines item length out of range")
	}
	if commitTypePrefixRE.MatchString(ln) {
		out = append(out, "carryForward.whatMovedForwardLines item looks like raw commit")
	}
	if carryForwardHasCorporateFiller(ln) || carryForwardHasHRFiller(ln) {
		out = append(out, "carryForward.whatMovedForwardLines item uses disallowed phrasing")
	}
	if len(frags) > 0 && !evidencePhraseGrounded(ln, blob, vocab) {
		out = append(out, "carryForward.whatMovedForwardLines item not grounded in material")
	}
	low := strings.ToLower(ln)
	for _, sub := range impactClaimSubstrings {
		if strings.Contains(low, sub) && !strings.Contains(lowChapter, sub) {
			out = append(out, "carryForward.whatMovedForwardLines claims impact not in chapter")
			break
		}
	}
	return out
}

func materialEvidenceBlob(frags []domain.MaterialFragment) string {
	var b strings.Builder
	for _, f := range frags {
		b.WriteString(strings.ToLower(f.Source))
		b.WriteByte(' ')
		b.WriteString(strings.ToLower(f.Label))
		b.WriteByte(' ')
		for _, d := range f.Details {
			b.WriteString(strings.ToLower(strings.TrimSpace(d)))
			b.WriteByte(' ')
		}
	}
	return b.String()
}

func materialEvidenceVocab(frags []domain.MaterialFragment) map[string]struct{} {
	v := map[string]struct{}{}
	for _, f := range frags {
		for _, s := range []string{f.Source, f.Label} {
			for _, w := range evidenceWordTokens(s) {
				if len(w) >= 3 {
					v[w] = struct{}{}
				}
			}
		}
		for _, d := range f.Details {
			for _, w := range evidenceWordTokens(d) {
				if len(w) >= 3 {
					v[w] = struct{}{}
				}
			}
		}
	}
	return v
}

func evidenceWordTokens(s string) []string {
	var b strings.Builder
	for _, r := range strings.ToLower(s) {
		if unicode.IsLetter(r) || unicode.IsNumber(r) || r == '-' || r == '_' {
			b.WriteRune(r)
		} else {
			b.WriteByte(' ')
		}
	}
	return strings.Fields(b.String())
}

func evidencePhraseGrounded(phrase string, blob string, vocab map[string]struct{}) bool {
	phrase = strings.TrimSpace(strings.ToLower(phrase))
	if phrase == "" {
		return true
	}
	if strings.Contains(blob, phrase) {
		return true
	}
	toks := evidenceWordTokens(phrase)
	if len(toks) == 0 {
		return false
	}
	hit := 0
	longish := 0
	for _, w := range toks {
		if len(w) < 3 {
			continue
		}
		longish++
		if _, ok := vocab[w]; ok {
			hit++
			continue
		}
		if strings.Contains(blob, w) {
			hit++
		}
	}
	if longish == 0 {
		return strings.Contains(blob, strings.Join(toks, ""))
	}
	return float64(hit)/float64(longish) >= 0.55
}

func validateWorkMemoryCarryForward(cf *domain.ChapterCarryForward, chapterText string, frags []domain.MaterialFragment, writingMode string, opts *ChapterValidateOpts) []string {
	if cf == nil || !cf.IsCarryForwardV2() {
		return nil
	}
	var out []string
	wtcEmpty := strings.TrimSpace(cf.WhatToContinue) == ""
	allowEmptyWTC := opts != nil && opts.AllowEmptyWhatToContinue && wtcEmpty
	lowChapter := strings.ToLower(chapterText)
	switch writingMode {
	case "field_note":
		out = append(out, validateWMProse("carryForward.takeaway", cf.Takeaway, chapterText, frags, 1, 2)...)
		if summaryContainsCaveat(cf.Takeaway) {
			out = append(out, "carryForward.takeaway contains caveat phrasing")
		}
		if len(cf.KeepGoingWith) < 2 || len(cf.KeepGoingWith) > 4 {
			out = append(out, "carryForward.keepGoingWith must have 2–4 items")
		}
		for _, it := range cf.KeepGoingWith {
			it = strings.TrimSpace(it)
			if it == "" {
				out = append(out, "carryForward.keepGoingWith empty item")
				continue
			}
			wc := wordCount(it)
			if wc < 2 || wc > 14 {
				out = append(out, "carryForward.keepGoingWith item length out of range")
			}
			if commitTypePrefixRE.MatchString(it) {
				out = append(out, "carryForward.keepGoingWith item looks like raw commit")
			}
			if carryForwardHasCorporateFiller(it) || carryForwardHasHRFiller(it) {
				out = append(out, "carryForward.keepGoingWith item uses disallowed phrasing")
			}
			low := strings.ToLower(it)
			for _, sub := range vagueTalkingPointSubstrings {
				if strings.Contains(low, sub) {
					out = append(out, "carryForward.keepGoingWith item too vague")
					break
				}
			}
		}
	case "monthly_arc":
		out = append(out, validateWMProse("carryForward.oneSentence", cf.OneSentence, chapterText, frags, 1, 1)...)
		if len(cf.WhatMovedForwardLines) < 3 || len(cf.WhatMovedForwardLines) > 5 {
			out = append(out, "carryForward.whatMovedForwardLines must have 3–5 items")
		}
		blob := materialEvidenceBlob(frags)
		vocab := materialEvidenceVocab(frags)
		for _, ln := range cf.WhatMovedForwardLines {
			out = append(out, validateArcWhatMovedForwardLine(ln, lowChapter, frags, blob, vocab)...)
		}
		out = append(out, validateWMProse("carryForward.whatThisSays", cf.WhatThisSays, chapterText, frags, 1, 3)...)
		if !allowEmptyWTC {
			out = append(out, validateWMProse("carryForward.whatToContinue", cf.WhatToContinue, chapterText, frags, 1, 2)...)
		}
	case "year_to_date":
		out = append(out, validateWMProse("carryForward.oneSentence", cf.OneSentence, chapterText, frags, 1, 1)...)
		minL := ytdMinWhatMovedForwardLines(frags)
		n := len(cf.WhatMovedForwardLines)
		if n > ytdMovedForwardLinesMax {
			out = append(out, "carryForward.whatMovedForwardLines must have at most 4 items for year_to_date")
		} else if n < minL {
			if minL == 3 {
				out = append(out, "carryForward.whatMovedForwardLines must have at least 3 items when the compressed brief has 3+ themes")
			} else {
				out = append(out, "carryForward.whatMovedForwardLines must have at least 2 items for year_to_date")
			}
		}
		blob := materialEvidenceBlob(frags)
		vocab := materialEvidenceVocab(frags)
		nonEmptyLines := make([]string, 0, len(cf.WhatMovedForwardLines))
		for _, ln := range cf.WhatMovedForwardLines {
			trim := strings.TrimSpace(ln)
			out = append(out, validateArcWhatMovedForwardLine(ln, lowChapter, frags, blob, vocab)...)
			if trim != "" && ytdMovedForwardLineLooksPaddedOrGeneric(trim) {
				out = append(out, "carryForward.whatMovedForwardLines item too vague or padded for year_to_date")
			}
			if trim != "" {
				nonEmptyLines = append(nonEmptyLines, trim)
			}
		}
		// Only three+ bullets tend to be padded near-copies; two lines about one dominant theme legitimately share tokens.
		if len(nonEmptyLines) >= 3 {
			dup := false
			for i := 0; i < len(nonEmptyLines) && !dup; i++ {
				for j := i + 1; j < len(nonEmptyLines); j++ {
					if lineJaccard(nonEmptyLines[i], nonEmptyLines[j]) >= ytdMovedForwardNearDuplicateJaccard {
						out = append(out, "carryForward.whatMovedForwardLines items are near-duplicates")
						dup = true
						break
					}
				}
			}
		}
		allowEmptyWTS := opts != nil && opts.AllowEmptyYTDWhatThisSays && strings.TrimSpace(cf.WhatThisSays) == ""
		if !allowEmptyWTS {
			out = append(out, validateWMProse("carryForward.whatThisSays", cf.WhatThisSays, chapterText, frags, 1, 3)...)
		}
		if !allowEmptyWTC {
			out = append(out, validateWMProse("carryForward.whatToContinue", cf.WhatToContinue, chapterText, frags, 1, 2)...)
		}
	default:
		out = append(out, validateWMProse("carryForward.whatMovedForward", cf.WhatMovedForward, chapterText, frags, 1, 3)...)
		out = append(out, validateWMProse("carryForward.whyItMattered", cf.WhyItMattered, chapterText, frags, 1, 2)...)
		if !allowEmptyWTC {
			out = append(out, validateWMProse("carryForward.whatToContinue", cf.WhatToContinue, chapterText, frags, 1, 2)...)
		}
	}
	if !wtcEmpty && nextThreadContainsVague(cf.WhatToContinue) {
		out = append(out, "carryForward.whatToContinue too vague")
	}
	return dedupeIssues(out)
}

func validateWMProse(fieldKey, t, chapterText string, frags []domain.MaterialFragment, minSent, maxSent int) []string {
	t = strings.TrimSpace(t)
	var out []string
	if t == "" {
		out = append(out, fieldKey+" empty")
		return out
	}
	r0, _ := utf8.DecodeRuneInString(t)
	if !unicode.IsUpper(r0) && r0 != '"' {
		out = append(out, fieldKey+" must start uppercase")
	}
	last := strings.TrimRight(t, " \t\n")
	if last != "" {
		c := last[len(last)-1]
		if c != '.' && c != '?' && c != '!' {
			out = append(out, fieldKey+" must end with . ? or !")
		}
	}
	n := sentenceCount(t)
	if n < minSent || n > maxSent {
		out = append(out, fieldKey+" sentence count out of range")
	}
	if lineJaccard(t, chapterText) > 0.52 {
		out = append(out, fieldKey+" overlaps main chapter")
	}
	low := strings.ToLower(t)
	for _, ph := range []string{"i worked on improvements", "worked on improvements", "incremental progress", "steady progress"} {
		if strings.Contains(low, ph) {
			out = append(out, fieldKey+" too generic")
			break
		}
	}
	anchors := materialAnchors(frags)
	if len(anchors) > 0 && anchorHitsInString(low, anchors) < 1 {
		out = append(out, fieldKey+" lacks material anchor")
	}
	if carryForwardHasCorporateFiller(t) {
		out = append(out, fieldKey+" uses corporate filler phrasing")
	}
	if carryForwardHasHRFiller(t) {
		out = append(out, fieldKey+" uses HR-style phrasing")
	}
	lowChapter := strings.ToLower(chapterText)
	for _, sub := range impactClaimSubstrings {
		if strings.Contains(low, sub) && !strings.Contains(lowChapter, sub) {
			out = append(out, fieldKey+" claims impact not in chapter")
			break
		}
	}
	anchorsHits := anchorHitsInString(low, anchors)
	for _, ban := range bannedCarryForwardAbstractions {
		if strings.Contains(low, ban) && anchorsHits < 2 {
			out = append(out, fieldKey+" too abstract")
		}
	}
	return dedupeIssues(out)
}

func anchorHitsInString(low string, anchors []string) int {
	n := 0
	for _, a := range anchors {
		if a != "" && strings.Contains(low, strings.ToLower(a)) {
			n++
		}
	}
	return n
}

// splitCarryForwardSummaryParts splits on sentence-ending punctuation (same basis as sentenceCount).
func splitCarryForwardSummaryParts(s string) []string {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil
	}
	parts := sentenceEndRE.Split(s, -1)
	var out []string
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}

// scrubCarryForwardSummaryInPlace drops caveat-laden sentences and caps at two sentences when needed.
func scrubCarryForwardSummaryInPlace(summary *string) {
	s := strings.TrimSpace(*summary)
	if s == "" {
		return
	}
	needs := sentenceCount(s) > 2 || summaryContainsCaveat(s)
	if !needs {
		return
	}
	parts := splitCarryForwardSummaryParts(s)
	if len(parts) == 0 {
		return
	}
	var kept []string
	for _, p := range parts {
		if !summaryContainsCaveat(p) {
			kept = append(kept, p)
		}
	}
	var chosen []string
	if len(kept) > 0 {
		n := len(kept)
		if n > 2 {
			n = 2
		}
		chosen = kept[:n]
	} else {
		chosen = []string{parts[0]}
	}
	out := strings.Join(chosen, ". ")
	out = strings.TrimSpace(out)
	if out == "" {
		return
	}
	last := out[len(out)-1]
	if last != '.' && last != '?' && last != '!' {
		out += "."
	}
	*summary = out
}

// ScrubCarryForwardInPlace trims v2 work-memory strings; legacy v1 fields are left as-is when version != 2.
func ScrubCarryForwardInPlace(ch *domain.ChapterNarrative) {
	if ch == nil || ch.CarryForward == nil {
		return
	}
	cf := ch.CarryForward
	if !cf.IsCarryForwardV2() {
		scrubCarryForwardSummaryInPlace(&cf.Summary)
		if nextThreadContainsVague(cf.NextThread) {
			cf.NextThread = ""
		}
		return
	}
	scrubCarryForwardSummaryInPlace(&cf.Takeaway)
	scrubCarryForwardSummaryInPlace(&cf.WhatMovedForward)
	scrubCarryForwardSummaryInPlace(&cf.WhyItMattered)
	scrubCarryForwardSummaryInPlace(&cf.WhatToContinue)
	scrubCarryForwardSummaryInPlace(&cf.OneSentence)
	scrubCarryForwardSummaryInPlace(&cf.WhatThisSays)

	var kg []string
	for _, s := range cf.KeepGoingWith {
		s = strings.TrimSpace(s)
		if s == "" || commitTypePrefixRE.MatchString(s) {
			continue
		}
		if evidenceItemLeadingVerbRE.MatchString(s) {
			continue
		}
		if wordCount(s) >= 2 && wordCount(s) <= 14 {
			kg = append(kg, s)
		}
	}
	cf.KeepGoingWith = kg

	var lines []string
	for _, s := range cf.WhatMovedForwardLines {
		s = strings.TrimSpace(s)
		if s == "" || commitTypePrefixRE.MatchString(s) {
			continue
		}
		if wordCount(s) >= 3 {
			lines = append(lines, s)
		}
	}
	cf.WhatMovedForwardLines = lines

	if nextThreadContainsVague(cf.WhatToContinue) {
		cf.WhatToContinue = ""
	}
}

// FlattenChapterValidationIssues turns the structured issues into a flat slice for diagnostics surfacing.
// Honest-failure flow: when issues remain after one LLM repair pass, callers surface these reasons so
// the failure card explains exactly what was rejected (no synthetic chapter is produced).
func FlattenChapterValidationIssues(iss ChapterValidationIssues) []string {
	out := make([]string, 0)
	add := func(prefix string, items []string) {
		for _, it := range items {
			out = append(out, prefix+": "+it)
		}
	}
	add("title", iss.Title)
	add("openingLine", iss.OpeningLine)
	add("body", iss.Body)
	add("closingLine", iss.ClosingLine)
	add("tags", iss.Tags)
	add("thread.label", iss.ThreadLabel)
	add("thread.summary", iss.ThreadSummary)
	add("material.fragments", iss.MaterialFragments)
	add("carryForward", iss.CarryForward)
	return out
}

// FlattenChapterValidationWarnings returns overlap-aware similarity warnings (not hard failures).
func FlattenChapterValidationWarnings(iss ChapterValidationIssues) []string {
	if len(iss.SimilarityWarnings) == 0 {
		return nil
	}
	return append([]string(nil), iss.SimilarityWarnings...)
}
