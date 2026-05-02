package pipeline

import (
	"regexp"
	"sort"
	"strings"
	"unicode"
	"unicode/utf8"

	"Katha/internal/domain"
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

func (c *ChapterValidationIssues) any() bool {
	return len(c.Title) > 0 || len(c.OpeningLine) > 0 || len(c.Body) > 0 || len(c.ClosingLine) > 0 ||
		len(c.Tags) > 0 || len(c.ThreadLabel) > 0 || len(c.ThreadSummary) > 0 || len(c.MaterialFragments) > 0 ||
		len(c.CarryForward) > 0
}

// ValidateGeneratedChapter checks narrative + carryForward or legacy thread + tags; fragments are checked lightly (deterministic path).
func ValidateGeneratedChapter(
	ch domain.ChapterNarrative,
	thread domain.MaterialThread,
	frags []domain.MaterialFragment,
	recentTitles, recentClosing, recentHints []string,
	writingMode string,
) ChapterValidationIssues {
	var iss ChapterValidationIssues
	_ = recentHints // wired for future cross-chapter validation; hints already inform the writer prompt.
	iss.Title = validateTitle(ch.Title, recentTitles)
	openingFC, bodyFC := validateFalseCreationDoubtSplit(ch.OpeningLine, ch.Body)
	iss.OpeningLine = dedupeIssues(append(validateOpeningLine(ch.OpeningLine), openingFC...))
	iss.Body = dedupeIssues(append(append(validateBody(ch.Body, frags), bodyFC...), validateStockPhraseBudget(ch, thread)...))
	if ch.ClosingLine != nil {
		iss.ClosingLine = validateClosingLine(*ch.ClosingLine, recentClosing)
	}
	iss.Tags = validateTags(ch.Tags)
	chapterText := narrativeChapterText(ch)
	if ch.CarryForward != nil {
		iss.CarryForward = validateCarryForward(ch.CarryForward, chapterText, frags, writingMode)
	} else {
		iss.ThreadLabel = validateThreadLabel(thread.Label)
		iss.ThreadSummary = validateThreadSummary(thread.Summary)
		iss.ThreadSummary = append(iss.ThreadSummary, validateThreadAgainstChapter(thread, chapterText, frags)...)
	}
	iss.MaterialFragments = validateFragments(frags)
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

func validateTitle(title string, recent []string) []string {
	var out []string
	t := strings.TrimSpace(title)
	if t == "" {
		return []string{"empty title"}
	}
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

func paragraphHasMaterialAnchor(p string, anchors []string) bool {
	low := strings.ToLower(p)
	for _, a := range anchors {
		if a != "" && strings.Contains(low, a) {
			return true
		}
	}
	return false
}

func validateBody(paras []string, frags []domain.MaterialFragment) []string {
	var out []string
	if len(paras) < 2 || len(paras) > 4 {
		out = append(out, "body must have 2–4 paragraphs")
	}
	anchors := materialAnchors(frags)
	for _, p := range paras {
		p = strings.TrimSpace(p)
		if p == "" {
			out = append(out, "empty body paragraph")
			continue
		}
		low := strings.ToLower(p)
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
		sc := sentenceCountInParagraph(p)
		if sc < 2 || sc > 4 {
			out = append(out, "paragraph sentence count not 2–4")
		}
		if len(anchors) > 0 && !paragraphHasMaterialAnchor(p, anchors) {
			out = append(out, "body paragraph missing concrete anchor from material")
		}
	}
	return dedupeIssues(out)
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

func validateClosingLine(s string, recent []string) []string {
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
	for _, prev := range recent {
		if lineJaccard(t, prev) >= 0.6 {
			out = append(out, "closingLine duplicates recent")
			break
		}
	}
	return out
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

func validateFragments(frags []domain.MaterialFragment) []string {
	var out []string
	if len(frags) < 1 || len(frags) > 5 {
		out = append(out, "fragment group count not 1–5")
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
		`\bstreamlined\s+workflows?\b|\brobust\s+and\s+scalable\b|\bstakeholder\s+impact\b|` +
		`\benhanced\s+productivity\b|\bsignificant\s+improvements?\b|\boverall\s+usability\b|` +
		`\breusable\s+summary\b|\bcontinuous\s+improvement\b`,
)

func carryForwardHasCorporateFiller(s string) bool {
	return carryForwardCorporateFillerRE.MatchString(s)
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

// evidenceLabelMalformedRE catches broken noun-phrase labels (not exhaustive; extend as needed).
var evidenceLabelMalformedRE = []*regexp.Regexp{
	regexp.MustCompile(`(?i)^team\b.*-based\b`),
	regexp.MustCompile(`(?i)\bfunctionality\s+implementation\b`),
	regexp.MustCompile(`(?i)\bcomponents?\s+update\b`),
	regexp.MustCompile(`(?i)\bwork\s+changes\b`),
	regexp.MustCompile(`(?i)^\w+\s+functionality$`),
	regexp.MustCompile(`(?i)^\w+\s+implementation$`),
}

func carryForwardEvidenceLabelMalformed(label string) bool {
	t := strings.TrimSpace(label)
	if t == "" {
		return true
	}
	wc := wordCount(t)
	if wc < 2 || wc > 4 {
		return true
	}
	for _, re := range evidenceLabelMalformedRE {
		if re.MatchString(t) {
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

var impactClaimSubstrings = []string{
	"production impact",
	"millions of users",
	"user growth",
	"revenue",
	"drove conversion",
	"increased revenue",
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

func validateCarryForward(cf *domain.ChapterCarryForward, chapterText string, frags []domain.MaterialFragment, writingMode string) []string {
	if cf == nil {
		return []string{"missing carryForward"}
	}
	var out []string
	out = append(out, validateCarryForwardSummary(cf.Summary, chapterText, frags)...)
	out = append(out, validateCarryForwardTalkingPoints(cf.TalkingPoints, writingMode, chapterText)...)
	out = append(out, validateCarryForwardEvidence(cf.Evidence, frags)...)
	out = append(out, validateCarryForwardTakeaway(cf.Takeaway, frags)...)
	out = append(out, validateCarryForwardNextThread(cf.NextThread)...)
	return dedupeIssues(out)
}

func validateCarryForwardSummary(summary, chapterText string, frags []domain.MaterialFragment) []string {
	var out []string
	t := strings.TrimSpace(summary)
	if t == "" {
		return []string{"carryForward.summary empty"}
	}
	r0, _ := utf8.DecodeRuneInString(t)
	if !unicode.IsUpper(r0) && r0 != '"' {
		out = append(out, "carryForward.summary must start uppercase")
	}
	last := strings.TrimRight(t, " \t\n")
	if last != "" {
		c := last[len(last)-1]
		if c != '.' && c != '?' && c != '!' {
			out = append(out, "carryForward.summary must end with . ? or !")
		}
	}
	n := sentenceCount(t)
	if n < 1 || n > 2 {
		out = append(out, "carryForward.summary not 1–2 sentences")
	}
	if lineJaccard(t, chapterText) > 0.52 {
		out = append(out, "carryForward.summary overlaps main chapter")
	}
	low := strings.ToLower(t)
	for _, ph := range []string{"i worked on improvements", "worked on improvements", "incremental progress", "steady progress"} {
		if strings.Contains(low, ph) {
			out = append(out, "carryForward.summary too generic")
			break
		}
	}
	anchors := materialAnchors(frags)
	if len(anchors) > 0 && anchorHitsInString(low, anchors) < 1 {
		out = append(out, "carryForward.summary lacks material anchor")
	}
	if carryForwardHasCorporateFiller(t) {
		out = append(out, "carryForward.summary uses corporate filler phrasing")
	}
	if summaryContainsCaveat(t) {
		out = append(out, "carryForward.summary contains caveat phrasing")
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

func validateCarryForwardTalkingPoints(points []string, writingMode, chapterText string) []string {
	if len(points) == 0 {
		return nil
	}
	var out []string
	lowChapter := strings.ToLower(chapterText)
	maxN := 4
	switch writingMode {
	case "field_note":
		maxN = 2
	case "chapter", "":
		maxN = 3
	case "monthly_arc", "year_to_date":
		maxN = 4
	}
	if len(points) > maxN {
		out = append(out, "carryForward.talkingPoints count too high for mode")
	}
	for _, p := range points {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		if wordCount(p) < 5 {
			out = append(out, "carryForward.talkingPoint too short")
			continue
		}
		if carryForwardHasCorporateFiller(p) {
			out = append(out, "carryForward.talkingPoint uses corporate filler phrasing")
			continue
		}
		low := strings.ToLower(p)
		for _, sub := range vagueTalkingPointSubstrings {
			if strings.Contains(low, sub) {
				out = append(out, "carryForward.talkingPoint too vague")
				break
			}
		}
		for _, sub := range impactClaimSubstrings {
			if strings.Contains(low, sub) && !strings.Contains(lowChapter, sub) {
				out = append(out, "carryForward.talkingPoint claims impact not in chapter")
				break
			}
		}
	}
	return dedupeIssues(out)
}

func validateCarryForwardEvidence(groups []domain.ChapterEvidenceGroup, frags []domain.MaterialFragment) []string {
	if len(groups) == 0 {
		return nil
	}
	blob := materialEvidenceBlob(frags)
	vocab := materialEvidenceVocab(frags)
	var out []string
	for _, g := range groups {
		label := strings.TrimSpace(g.Label)
		if label == "" {
			out = append(out, "carryForward.evidence label empty")
			continue
		}
		if carryForwardEvidenceLabelMalformed(label) {
			out = append(out, "carryForward.evidence label malformed")
			continue
		}
		if len(frags) > 0 && !evidencePhraseGrounded(label, blob, vocab) {
			out = append(out, "carryForward.evidence label not grounded in material")
		}
		for _, it := range g.Items {
			it = strings.TrimSpace(it)
			if it == "" {
				continue
			}
			iwc := wordCount(it)
			if iwc < 2 || iwc > 5 {
				out = append(out, "carryForward.evidence item not 2–5 words")
				break
			}
			if evidenceItemLeadingVerbRE.MatchString(it) {
				out = append(out, "carryForward.evidence item starts with verb")
				break
			}
			if commitTypePrefixRE.MatchString(it) {
				out = append(out, "carryForward.evidence item looks like raw commit")
				break
			}
			if len(strings.Fields(it)) >= 2 && isWeakPhrase(it) {
				out = append(out, "carryForward.evidence item too weak")
				break
			}
			if len(frags) > 0 && !evidencePhraseGrounded(it, blob, vocab) {
				out = append(out, "carryForward.evidence item not grounded in material")
				break
			}
			if carryForwardHasCorporateFiller(it) {
				out = append(out, "carryForward.evidence item uses corporate filler phrasing")
				break
			}
		}
	}
	return dedupeIssues(out)
}

func validateCarryForwardTakeaway(takeaway string, frags []domain.MaterialFragment) []string {
	t := strings.TrimSpace(takeaway)
	if t == "" {
		return nil
	}
	var out []string
	if carryForwardHasCorporateFiller(t) {
		out = append(out, "carryForward.takeaway uses corporate filler phrasing")
	}
	last := t[len(t)-1]
	if last != '.' && last != '?' && last != '!' {
		out = append(out, "carryForward.takeaway must end with punctuation")
	}
	if sentenceCount(t) != 1 {
		out = append(out, "carryForward.takeaway must be one sentence")
	}
	low := strings.ToLower(t)
	anchors := materialAnchors(frags)
	hits := anchorHitsInString(low, anchors)
	for _, ban := range bannedCarryForwardAbstractions {
		if strings.Contains(low, ban) && hits < 2 {
			out = append(out, "carryForward.takeaway too abstract")
		}
	}
	return dedupeIssues(out)
}

func validateCarryForwardNextThread(s string) []string {
	t := strings.TrimSpace(s)
	if t == "" {
		return nil
	}
	var out []string
	if carryForwardHasCorporateFiller(t) {
		out = append(out, "carryForward.nextThread uses corporate filler phrasing")
	}
	last := t[len(t)-1]
	if last != '.' && last != '?' && last != '!' {
		out = append(out, "carryForward.nextThread must end with punctuation")
	}
	low := strings.ToLower(t)
	if strings.Contains(low, "continue improving") || strings.Contains(low, "keep improving") {
		out = append(out, "carryForward.nextThread too generic")
	}
	if nextThreadContainsVague(t) {
		out = append(out, "carryForward.nextThread too vague")
	}
	if wordCount(t) < 6 {
		out = append(out, "carryForward.nextThread too short")
	}
	return dedupeIssues(out)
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

// ScrubCarryForwardInPlace removes commit-shaped evidence lines, malformed labels/items, caveat-heavy summaries, and vague nextThread.
func ScrubCarryForwardInPlace(ch *domain.ChapterNarrative) {
	if ch == nil || ch.CarryForward == nil {
		return
	}
	cf := ch.CarryForward
	var groups []domain.ChapterEvidenceGroup
	for _, g := range cf.Evidence {
		label := strings.TrimSpace(g.Label)
		if carryForwardEvidenceLabelMalformed(label) {
			continue
		}
		var items []string
		for _, it := range g.Items {
			it = strings.TrimSpace(it)
			if it == "" || commitTypePrefixRE.MatchString(it) {
				continue
			}
			iwc := wordCount(it)
			if iwc < 2 || iwc > 5 {
				continue
			}
			if evidenceItemLeadingVerbRE.MatchString(it) {
				continue
			}
			items = append(items, it)
		}
		if label != "" && len(items) > 0 {
			groups = append(groups, domain.ChapterEvidenceGroup{Label: label, Items: items})
		}
	}
	cf.Evidence = groups

	scrubCarryForwardSummaryInPlace(&cf.Summary)

	if nextThreadContainsVague(cf.NextThread) {
		cf.NextThread = ""
	}
}

// ApplyDeterministicChapterFallbacks trims obvious bad fields when LLM repair is unavailable.
func ApplyDeterministicChapterFallbacks(ch *domain.ChapterNarrative, thread *domain.MaterialThread, issues ChapterValidationIssues) {
	if len(issues.Title) > 0 && ch != nil {
		t := strings.TrimSpace(ch.Title)
		words := strings.Fields(t)
		if len(words) > 8 {
			ch.Title = strings.Join(words[:8], " ")
		}
	}
	if len(issues.ClosingLine) > 0 && ch != nil {
		ch.ClosingLine = nil
	}
	if len(issues.Tags) > 0 && ch != nil {
		var keep []string
		seen := map[string]struct{}{}
		for _, t := range ch.Tags {
			t = strings.TrimSpace(strings.ToLower(t))
			if t == "" || bannedTagWords[t] {
				continue
			}
			if _, ok := seen[t]; ok {
				continue
			}
			seen[t] = struct{}{}
			keep = append(keep, t)
		}
		ch.Tags = keep
		if len(ch.Tags) < 2 {
			ch.Tags = []string{"local changes", "this stretch"}
		}
	}
	if len(issues.ThreadSummary) > 0 && thread != nil {
		s := strings.TrimSpace(thread.Summary)
		if s != "" && !strings.HasSuffix(s, ".") && !strings.HasSuffix(s, "?") && !strings.HasSuffix(s, "!") {
			thread.Summary = s + "."
		}
	}
	if len(issues.CarryForward) > 0 && ch != nil && ch.CarryForward != nil {
		ScrubCarryForwardInPlace(ch)
		normalizeChapterCarryForwardInPlace(ch)
	}
}
