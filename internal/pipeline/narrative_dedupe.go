package pipeline

import (
	"regexp"
	"sort"
	"strings"
	"unicode"

	"Katha/internal/domain"
)

const (
	narrativeDupCharSimilarityThreshold  = 0.85
	narrativeDupKeywordJaccardThreshold  = 0.72
	narrativeSentenceMinRunes            = 12
	narrativeSoftProgressionJaccardFloor = 0.55
)

var narrativeStopwords = map[string]struct{}{
	"a": {}, "an": {}, "the": {}, "and": {}, "or": {}, "but": {}, "in": {}, "on": {}, "at": {}, "to": {}, "of": {}, "for": {},
	"with": {}, "as": {}, "by": {}, "from": {}, "into": {}, "over": {}, "after": {}, "before": {}, "this": {}, "that": {},
	"these": {}, "those": {}, "it": {}, "its": {}, "was": {}, "were": {}, "been": {}, "be": {}, "is": {}, "are": {}, "am": {},
	"has": {}, "have": {}, "had": {}, "do": {}, "does": {}, "did": {}, "will": {}, "would": {}, "could": {}, "should": {},
	"may": {}, "might": {}, "must": {}, "can": {}, "also": {}, "just": {}, "more": {}, "most": {}, "some": {}, "any": {},
	"no": {}, "not": {}, "than": {}, "then": {}, "there": {}, "here": {}, "where": {}, "when": {}, "while": {}, "which": {},
	"who": {}, "whom": {}, "what": {}, "how": {}, "why": {}, "about": {}, "through": {}, "during": {},
}

var narrativeGenericEchoPair = regexp.MustCompile(`(?is)\b(refactoring|refactor|effort|efforts|focused|focus|work|worked|happened|significant|substantial)\b`)

// splitSentencesForDedupe splits on . ? ! with a minimum fragment size (aligned with countSentences spirit).
func splitSentencesForDedupe(s string) []string {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil
	}
	var out []string
	var buf strings.Builder
	flush := func() {
		frag := strings.TrimSpace(buf.String())
		buf.Reset()
		if len([]rune(frag)) >= narrativeSentenceMinRunes && hasLetter(frag) {
			out = append(out, frag)
		}
	}
	for _, r := range s {
		buf.WriteRune(r)
		if r == '.' || r == '?' || r == '!' {
			flush()
		}
	}
	tail := strings.TrimSpace(buf.String())
	if len([]rune(tail)) >= narrativeSentenceMinRunes && hasLetter(tail) {
		out = append(out, tail)
	}
	return out
}

func normalizeSentenceForSim(s string) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return ""
	}
	var b strings.Builder
	for _, r := range s {
		switch {
		case unicode.IsLetter(r):
			b.WriteRune(unicode.ToLower(r))
		case unicode.IsNumber(r):
			b.WriteRune(r)
		case unicode.IsSpace(r):
			if b.Len() > 0 && b.String()[b.Len()-1] != ' ' {
				b.WriteByte(' ')
			}
		default:
			// drop punctuation and symbols
		}
	}
	return strings.TrimSpace(b.String())
}

func levenshteinRatioRunes(a, b string) float64 {
	ra, rb := []rune(a), []rune(b)
	if len(ra) == 0 && len(rb) == 0 {
		return 1
	}
	if len(ra) == 0 || len(rb) == 0 {
		return 0
	}
	// Cap cost for long strings (similarity stabilizes)
	const maxLen = 420
	if len(ra) > maxLen {
		ra = ra[:maxLen]
	}
	if len(rb) > maxLen {
		rb = rb[:maxLen]
	}
	d := levenshteinDistanceRunes(ra, rb)
	maxn := max(len(ra), len(rb))
	if maxn == 0 {
		return 1
	}
	return 1 - float64(d)/float64(maxn)
}

func levenshteinDistanceRunes(a, b []rune) int {
	if len(a) < len(b) {
		a, b = b, a
	}
	row := make([]int, len(b)+1)
	for j := range row {
		row[j] = j
	}
	for i := 1; i <= len(a); i++ {
		prev := row[0]
		row[0] = i
		for j := 1; j <= len(b); j++ {
			cur := row[j]
			cost := 0
			if a[i-1] != b[j-1] {
				cost = 1
			}
			row[j] = minThree(prev+1, row[j]+1, row[j-1]+cost)
			prev = cur
		}
	}
	return row[len(b)]
}

func minThree(a, b, c int) int {
	if a <= b && a <= c {
		return a
	}
	if b <= c {
		return b
	}
	return c
}

func significantTokens(s string) map[string]int {
	s = normalizeSentenceForSim(s)
	words := strings.Fields(s)
	out := make(map[string]int)
	for _, w := range words {
		if len(w) < 3 {
			continue
		}
		if _, ok := narrativeStopwords[w]; ok {
			continue
		}
		out[w]++
	}
	return out
}

func jaccardTokens(a, b map[string]int) float64 {
	if len(a) == 0 && len(b) == 0 {
		return 0
	}
	union := 0
	inter := 0
	for w := range a {
		if _, ok := b[w]; ok {
			inter++
		}
		union++
	}
	for w := range b {
		if _, ok := a[w]; !ok {
			union++
		}
	}
	if union == 0 {
		return 0
	}
	return float64(inter) / float64(union)
}

func sentencePairKeywordNearDuplicate(a, b string) bool {
	ta, tb := significantTokens(a), significantTokens(b)
	if len(ta) < 2 || len(tb) < 2 {
		return false
	}
	j := jaccardTokens(ta, tb)
	if j >= narrativeDupKeywordJaccardThreshold {
		la, lb := len([]rune(strings.TrimSpace(a))), len([]rune(strings.TrimSpace(b)))
		if la > 0 && lb > 0 {
			ratio := float64(min(la, lb)) / float64(max(la, lb))
			if ratio >= 0.55 {
				return true
			}
		}
	}
	return false
}

func sentencePairNearDuplicate(a, b string) bool {
	na := normalizeSentenceForSim(a)
	nb := normalizeSentenceForSim(b)
	if na != "" && nb != "" && levenshteinRatioRunes(na, nb) >= narrativeDupCharSimilarityThreshold {
		return true
	}
	return sentencePairKeywordNearDuplicate(a, b)
}

func weakerSentenceIndex(a, b string) int {
	la := len(significantTokens(a))
	lb := len(significantTokens(b))
	ra, rb := len([]rune(strings.TrimSpace(a))), len([]rune(strings.TrimSpace(b)))
	if la < lb {
		return 1
	}
	if lb < la {
		return 0
	}
	if ra < rb {
		return 1
	}
	if rb < ra {
		return 0
	}
	return 1
}

// dedupeConsecutiveSentences removes consecutive near-duplicates; keeps first by default, or the stronger when keyword-dup.
func dedupeConsecutiveSentences(text string) string {
	sents := splitSentencesForDedupe(text)
	if len(sents) <= 1 {
		return strings.TrimSpace(text)
	}
	keep := make([]bool, len(sents))
	for i := range keep {
		keep[i] = true
	}
	for i := 0; i < len(sents)-1; i++ {
		if !keep[i] {
			continue
		}
		j := i + 1
		for j < len(sents) && !keep[j] {
			j++
		}
		if j >= len(sents) {
			break
		}
		na := normalizeSentenceForSim(sents[i])
		nb := normalizeSentenceForSim(sents[j])
		if na != "" && nb != "" && levenshteinRatioRunes(na, nb) >= narrativeDupCharSimilarityThreshold {
			keep[j] = false
			continue
		}
		if sentencePairKeywordNearDuplicate(sents[i], sents[j]) {
			w := weakerSentenceIndex(sents[i], sents[j])
			if w == 0 {
				keep[i] = false
			} else {
				keep[j] = false
			}
		}
	}
	var b strings.Builder
	first := true
	for idx, s := range sents {
		if !keep[idx] {
			continue
		}
		if !first {
			b.WriteByte(' ')
		}
		first = false
		b.WriteString(strings.TrimSpace(s))
	}
	out := strings.TrimSpace(b.String())
	if out == "" {
		return strings.TrimSpace(text)
	}
	return out
}

func dedupeNarrativeFields(d *finalStoryDraft) {
	if d == nil {
		return
	}
	if t := dedupeConsecutiveSentences(strings.TrimSpace(d.Opening)); t != "" {
		d.Opening = t
	}
	if t := dedupeConsecutiveSentences(strings.TrimSpace(d.NarrativeSummary)); t != "" {
		d.NarrativeSummary = t
	}
}

// openingRemainderAfterFirstSentence returns text after the first sentence boundary, or "" if none.
func openingRemainderAfterFirstSentence(opening string) string {
	opening = strings.TrimSpace(opening)
	if opening == "" {
		return ""
	}
	sents := splitSentencesForDedupe(opening)
	if len(sents) <= 1 {
		return ""
	}
	return strings.TrimSpace(strings.Join(sents[1:], " "))
}

// trimNarrativeOpeningCrossField clears or shortens narrativeSummary when it echoes the opening lead.
func trimNarrativeOpeningCrossField(d *finalStoryDraft) {
	if d == nil {
		return
	}
	o := strings.TrimSpace(d.Opening)
	ns := strings.TrimSpace(d.NarrativeSummary)
	if o == "" || ns == "" {
		return
	}
	first := splitSentencesForDedupe(o)
	if len(first) == 0 {
		return
	}
	lead := first[0]
	if sentencePairNearDuplicate(lead, ns) {
		rem := openingRemainderAfterFirstSentence(o)
		if rem != "" && !sentencePairNearDuplicate(lead, rem) && len([]rune(rem)) >= 40 {
			d.NarrativeSummary = truncateRunes(rem, 1200)
			return
		}
		d.NarrativeSummary = ""
		return
	}
	// Long narrative highly similar to opening prefix
	prefix := truncateRunes(o, 400)
	if len([]rune(ns)) >= 40 && sentencePairNearDuplicate(prefix, ns) {
		rem := openingRemainderAfterFirstSentence(o)
		if rem != "" && len([]rune(rem)) >= 40 {
			d.NarrativeSummary = truncateRunes(rem, 1200)
		} else {
			d.NarrativeSummary = ""
		}
	}
}

func softenGenericNarrativePairs(d *finalStoryDraft, stage2 crossRepoSynthesis, prepared preparedInput) {
	if d == nil {
		return
	}
	softenField := func(text *string) {
		s := strings.TrimSpace(*text)
		if s == "" {
			return
		}
		sents := splitSentencesForDedupe(s)
		if len(sents) < 2 {
			return
		}
		for i := 0; i < len(sents)-1; i++ {
			a, b := sents[i], sents[i+1]
			if !narrativeGenericEchoPair.MatchString(a) || !narrativeGenericEchoPair.MatchString(b) {
				continue
			}
			ja := significantTokens(a)
			jb := significantTokens(b)
			if len(ja) < 2 || len(jb) < 2 {
				continue
			}
			if jaccardTokens(ja, jb) < narrativeSoftProgressionJaccardFloor {
				continue
			}
			repl := deterministicReflectionSentence(stage2, prepared)
			if repl == "" {
				continue
			}
			if sentencePairNearDuplicate(a, repl) || sentencePairNearDuplicate(b, repl) {
				continue
			}
			// Replace second sentence of the pair
			sents[i+1] = repl
			*text = strings.TrimSpace(strings.Join(sents, " "))
			return
		}
	}
	softenField(&d.Opening)
	softenField(&d.NarrativeSummary)
}

// narrativeBeatOverlapThreshold is max allowed normalized Levenshtein similarity between whole-beat paragraphs.
const narrativeBeatOverlapThreshold = 0.70

func storyBeatsCompleteFull(d *finalStoryDraft) bool {
	if d == nil {
		return false
	}
	return strings.TrimSpace(d.StoryHook) != "" &&
		strings.TrimSpace(d.StoryExecution) != "" &&
		strings.TrimSpace(d.StoryReflection) != "" &&
		strings.TrimSpace(d.StoryMeaning) != ""
}

// storyBeatsCompleteShortNote is true when the draft is intentionally a single-paragraph body (short_note path).
func storyBeatsCompleteShortNote(d *finalStoryDraft) bool {
	if d == nil {
		return false
	}
	sp := trimParagraphList(d.StoryParagraphs)
	if len(sp) == 1 &&
		strings.TrimSpace(d.StoryExecution) == "" &&
		strings.TrimSpace(d.StoryReflection) == "" &&
		strings.TrimSpace(d.StoryMeaning) == "" {
		return true
	}
	if strings.TrimSpace(d.StoryHook) == "" {
		return false
	}
	return strings.TrimSpace(d.StoryExecution) == "" &&
		strings.TrimSpace(d.StoryReflection) == "" &&
		strings.TrimSpace(d.StoryMeaning) == ""
}

func storyBeatsComplete(d *finalStoryDraft) bool {
	return storyBeatsCompleteFull(d) || storyBeatsCompleteShortNote(d)
}

func composeStoryBeatsIntoOpeningField(d *finalStoryDraft) {
	if storyBeatsCompleteShortNote(d) {
		body := strings.TrimSpace(d.StoryHook)
		if body == "" {
			sp := trimParagraphList(d.StoryParagraphs)
			if len(sp) > 0 {
				body = sp[0]
			}
		}
		d.Opening = body
		d.NarrativeSummary = ""
		return
	}
	if !storyBeatsCompleteFull(d) {
		return
	}
	h := strings.TrimSpace(d.StoryHook)
	e := strings.TrimSpace(d.StoryExecution)
	r := strings.TrimSpace(d.StoryReflection)
	m := strings.TrimSpace(d.StoryMeaning)
	d.Opening = h + "\n\n" + e + "\n\n" + r + "\n\n" + m
	d.NarrativeSummary = ""
}

func narrativeBeatsTooSimilar(a, b string, threshold float64) bool {
	a = strings.TrimSpace(a)
	b = strings.TrimSpace(b)
	if a == "" || b == "" {
		return false
	}
	na := normalizeSentenceForSim(a)
	nb := normalizeSentenceForSim(b)
	if len([]rune(na)) < 24 || len([]rune(nb)) < 24 {
		return false
	}
	return levenshteinRatioRunes(na, nb) >= threshold
}

func deterministicMeaningFallback(stage2 crossRepoSynthesis, prepared preparedInput) string {
	if len(stage2.DominantThemes) > 0 {
		t := strings.TrimSpace(stage2.DominantThemes[0])
		if len(t) >= 3 {
			return "The thread worth carrying forward is " + t + "—not as a label, but as the decision pressure that kept steering what felt worth shipping next."
		}
	}
	if len(prepared.TopRepositories) > 0 {
		r := strings.TrimSpace(prepared.TopRepositories[0].Repo)
		if r != "" {
			return "If there is a single direction here, it is making " + r + " feel maintainable for the person opening the repo six months from now."
		}
	}
	return ""
}

func deterministicExecutionFromDraft(d *finalStoryDraft) string {
	if d == nil {
		return ""
	}
	var parts []string
	for _, km := range d.KeyMoments {
		km = strings.TrimSpace(km)
		if len([]rune(km)) < 18 {
			continue
		}
		parts = append(parts, km)
		if len(parts) >= 2 {
			break
		}
	}
	if len(parts) < 2 {
		for _, ps := range d.ProblemsSolved {
			ps = strings.TrimSpace(ps)
			if len([]rune(ps)) < 18 {
				continue
			}
			parts = append(parts, ps)
			if len(parts) >= 2 {
				break
			}
		}
	}
	if len(parts) == 0 {
		return ""
	}
	return strings.TrimSpace(strings.Join(parts, " "))
}

func postProcessStoryBeatsOverlap(d *finalStoryDraft, stage2 crossRepoSynthesis, prepared preparedInput) {
	if storyBeatsCompleteShortNote(d) || !storyBeatsCompleteFull(d) {
		return
	}
	d.StoryHook = dedupeConsecutiveSentences(strings.TrimSpace(d.StoryHook))
	d.StoryExecution = dedupeConsecutiveSentences(strings.TrimSpace(d.StoryExecution))
	d.StoryReflection = dedupeConsecutiveSentences(strings.TrimSpace(d.StoryReflection))
	d.StoryMeaning = dedupeConsecutiveSentences(strings.TrimSpace(d.StoryMeaning))
	th := narrativeBeatOverlapThreshold
	if narrativeBeatsTooSimilar(d.StoryHook, d.StoryExecution, th) {
		if repl := deterministicExecutionFromDraft(d); repl != "" && !narrativeBeatsTooSimilar(d.StoryHook, repl, th-0.05) {
			d.StoryExecution = repl
		}
	}
	if narrativeBeatsTooSimilar(d.StoryHook, d.StoryReflection, th) ||
		narrativeBeatsTooSimilar(d.StoryExecution, d.StoryReflection, th) {
		repl := deterministicReflectionSentence(stage2, prepared)
		if repl != "" && !narrativeBeatsTooSimilar(d.StoryHook, repl, th-0.05) && !narrativeBeatsTooSimilar(d.StoryExecution, repl, th-0.05) {
			d.StoryReflection = repl
		}
	}
	if narrativeBeatsTooSimilar(d.StoryReflection, d.StoryMeaning, th) ||
		narrativeBeatsTooSimilar(d.StoryHook, d.StoryMeaning, th) ||
		narrativeBeatsTooSimilar(d.StoryExecution, d.StoryMeaning, th) {
		repl := deterministicMeaningFallback(stage2, prepared)
		if repl != "" && !narrativeBeatsTooSimilar(d.StoryHook, repl, th-0.05) && !narrativeBeatsTooSimilar(d.StoryReflection, repl, th-0.05) &&
			!narrativeBeatsTooSimilar(d.StoryExecution, repl, th-0.05) {
			d.StoryMeaning = repl
		}
	}
	composeStoryBeatsIntoOpeningField(d)
}

func deterministicReflectionSentence(stage2 crossRepoSynthesis, prepared preparedInput) string {
	if len(stage2.DominantThemes) > 0 {
		t := strings.TrimSpace(stage2.DominantThemes[0])
		if len(t) >= 3 {
			return "The through-line that kept surfacing was " + t + " — less about volume than about where attention kept returning."
		}
	}
	if len(prepared.TopRepositories) > 0 {
		r := strings.TrimSpace(prepared.TopRepositories[0].Repo)
		if r != "" {
			return "Stepping back, " + r + " is where tradeoffs became visible, not just in diffs but in what got deferred."
		}
	}
	return ""
}

func commitTitleSuggestsUnblock(title string) bool {
	l := strings.ToLower(strings.TrimSpace(title))
	if l == "" {
		return false
	}
	keywords := []string{
		"fix", "cleanup", "clean up", "refactor", "remove", "error", "handle",
		"repair", "unblock", "resolve", "patch", "guard", "validat", "normaliz",
		"parser", "recover", "dedupe", "harden", "tighten",
	}
	for _, k := range keywords {
		if strings.Contains(l, k) {
			return true
		}
	}
	return false
}

func patchThinProblemsSolvedFromCommits(d *finalStoryDraft, prepared preparedInput, activityTotal int, hints StoryQualityHints, knownReposLen int) {
	if d == nil || activityTotal < 8 {
		return
	}
	if !problemsSolvedInsufficient(*d, activityTotal, hints, knownReposLen) {
		return
	}
	minNeed := 2
	if effectiveRepoCount(hints, knownReposLen) == 1 {
		minNeed = 1
	}
	if len(d.ProblemsSolved) >= minNeed {
		return
	}
	room := min(2, minNeed-len(d.ProblemsSolved))
	if room <= 0 {
		return
	}

	seen := map[string]struct{}{}
	for _, x := range d.ProblemsSolved {
		seen[strings.ToLower(strings.TrimSpace(x))] = struct{}{}
	}
	byRepo := map[string][]string{}
	for _, a := range prepared.Activities {
		if a.Type != string(domain.ActivityCommit) {
			continue
		}
		t := strings.TrimSpace(normalizeCommitMessage(a.Title))
		if len(t) < 12 || !commitTitleSuggestsUnblock(t) {
			continue
		}
		low := strings.ToLower(t)
		if _, ok := seen[low]; ok {
			continue
		}
		seen[low] = struct{}{}
		repo := strings.TrimSpace(a.Repo)
		if repo == "" {
			continue
		}
		byRepo[repo] = append(byRepo[repo], t)
	}

	eff := effectiveRepoCount(hints, knownReposLen)
	additions := problemsSolvedThemedBullets(byRepo, eff, room)
	for _, line := range additions {
		if line == "" {
			continue
		}
		low := strings.ToLower(line)
		dup := false
		for _, x := range d.ProblemsSolved {
			if strings.ToLower(strings.TrimSpace(x)) == low {
				dup = true
				break
			}
		}
		if dup {
			continue
		}
		d.ProblemsSolved = append(d.ProblemsSolved, truncateRunes(line, 260))
		if len(d.ProblemsSolved) >= minNeed {
			break
		}
	}
}

// problemsSolvedThemedBullets builds at most maxOut short journal-style lines from grouped commits.
func problemsSolvedThemedBullets(byRepo map[string][]string, effectiveRepoCount int, maxOut int) []string {
	if maxOut <= 0 || len(byRepo) == 0 {
		return nil
	}
	type repoCount struct {
		repo string
		n    int
	}
	var ranks []repoCount
	for r, msgs := range byRepo {
		ranks = append(ranks, repoCount{r, len(msgs)})
	}
	sort.Slice(ranks, func(i, j int) bool {
		if ranks[i].n != ranks[j].n {
			return ranks[i].n > ranks[j].n
		}
		return ranks[i].repo < ranks[j].repo
	})
	if len(ranks) == 0 {
		return nil
	}

	multi := effectiveRepoCount > 1 || len(ranks) > 1
	if !multi || len(ranks) == 1 {
		repo := ranks[0].repo
		theme := shortenCommitThemePhrase(byRepo[repo])
		line := "In " + repo + ": cleared " + theme + " so the next changes land without reopening the same gaps."
		return []string{truncateRunes(line, 260)}
	}

	if maxOut >= 2 && len(ranks) >= 2 {
		var out []string
		for i := 0; i < 2 && i < len(ranks); i++ {
			repo := ranks[i].repo
			theme := shortenCommitThemePhrase(byRepo[repo])
			line := "In " + repo + ": lifted blockers around " + theme + " so iteration stayed shippable."
			out = append(out, truncateRunes(line, 260))
		}
		return out[:min(len(out), maxOut)]
	}

	r0, r1 := ranks[0].repo, ranks[1].repo
	t0 := shortenCommitThemePhrase(byRepo[r0])
	t1 := shortenCommitThemePhrase(byRepo[r1])
	line := "Across " + r0 + " and " + r1 + ": tied up " + t0 + " and " + t1 + " without leaving regressions behind."
	return []string{truncateRunes(line, 260)}
}

func stripConventionalCommitSubjectLine(m string) string {
	m = strings.TrimSpace(strings.TrimSuffix(m, "."))
	if m == "" {
		return m
	}
	if idx := strings.IndexByte(m, ':'); idx > 0 && idx < 36 {
		head := strings.ToLower(strings.TrimSpace(m[:idx]))
		if strings.Contains(head, "feat") || strings.Contains(head, "fix") || strings.Contains(head, "chore") ||
			strings.Contains(head, "refactor") || strings.Contains(head, "test") || strings.Contains(head, "perf") ||
			strings.Contains(head, "docs") || strings.Contains(head, "build") {
			tail := strings.TrimSpace(m[idx+1:])
			if len(tail) > 2 {
				return tail
			}
		}
	}
	return m
}

func shortenCommitThemePhrase(msgs []string) string {
	if len(msgs) == 0 {
		return "fixes and cleanup"
	}
	toks := map[string]int{}
	for _, m := range msgs {
		m = stripConventionalCommitSubjectLine(m)
		for _, w := range strings.Fields(strings.ToLower(m)) {
			if len(w) < 4 {
				continue
			}
			if _, ok := narrativeStopwords[w]; ok {
				continue
			}
			toks[w]++
		}
	}
	type wc struct {
		w string
		c int
	}
	var scored []wc
	for w, c := range toks {
		scored = append(scored, wc{w, c})
	}
	sort.Slice(scored, func(i, j int) bool {
		if scored[i].c != scored[j].c {
			return scored[i].c > scored[j].c
		}
		return scored[i].w < scored[j].w
	})
	var pick []string
	for i := 0; i < len(scored) && len(pick) < 4; i++ {
		pick = append(pick, scored[i].w)
	}
	if len(pick) == 0 {
		s := strings.TrimSpace(msgs[0])
		if len(s) > 48 {
			s = truncateRunes(s, 48)
		}
		return s
	}
	return strings.Join(pick, ", ")
}

// patchWeakStoryBeats replaces borderline execution/reflection/meaning text before quality gates (small local models).
func patchWeakStoryBeats(d *finalStoryDraft, knownRepos []string, hints StoryQualityHints, stage2 crossRepoSynthesis, prepared preparedInput) {
	if d == nil || storyBeatsCompleteShortNote(d) || !storyBeatsCompleteFull(d) {
		return
	}
	activityTotal := prepared.ActivitySummary.Total
	patchThinProblemsSolvedFromCommits(d, prepared, activityTotal, hints, len(knownRepos))
	RepairStoryBeatLongSentences(d)
	e := strings.TrimSpace(d.StoryExecution)
	if !storyExecutionGrounded(e, knownRepos, hints) {
		if repl := deterministicExecutionFromDraft(d); repl != "" {
			d.StoryExecution = truncateRunes(strings.TrimSpace(repl), 480)
		} else if s := buildExecutionBackfillFromLists(d.KeyMoments, d.ProblemsSolved); s != "" {
			d.StoryExecution = truncateRunes(strings.TrimSpace(s), 480)
		} else if len(d.TopProjects) > 0 {
			r := strings.TrimSpace(d.TopProjects[0].Repo)
			if r != "" {
				d.StoryExecution = truncateRunes("Shipped iteration in "+r+" tracked refactors and fixes named in key moments.", 480)
			}
		}
	}
	e = strings.TrimSpace(d.StoryExecution)
	refl := strings.TrimSpace(d.StoryReflection)
	if !storyReflectionHasInsight(refl) {
		if repl := deterministicReflectionSentence(stage2, prepared); repl != "" {
			h := strings.TrimSpace(d.StoryHook)
			th := narrativeBeatOverlapThreshold
			if !narrativeBeatsTooSimilar(h, repl, th-0.05) && (e == "" || !narrativeBeatsTooSimilar(e, repl, th-0.05)) {
				d.StoryReflection = truncateRunes(strings.TrimSpace(repl), 520)
			}
		}
	}
	if !storyReflectionHasInsight(strings.TrimSpace(d.StoryReflection)) {
		d.StoryReflection = truncateRunes("What became clear was less about volume than about where tradeoffs kept colliding when scope and reliability both felt non-negotiable.", 520)
	}
	if !storyMeaningHasTakeaway(strings.TrimSpace(d.StoryMeaning)) {
		if repl := deterministicMeaningFallback(stage2, prepared); repl != "" {
			d.StoryMeaning = truncateRunes(strings.TrimSpace(repl), 520)
		}
	}
	if !storyMeaningHasTakeaway(strings.TrimSpace(d.StoryMeaning)) {
		d.StoryMeaning = truncateRunes("Carrying this forward means tightening the same feedback loops rather than chasing new scope.", 520)
	}
	if !storyBeatsCompleteFull(d) {
		return
	}
	rc := effectiveRepoCount(hints, len(knownRepos))
	scrubDraftBannedPhrases(d, rc)
	RepairStoryBeatLongSentences(d)
	if !storyBeatsCompleteFull(d) {
		return
	}
	th := narrativeBeatOverlapThreshold
	r := strings.TrimSpace(d.StoryReflection)
	m := strings.TrimSpace(d.StoryMeaning)
	if r != "" && m != "" && narrativeBeatsTooSimilar(r, m, th) {
		if repl := deterministicMeaningFallback(stage2, prepared); repl != "" && !narrativeBeatsTooSimilar(r, repl, th-0.05) {
			d.StoryMeaning = truncateRunes(strings.TrimSpace(repl), 520)
		}
	}
	composeStoryBeatsIntoOpeningField(d)
}

// finalNarrativeSanitize applies dedupe, cross-field trim, and narrow progression softening.
func finalNarrativeSanitize(d *finalStoryDraft, stage2 crossRepoSynthesis, prepared preparedInput, knownRepos []string, hints StoryQualityHints) {
	if storyBeatsCompleteShortNote(d) {
		composeStoryBeatsIntoOpeningField(d)
		rc := effectiveRepoCount(hints, len(knownRepos))
		scrubDraftBannedPhrases(d, rc)
		RepairStoryBeatLongSentences(d)
		return
	}
	if storyBeatsCompleteFull(d) {
		postProcessStoryBeatsOverlap(d, stage2, prepared)
		patchWeakStoryBeats(d, knownRepos, hints, stage2, prepared)
		return
	}
	dedupeNarrativeFields(d)
	trimNarrativeOpeningCrossField(d)
	softenGenericNarrativePairs(d, stage2, prepared)
	dedupeNarrativeFields(d)
	rc := effectiveRepoCount(hints, len(knownRepos))
	scrubDraftBannedPhrases(d, rc)
}

// narrativeEchoFallback runs after a repair attempt still fails only echo checks: trim cross-field and dedupe again.
func narrativeEchoFallback(d *finalStoryDraft, stage2 crossRepoSynthesis, prepared preparedInput, knownRepos []string, hints StoryQualityHints) {
	finalNarrativeSanitize(d, stage2, prepared, knownRepos, hints)
	if narrativeCrossFieldEchoesOpening(d.Opening, d.NarrativeSummary) {
		rem := strings.TrimSpace(openingRemainderAfterFirstSentence(d.Opening))
		if len([]rune(rem)) >= 40 {
			d.NarrativeSummary = truncateRunes(rem, 1200)
		} else {
			d.NarrativeSummary = ""
		}
		dedupeNarrativeFields(d)
	}
}

// narrativeFieldHasConsecutiveNearDuplicates reports consecutive near-duplicate sentences in one prose field.
func narrativeFieldHasConsecutiveNearDuplicates(text string) bool {
	sents := splitSentencesForDedupe(text)
	for i := 0; i < len(sents)-1; i++ {
		if sentencePairNearDuplicate(sents[i], sents[i+1]) {
			return true
		}
	}
	return false
}

// narrativeCrossFieldEchoesOpening is true when narrativeSummary largely repeats the opening lead.
func narrativeCrossFieldEchoesOpening(opening, narrativeSummary string) bool {
	o := strings.TrimSpace(opening)
	ns := strings.TrimSpace(narrativeSummary)
	if o == "" || ns == "" {
		return false
	}
	first := splitSentencesForDedupe(o)
	if len(first) == 0 {
		return false
	}
	if sentencePairNearDuplicate(first[0], ns) {
		return true
	}
	prefix := truncateRunes(o, 400)
	return len([]rune(ns)) >= 40 && sentencePairNearDuplicate(prefix, ns)
}

// appendSentenceIfNotSimilar appends sentence to base when under similarity threshold vs last sentence of base.
func appendSentenceIfNotSimilar(base, sentence string, threshold float64) string {
	sentence = strings.TrimSpace(sentence)
	if sentence == "" {
		return base
	}
	b := strings.TrimSpace(base)
	if b == "" {
		return sentence
	}
	lastSents := splitSentencesForDedupe(b)
	if len(lastSents) == 0 {
		return appendSentenceRaw(b, sentence)
	}
	last := lastSents[len(lastSents)-1]
	na := normalizeSentenceForSim(last)
	nb := normalizeSentenceForSim(sentence)
	if na != "" && nb != "" && levenshteinRatioRunes(na, nb) >= threshold {
		return base
	}
	if sentencePairNearDuplicate(last, sentence) {
		return base
	}
	return appendSentenceRaw(b, sentence)
}

func appendSentenceRaw(base, sentence string) string {
	sentence = strings.TrimSpace(sentence)
	if sentence == "" {
		return base
	}
	b := strings.TrimSpace(base)
	if !strings.HasSuffix(b, ".") && !strings.HasSuffix(b, "!") && !strings.HasSuffix(b, "?") {
		b += "."
	}
	return b + " " + sentence
}

const paragraphSubstringRuneRatio = 0.60

func meaningfulWordPrefixTokens(s string, maxWords int) []string {
	s = normalizeSentenceForSim(s)
	words := strings.Fields(s)
	var out []string
	for _, w := range words {
		if len(w) < 3 {
			continue
		}
		if _, ok := narrativeStopwords[w]; ok {
			continue
		}
		out = append(out, w)
		if len(out) >= maxWords {
			break
		}
	}
	return out
}

// IsNearDuplicate reports whether two paragraphs repeat the same idea (payload normalization / validation).
func IsNearDuplicate(a, b string) bool {
	a = strings.TrimSpace(a)
	b = strings.TrimSpace(b)
	if a == "" || b == "" {
		return false
	}
	if a == b {
		return true
	}
	na, nb := normalizeSentenceForSim(a), normalizeSentenceForSim(b)
	if na != "" && na == nb {
		return true
	}
	if len(na) >= 12 && len(nb) >= 12 {
		if strings.Contains(na, nb) || strings.Contains(nb, na) {
			ra, rb := []rune(a), []rune(b)
			if len(ra) > 0 && len(rb) > 0 {
				r := float64(min(len(ra), len(rb))) / float64(max(len(ra), len(rb)))
				if r >= paragraphSubstringRuneRatio {
					return true
				}
			}
		}
	}
	if sentencePairKeywordNearDuplicate(a, b) {
		return true
	}
	pa := meaningfulWordPrefixTokens(a, 12)
	pb := meaningfulWordPrefixTokens(b, 12)
	if len(pa) >= 8 && len(pb) >= 8 {
		n := min(len(pa), len(pb))
		same := 0
		for i := 0; i < n; i++ {
			if pa[i] != pb[i] {
				break
			}
			same++
		}
		if same >= 8 {
			return true
		}
	}
	return false
}

// ParagraphConcreteScore ranks how specific a paragraph is; higher = more evidence-like.
func ParagraphConcreteScore(s string) int {
	s = strings.TrimSpace(s)
	if s == "" {
		return 0
	}
	score := 0
	low := strings.ToLower(s)
	for _, suf := range []string{".go", ".ts", ".tsx", ".jsx", ".rs", ".py", ".md", ".json", ".yaml", ".yml", ".sql"} {
		if strings.Contains(low, suf) {
			score += 2
		}
	}
	for _, v := range []string{
		"shipped", "merged", "fixed", "commit", "refactor", "pull request", "issue",
		"branch", "pipeline", "build", "deploy", "test", "lint", "api",
	} {
		if strings.Contains(low, v) {
			score++
		}
	}
	for i := 0; i < len(low)-1; i++ {
		if low[i] == '/' {
			before := i > 0 && (low[i-1] == '-' || low[i-1] == '_' || (low[i-1] >= 'a' && low[i-1] <= 'z') || (low[i-1] >= '0' && low[i-1] <= '9'))
			after := i+1 < len(low) && ((low[i+1] >= 'a' && low[i+1] <= 'z') || (low[i+1] >= '0' && low[i+1] <= '9'))
			if before && after {
				score += 4
				break
			}
		}
	}
	return score
}
