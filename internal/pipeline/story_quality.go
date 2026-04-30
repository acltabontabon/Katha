package pipeline

import (
	"fmt"
	"strings"
	"unicode"
)

// Narrative echo validation (Stage 3); repair prompt and fallback use the same wording.
const (
	reasonOpeningConsecutiveDup   = "opening: consecutive near-duplicate sentences; each sentence should add new information"
	reasonNarrativeConsecutiveDup = "narrativeSummary: consecutive near-duplicate sentences; each sentence should add new information"
	reasonNarrativeEchoesOpening  = "narrativeSummary echoes the opening without new detail; write continuation or a distinct angle"
	reasonStoryHookConcrete       = "storyHook must name a repository or concrete work area from evidence (or match a listed theme)"
	reasonStoryReflectionInsight  = "storyReflection must add tension, insight, or a question—not a recap of storyHook"
	reasonStoryMeaningTakeaway    = "storyMeaning must give direction, purpose, or takeaway—not a recap of storyReflection"
	reasonStoryBeatOverlap        = "storyReflection or storyMeaning is too similar to an earlier beat (rewrite with a new layer of meaning)"
)

func reasonsAreOnlyNarrativeEchoReasons(reasons []string) bool {
	if len(reasons) == 0 {
		return false
	}
	for _, r := range reasons {
		if !isNarrativeEchoReasonString(r) {
			return false
		}
	}
	return true
}

func isNarrativeEchoReasonString(r string) bool {
	low := strings.ToLower(r)
	return strings.Contains(low, "near-duplicate") || strings.Contains(low, "echoes the opening") ||
		strings.Contains(low, "too similar to an earlier beat")
}

// reasonsAreOnlyStoryHookReasons is true when every failure is the storyHook grounding check (targeted repair).
func reasonsAreOnlyStoryHookReasons(reasons []string) bool {
	if len(reasons) == 0 {
		return false
	}
	for _, r := range reasons {
		if r != reasonStoryHookConcrete {
			return false
		}
	}
	return true
}

var bannedPhrases = []string{
	"growth and progress",
	"journey of growth",
	"journey of learning",
	"as i reflect",
	"final stretch",
	"diverse contributors",
	"steady execution",
	"adaptive problem solving",
	"dominant thread",
	"code fragments",
	"event-level shifts",
	"intersection of build and design",
	"i am reminded",
	" as a journey",
	"reflect on the past",
	"looking back on this period",
	"during this period",
	"during this time",
	"over this period",
	"in this period",
	"commits across",
	"pull requests across",
	"issues across",
	"the period saw",
	"efforts were focused",
	"efforts were made",
	"work was focused",
	"work was done across",
	"this period saw",
	"significant activity",
	"notable changes",
	"across multiple projects",
	"foundational structures",
}

var genericTitlePatterns = []string{
	"engineering journal",
	"katha journal",
	"weekly summary",
	"monthly recap",
	"april journal",
	"growth and progress",
	"steady progress",
	"a time of growth",
	"chapter of reflection",
	"chapter of growth",
	"looking back",
	"journey forward",
	"building momentum",
	"katha engineering journal",
	"the final katha",
}

// StoryQualityHints carries Stage 2 text used to relax opening checks (repo, theme, or synthesis overlap).
type StoryQualityHints struct {
	PeriodSummary string
	Themes        []string
}

func validateStoryQuality(draft finalStoryDraft, activityTotal int, knownRepos []string, hints StoryQualityHints) []string {
	var reasons []string
	opening := strings.TrimSpace(draft.Opening)
	minOpening := 2
	if activityTotal >= 8 {
		minOpening = 3
	}
	if storyBeatsComplete(&draft) {
		h := strings.TrimSpace(draft.StoryHook)
		r := strings.TrimSpace(draft.StoryReflection)
		m := strings.TrimSpace(draft.StoryMeaning)
		if !storyHookConcrete(h, knownRepos, hints) {
			reasons = append(reasons, reasonStoryHookConcrete)
		}
		if !storyReflectionHasInsight(r) {
			reasons = append(reasons, reasonStoryReflectionInsight)
		}
		if !storyMeaningHasTakeaway(m) {
			reasons = append(reasons, reasonStoryMeaningTakeaway)
		}
		th := narrativeBeatOverlapThreshold
		if narrativeBeatsTooSimilar(h, r, th) || narrativeBeatsTooSimilar(r, m, th) || narrativeBeatsTooSimilar(h, m, th) {
			reasons = append(reasons, reasonStoryBeatOverlap)
		}
		if narrativeFieldHasConsecutiveNearDuplicates(h) || narrativeFieldHasConsecutiveNearDuplicates(r) || narrativeFieldHasConsecutiveNearDuplicates(m) {
			reasons = append(reasons, reasonOpeningConsecutiveDup)
		}
		if countOpeningUnits(opening) < minOpening {
			reasons = append(reasons, fmt.Sprintf("composed intro must read as at least %d sentence units with concrete work", minOpening))
		}
		if countOpeningUnits(opening) >= minOpening && !openingRelaxedOK(opening, knownRepos, hints) {
			reasons = append(reasons, "intro should mention at least one known repository or listed theme")
		}
		if countOpeningUnits(opening) >= minOpening && activityTotal >= 8 && !openingHasConcreteWorkArea(opening) {
			reasons = append(reasons, "intro should mention at least one concrete work area")
		}
	} else {
		if countOpeningUnits(opening) < minOpening {
			reasons = append(reasons, fmt.Sprintf("opening must be at least %d sentences with concrete work", minOpening))
		}
		if strings.HasPrefix(strings.ToLower(opening), "as i reflect") {
			reasons = append(reasons, "opening must not start with as I reflect")
		}
		if countOpeningUnits(opening) >= minOpening && !openingRelaxedOK(opening, knownRepos, hints) {
			reasons = append(reasons, "opening should mention at least one known repository or listed theme")
		}
		if countOpeningUnits(opening) >= minOpening && activityTotal >= 8 && !openingHasConcreteWorkArea(opening) {
			reasons = append(reasons, "opening should mention at least one concrete work area")
		}
	}
	corpus := joinDraftText(draft)
	low := strings.ToLower(corpus)
	for _, phrase := range bannedPhrases {
		if strings.Contains(low, phrase) {
			reasons = append(reasons, "contains banned phrase: "+phrase)
		}
	}
	if len(draft.KeyMoments) > 3 {
		reasons = append(reasons, "keyMoments must have at most 3 entries (overflow belongs in storyReflection or storyMeaning)")
	}
	if activityTotal >= 8 && len(draft.KeyMoments) < 2 {
		reasons = append(reasons, "keyMoments must have at least 2 substantive highlights for the amount of activity")
	}
	listTooLong := func(field string, n int) {
		if n > 3 {
			reasons = append(reasons, field+" must have at most 3 entries (overflow belongs in storyReflection or storyMeaning)")
		}
	}
	listTooLong("problemsSolved", len(draft.ProblemsSolved))
	listTooLong("frictionPoints", len(draft.FrictionPoints))
	listTooLong("learnings", len(draft.Learnings))
	listTooLong("performanceReviewNotes", len(draft.PerformanceReviewNotes))
	listTooLong("nextChapter", len(draft.NextChapter))
	if len(draft.TopProjects) > 3 {
		reasons = append(reasons, "topProjects must have at most 3 entries")
	}
	if activityTotal >= 8 && len(draft.PerformanceReviewNotes) < 1 {
		reasons = append(reasons, "need at least one note-for-later line for the amount of activity")
	}
	if sectionTooThin(draft.KeyMoments, activityTotal) {
		reasons = append(reasons, "keyMoments are too thin or too few for the amount of activity")
	}
	if sectionTooThin(draft.ProblemsSolved, activityTotal) {
		reasons = append(reasons, "problemsSolved are too thin or too few")
	}
	if sectionTooThin(draft.Learnings, activityTotal) {
		reasons = append(reasons, "learnings are too thin or too few")
	}
	if oneLinerMajority(draft.KeyMoments) || oneLinerMajoritySparse(draft.ProblemsSolved) || oneLinerMajoritySparse(draft.Learnings) {
		reasons = append(reasons, "too many one-line bullets in key sections")
	}
	if activityTotal >= 8 && len(draft.NextChapter) < 2 {
		reasons = append(reasons, "need at least 2 next chapter items for the amount of activity")
	}
	if activityTotal >= 8 && len(draft.TopProjects) < 2 {
		reasons = append(reasons, "topProjects must include at least two repositories for the amount of activity")
	}
	if len(knownRepos) > 0 && len(draft.TopProjects) > 0 && !topProjectsReferenceRealRepos(draft.TopProjects, knownRepos) {
		reasons = append(reasons, "topProjects must reference real repositories from the evidence")
	}
	ns := strings.TrimSpace(draft.NarrativeSummary)
	if !storyBeatsComplete(&draft) {
		if narrativeFieldHasConsecutiveNearDuplicates(opening) {
			reasons = append(reasons, reasonOpeningConsecutiveDup)
		}
		if narrativeFieldHasConsecutiveNearDuplicates(ns) {
			reasons = append(reasons, reasonNarrativeConsecutiveDup)
		}
		if narrativeCrossFieldEchoesOpening(opening, ns) {
			reasons = append(reasons, reasonNarrativeEchoesOpening)
		}
	}
	return reasons
}

func storyHookConcrete(hook string, knownRepos []string, hints StoryQualityHints) bool {
	hook = strings.TrimSpace(hook)
	if hook == "" {
		return false
	}
	if openingConcreteRefCount(hook, knownRepos) >= 1 {
		return true
	}
	if openingHasConcreteWorkSignals(hook) {
		return true
	}
	return openingRelaxedOK(hook, knownRepos, hints)
}

func storyReflectionHasInsight(s string) bool {
	s = strings.TrimSpace(s)
	if len([]rune(s)) < 32 {
		return false
	}
	low := strings.ToLower(s)
	tokens := []string{"?", "what ", "how ", "why ", "felt", "realized", "tension", "revealed", "deeper", "instead", "actually", "turned out", "became clear", "surfaced", "friction", "lesson", "unclear", "question", "looked like", "kept exposing", "kept returning"}
	for _, t := range tokens {
		if strings.Contains(low, t) {
			return true
		}
	}
	return len([]rune(s)) >= 120
}

func storyMeaningHasTakeaway(s string) bool {
	s = strings.TrimSpace(s)
	if len([]rune(s)) < 32 {
		return false
	}
	low := strings.ToLower(s)
	tokens := []string{"matter", "direction", "promise", "toward", "forward", "bigger", "worth", "meaning", "takeaway", "carry", "push", "felt", "read", "through-line", "why ", "progress", "closer", "aim", "goal"}
	for _, t := range tokens {
		if strings.Contains(low, t) {
			return true
		}
	}
	return len([]rune(s)) >= 120
}

func topProjectsReferenceRealRepos(projects []finalTopProject, known []string) bool {
	set := make(map[string]struct{}, len(known))
	for _, k := range known {
		set[strings.TrimSpace(k)] = struct{}{}
	}
	for _, p := range projects {
		r := strings.TrimSpace(p.Repo)
		if r == "" {
			continue
		}
		if _, ok := set[r]; !ok {
			return false
		}
	}
	return true
}

// countOpeningUnits counts readable “units” in an opening: sentence-ending punctuation,
// paragraph/line breaks, or semicolon-separated clauses. Models often omit final periods.
func countOpeningUnits(s string) int {
	s = strings.TrimSpace(s)
	if s == "" {
		return 0
	}
	a := countSentences(s)
	b := countBreakDelimitedClauses(s)
	if a > b {
		return a
	}
	return b
}

func countBreakDelimitedClauses(s string) int {
	s = strings.ReplaceAll(strings.ReplaceAll(s, "\r\n", "\n"), "\r", "\n")
	var parts []string
	if strings.Contains(s, "\n\n") {
		for _, p := range strings.Split(s, "\n\n") {
			if t := strings.TrimSpace(p); t != "" {
				parts = append(parts, t)
			}
		}
	} else {
		lines := strings.Split(s, "\n")
		nonEmpty := make([]string, 0, len(lines))
		for _, ln := range lines {
			if t := strings.TrimSpace(ln); t != "" {
				nonEmpty = append(nonEmpty, t)
			}
		}
		if len(nonEmpty) >= 2 {
			parts = nonEmpty
		} else if strings.Contains(s, ";") {
			for _, p := range strings.Split(s, ";") {
				if t := strings.TrimSpace(p); t != "" {
					parts = append(parts, t)
				}
			}
		}
	}
	if len(parts) < 2 {
		return 0
	}
	n := 0
	for _, p := range parts {
		if len(p) >= 15 && hasLetter(p) {
			n++
		}
	}
	return n
}

func countSentences(s string) int {
	s = strings.TrimSpace(s)
	if s == "" {
		return 0
	}
	n := 0
	buf := strings.Builder{}
	for _, r := range s {
		buf.WriteRune(r)
		if r == '.' || r == '?' || r == '!' {
			frag := strings.TrimSpace(buf.String())
			buf.Reset()
			if len(frag) >= 12 && hasLetter(frag) {
				n++
			}
		}
	}
	tail := strings.TrimSpace(buf.String())
	if len(tail) >= 12 && hasLetter(tail) {
		n++
	}
	return n
}

func hasLetter(s string) bool {
	for _, r := range s {
		if unicode.IsLetter(r) {
			return true
		}
	}
	return false
}

func isGenericTitle(title string) bool {
	if titleLooksDateBasedJournal(title) {
		return true
	}
	for _, p := range genericTitlePatterns {
		if strings.Contains(title, p) {
			return true
		}
	}
	if strings.Contains(title, "chapter of ") {
		rest := strings.TrimSpace(strings.TrimPrefix(title, "chapter of "))
		if rest == "" || strings.Contains(rest, "reflection") || strings.Contains(rest, "growth") {
			return true
		}
	}
	if len(strings.Fields(title)) <= 3 && (strings.Contains(title, "progress") || strings.Contains(title, "growth") || strings.Contains(title, "journey")) {
		return true
	}
	if strings.Contains(title, "engineering journal:") {
		return true
	}
	return false
}

func titleLooksDateBasedJournal(title string) bool {
	if !strings.Contains(title, "journal") {
		return false
	}
	hasDigit := false
	for _, r := range title {
		if r >= '0' && r <= '9' {
			hasDigit = true
			break
		}
	}
	if !hasDigit {
		return false
	}
	return strings.Contains(title, " to ") || strings.Contains(title, "–") || strings.Contains(title, " - ")
}

// openingRelaxedOK is true when the opening mentions a known repo, concrete work signals, a listed theme, or a synthesis phrase.
func openingRelaxedOK(opening string, knownRepos []string, hints StoryQualityHints) bool {
	if openingConcreteRefCount(opening, knownRepos) >= 1 {
		return true
	}
	low := strings.ToLower(opening)
	for _, t := range hints.Themes {
		t = strings.TrimSpace(t)
		if len(t) < 3 {
			continue
		}
		if strings.Contains(low, strings.ToLower(t)) {
			return true
		}
	}
	return openingUsesSynthesisPhrase(opening, hints.PeriodSummary)
}

func openingUsesSynthesisPhrase(opening, periodSummary string) bool {
	periodSummary = strings.TrimSpace(periodSummary)
	if len(periodSummary) < 25 {
		return false
	}
	low := strings.ToLower(opening)
	for _, frag := range synthesisPhrasesForMatch(periodSummary) {
		if len(frag) >= 12 && strings.Contains(low, frag) {
			return true
		}
	}
	return false
}

func synthesisPhrasesForMatch(periodSummary string) []string {
	var out []string
	for _, part := range strings.FieldsFunc(periodSummary, func(r rune) bool {
		return r == '.' || r == ';' || r == '\n'
	}) {
		part = strings.TrimSpace(part)
		if len(part) < 25 || len(part) > 180 {
			continue
		}
		out = append(out, strings.ToLower(part))
	}
	if len(out) == 0 && len(periodSummary) >= 25 {
		s := strings.ToLower(periodSummary)
		if len(s) > 160 {
			s = s[:160]
		}
		out = append(out, s)
	}
	return out
}

// patchOpeningIfThin appends sentences when the model returned too few opening units for quality gates.
func patchOpeningIfThin(opening string, stage2 crossRepoSynthesis, prepared preparedInput, activityTotal int) string {
	minUnits := 2
	if activityTotal >= 8 {
		minUnits = 3
	}
	opening = strings.TrimSpace(opening)
	if opening == "" {
		return opening
	}
	if countOpeningUnits(opening) >= minUnits {
		return opening
	}

	appendOneDistinct := func(base string, candidates ...string) string {
		for _, c := range candidates {
			if strings.TrimSpace(c) == "" {
				continue
			}
			next := appendSentenceIfNotSimilar(base, c, narrativeDupCharSimilarityThreshold)
			if next != base {
				return next
			}
		}
		return base
	}

	topRepo := ""
	if len(prepared.TopRepositories) > 0 {
		topRepo = strings.TrimSpace(prepared.TopRepositories[0].Repo)
	}

	ps := strings.TrimSpace(stage2.PeriodSummary)
	var secondCandidates []string
	if len(ps) >= 40 {
		if s := firstSentenceLikeForPatch(ps); s != "" {
			secondCandidates = append(secondCandidates, s)
		}
	}
	if len(stage2.DominantThemes) > 0 {
		tag := strings.TrimSpace(stage2.DominantThemes[0])
		if len(tag) >= 3 {
			if topRepo != "" {
				secondCandidates = append(secondCandidates, "The stretch especially threaded through "+tag+" around "+topRepo+".")
			} else {
				secondCandidates = append(secondCandidates, "The stretch especially threaded through "+tag+" and nearby implementation work.")
			}
		}
	}
	if topRepo != "" {
		secondCandidates = append(secondCandidates, "Most visible momentum concentrated in "+topRepo+", where changes stacked day to day.")
	}
	opening = appendOneDistinct(opening, secondCandidates...)

	if countOpeningUnits(opening) >= minUnits {
		return opening
	}

	var thirdCandidates []string
	if len(stage2.DominantThemes) > 1 {
		tag := strings.TrimSpace(stage2.DominantThemes[1])
		if len(tag) >= 3 {
			thirdCandidates = append(thirdCandidates, "Alongside that, "+tag+" kept appearing in reviews and small follow-on fixes.")
		}
	}
	if topRepo != "" {
		thirdCandidates = append(thirdCandidates, "The thread keeps returning to "+topRepo+" as where tradeoffs became concrete.")
	}
	thirdCandidates = append(thirdCandidates, "Taken together, the GitHub trail reads as one coherent push rather than scattered noise.")
	opening = appendOneDistinct(opening, thirdCandidates...)
	return opening
}

func firstSentenceLikeForPatch(s string) string {
	s = strings.TrimSpace(s)
	if len(s) < 40 {
		return ""
	}
	if dot := strings.Index(s, "."); dot > 50 && dot < 280 {
		return strings.TrimSpace(s[:dot+1])
	}
	if len(s) > 220 {
		return truncateRunes(s, 220) + "."
	}
	return s
}

func openingConcreteRefCount(opening string, knownRepos []string) int {
	low := strings.ToLower(opening)
	n := 0
	seen := map[string]struct{}{}
	for _, r := range knownRepos {
		r = strings.TrimSpace(r)
		if r == "" {
			continue
		}
		rl := strings.ToLower(r)
		if _, ok := seen[rl]; ok {
			continue
		}
		if strings.Contains(low, rl) {
			seen[rl] = struct{}{}
			n++
		}
	}
	if openingHasConcreteWorkSignals(opening) {
		n++
	}
	return n
}

func openingHasConcreteWorkSignals(s string) bool {
	low := strings.ToLower(s)
	if strings.Contains(low, "feat:") || strings.Contains(low, "fix:") || strings.Contains(low, "refactor:") ||
		strings.Contains(low, "docs:") || strings.Contains(low, "test:") || strings.Contains(low, "chore:") {
		return true
	}
	if strings.Contains(low, "pull request") || strings.Contains(low, "github.com") {
		return true
	}
	for i := 1; i < len(s)-1; i++ {
		if s[i] != '/' {
			continue
		}
		if unicode.IsLetter(rune(s[i-1])) && unicode.IsLetter(rune(s[i+1])) {
			return true
		}
	}
	return false
}

func openingHasConcreteWorkArea(s string) bool {
	low := strings.ToLower(s)
	workAreas := []string{
		"github integration",
		"github",
		"local ai",
		"ollama",
		"setup",
		"onboarding",
		"ui",
		"repository",
		"repo",
		"commit",
		"commits",
		"pull request",
		"issue",
		"generation",
		"diagnostics",
		"prompt",
		"validation",
		"parser",
		"schema",
		"api",
		"integration",
		"pipeline",
		"story",
	}
	for _, area := range workAreas {
		if strings.Contains(low, area) {
			return true
		}
	}
	return false
}

func joinDraftText(d finalStoryDraft) string {
	var b strings.Builder
	write := func(s string) {
		if strings.TrimSpace(s) != "" {
			b.WriteString(s)
			b.WriteByte(' ')
		}
	}
	write(d.Title)
	write(d.Subtitle)
	write(d.Summary)
	write(d.NarrativeSummary)
	write(d.StoryHook)
	write(d.StoryReflection)
	write(d.StoryMeaning)
	write(d.Opening)
	for _, p := range d.TopProjects {
		write(p.Summary)
		write(p.WhyItMatters)
		for _, t := range p.Themes {
			write(t)
		}
	}
	for _, s := range d.KeyMoments {
		write(s)
	}
	for _, s := range d.ProblemsSolved {
		write(s)
	}
	for _, s := range d.FrictionPoints {
		write(s)
	}
	for _, s := range d.Learnings {
		write(s)
	}
	for _, s := range d.PerformanceReviewNotes {
		write(s)
	}
	for _, s := range d.NextChapter {
		write(s)
	}
	return b.String()
}

func sectionTooThin(items []string, activityTotal int) bool {
	if len(items) == 0 {
		return activityTotal >= 8
	}
	if activityTotal < 8 {
		return false
	}
	if len(items) < 2 {
		return true
	}
	return false
}

func oneLinerMajority(items []string) bool {
	if len(items) < 4 {
		return false
	}
	short := 0
	for _, s := range items {
		if len(strings.TrimSpace(s)) < 40 {
			short++
		}
	}
	return short*2 > len(items)
}

// oneLinerMajoritySparse flags problems/learnings when several items are extremely short (but is lenient for 2-item sections).
func oneLinerMajoritySparse(items []string) bool {
	if len(items) < 3 {
		return false
	}
	short := 0
	for _, s := range items {
		if len(strings.TrimSpace(s)) < 28 {
			short++
		}
	}
	return short*2 > len(items)
}
