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
	Title            []string
	OpeningLine      []string
	Body             []string
	ClosingLine      []string
	Tags             []string
	ThreadLabel      []string
	ThreadSummary    []string
	MaterialFragments []string
}

func (c *ChapterValidationIssues) any() bool {
	return len(c.Title) > 0 || len(c.OpeningLine) > 0 || len(c.Body) > 0 || len(c.ClosingLine) > 0 ||
		len(c.Tags) > 0 || len(c.ThreadLabel) > 0 || len(c.ThreadSummary) > 0 || len(c.MaterialFragments) > 0
}

// ValidateGeneratedChapter checks narrative + thread + tags; fragments are checked lightly (deterministic path).
func ValidateGeneratedChapter(
	ch domain.ChapterNarrative,
	thread domain.MaterialThread,
	frags []domain.MaterialFragment,
	recentTitles, recentClosing, recentHints []string,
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
	iss.ThreadLabel = validateThreadLabel(thread.Label)
	chapterText := narrativeChapterText(ch)
	iss.ThreadSummary = validateThreadSummary(thread.Summary)
	iss.ThreadSummary = append(iss.ThreadSummary, validateThreadAgainstChapter(thread, chapterText, frags)...)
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
	low := strings.ToLower(ch.Title + " " + ch.OpeningLine + " " + strings.Join(ch.Body, " ") + " " + thread.Summary + " " + thread.Label)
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
}
