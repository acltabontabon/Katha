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
	reasonStoryExecutionConcrete  = "storyExecution must describe concrete engineering moves grounded in evidence (not a generic recap)"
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

// reasonsAreOnlyStoryReflectionInsightReasons is true when validation only complains about storyReflection insight.
func reasonsAreOnlyStoryReflectionInsightReasons(reasons []string) bool {
	if len(reasons) == 0 {
		return false
	}
	for _, r := range reasons {
		if r != reasonStoryReflectionInsight {
			return false
		}
	}
	return true
}

// reasonsAreOnlyStoryMeaningTakeawayReasons is true when validation only complains about storyMeaning takeaway.
func reasonsAreOnlyStoryMeaningTakeawayReasons(reasons []string) bool {
	if len(reasons) == 0 {
		return false
	}
	for _, r := range reasons {
		if r != reasonStoryMeaningTakeaway {
			return false
		}
	}
	return true
}

// reasonsAreOnlyReflectionOrMeaningFailures is true when every failure is reflection insight and/or meaning takeaway only.
func reasonsAreOnlyReflectionOrMeaningFailures(reasons []string) bool {
	if len(reasons) == 0 {
		return false
	}
	for _, r := range reasons {
		if r != reasonStoryReflectionInsight && r != reasonStoryMeaningTakeaway {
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
	"significant work",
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

// StoryQualityHints carries Stage 2 text and evidence caps for context-aware validation.
type StoryQualityHints struct {
	PeriodSummary   string
	Themes          []string
	RepoCount       int // repositories with evidence this range; 0 means use len(knownRepos) in validator
	SelectedCommits int
	PRCount         int
	IssueCount      int
	// ShortNote is true when Stage 2 narrativePlan.storyType is short_note (including server clamp).
	ShortNote bool
}

// MinTopProjectsRequired is the minimum topProjects entries for this activity level and repo count.
func MinTopProjectsRequired(activityTotal, availableRepoCount int) int {
	if availableRepoCount <= 0 {
		return 0
	}
	desired := 1
	if activityTotal >= 8 {
		desired = 2
	}
	return min(availableRepoCount, desired)
}

func effectiveRepoCount(hints StoryQualityHints, knownReposLen int) int {
	if hints.RepoCount > 0 {
		return hints.RepoCount
	}
	return knownReposLen
}

func minKeyMomentsRequired(activityTotal int, hints StoryQualityHints, knownReposLen int) int {
	if activityTotal < 8 {
		return 0
	}
	if effectiveRepoCount(hints, knownReposLen) == 1 && hints.SelectedCommits > 0 && hints.SelectedCommits < 22 {
		return 1
	}
	return 2
}

func problemsSolvedInsufficient(draft finalStoryDraft, activityTotal int, hints StoryQualityHints, knownReposLen int) bool {
	if tinyActivityWindow(activityTotal, hints) {
		return false
	}
	if activityTotal < 8 {
		return false
	}
	minItems := 2
	if effectiveRepoCount(hints, knownReposLen) == 1 {
		minItems = 1
	}
	if len(draft.ProblemsSolved) < minItems {
		return true
	}
	if len(draft.ProblemsSolved) < 2 {
		return false
	}
	return sectionTooThin(draft.ProblemsSolved, activityTotal)
}

func learningsInsufficient(draft finalStoryDraft, activityTotal int, hints StoryQualityHints, knownReposLen int) bool {
	if tinyActivityWindow(activityTotal, hints) {
		return false
	}
	if activityTotal < 8 {
		return false
	}
	minItems := 2
	if effectiveRepoCount(hints, knownReposLen) == 1 && hints.SelectedCommits > 0 && hints.SelectedCommits < 22 {
		minItems = 1
	}
	if len(draft.Learnings) < minItems {
		return true
	}
	if len(draft.Learnings) < 2 {
		return false
	}
	return sectionTooThin(draft.Learnings, activityTotal)
}

func tinyActivityWindow(activityTotal int, hints StoryQualityHints) bool {
	if activityTotal <= 2 {
		return true
	}
	if hints.SelectedCommits > 0 && hints.SelectedCommits <= 2 {
		return true
	}
	if hints.RepoCount > 0 && hints.RepoCount <= 1 && hints.SelectedCommits > 0 && hints.SelectedCommits <= 3 {
		return true
	}
	return false
}

func minNextChapterRequired(activityTotal int, hints StoryQualityHints, knownReposLen int) int {
	if activityTotal < 8 {
		return 0
	}
	if effectiveRepoCount(hints, knownReposLen) == 1 {
		return 1
	}
	return 2
}

func validateStoryQuality(draft finalStoryDraft, activityTotal int, knownRepos []string, hints StoryQualityHints) []string {
	var reasons []string
	opening := strings.TrimSpace(draft.Opening)
	minOpening := 2
	if activityTotal >= 8 {
		minOpening = 3
	}
	if tinyActivityWindow(activityTotal, hints) || hints.ShortNote {
		minOpening = 1
	}
	if hints.ShortNote && storyBeatsCompleteShortNote(&draft) {
		h := strings.TrimSpace(draft.StoryHook)
		if !storyHookConcrete(h, knownRepos, hints) {
			reasons = append(reasons, reasonStoryHookConcrete)
		}
		if narrativeFieldHasConsecutiveNearDuplicates(h) {
			reasons = append(reasons, reasonOpeningConsecutiveDup)
		}
		if countOpeningUnits(opening) < minOpening {
			reasons = append(reasons, fmt.Sprintf("short_note body must read as at least %d sentence unit(s) with concrete work", minOpening))
		}
		if countOpeningUnits(opening) >= minOpening && !openingRelaxedOK(opening, knownRepos, hints) {
			reasons = append(reasons, "intro should mention at least one known repository or listed theme")
		}
	} else if storyBeatsCompleteFull(&draft) {
		h := strings.TrimSpace(draft.StoryHook)
		e := strings.TrimSpace(draft.StoryExecution)
		r := strings.TrimSpace(draft.StoryReflection)
		m := strings.TrimSpace(draft.StoryMeaning)
		if !storyHookConcrete(h, knownRepos, hints) {
			reasons = append(reasons, reasonStoryHookConcrete)
		}
		if !storyExecutionGrounded(e, knownRepos, hints) {
			reasons = append(reasons, reasonStoryExecutionConcrete)
		}
		if !storyReflectionHasInsight(r) {
			reasons = append(reasons, reasonStoryReflectionInsight)
		}
		if !storyMeaningHasTakeaway(m) {
			reasons = append(reasons, reasonStoryMeaningTakeaway)
		}
		th := narrativeBeatOverlapThreshold
		if narrativeBeatsTooSimilar(h, e, th) || narrativeBeatsTooSimilar(e, r, th) ||
			narrativeBeatsTooSimilar(h, r, th) || narrativeBeatsTooSimilar(r, m, th) ||
			narrativeBeatsTooSimilar(h, m, th) || narrativeBeatsTooSimilar(e, m, th) {
			reasons = append(reasons, reasonStoryBeatOverlap)
		}
		if narrativeFieldHasConsecutiveNearDuplicates(h) || narrativeFieldHasConsecutiveNearDuplicates(e) ||
			narrativeFieldHasConsecutiveNearDuplicates(r) || narrativeFieldHasConsecutiveNearDuplicates(m) {
			reasons = append(reasons, reasonOpeningConsecutiveDup)
		}
		if countOpeningUnits(opening) < minOpening {
			reasons = append(reasons, fmt.Sprintf("composed intro must read as at least %d sentence units with concrete work", minOpening))
		}
		if countOpeningUnits(opening) >= minOpening && !openingRelaxedOK(opening, knownRepos, hints) {
			reasons = append(reasons, "intro should mention at least one known repository or listed theme")
		}
		// Extra keyword heuristics only when the intro is not already grounded via repo, theme, or synthesis (openingRelaxedOK).
		if countOpeningUnits(opening) >= minOpening && activityTotal >= 8 &&
			!openingHasConcreteWorkArea(opening) &&
			!openingRelaxedOK(opening, knownRepos, hints) {
			reasons = append(reasons, "intro should mention at least one concrete work area")
		}
		reasons = append(reasons, validateStoryNarrativePacing(draft)...)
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
		if countOpeningUnits(opening) >= minOpening && activityTotal >= 8 &&
			!openingHasConcreteWorkArea(opening) &&
			!openingRelaxedOK(opening, knownRepos, hints) {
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
	if minKM := minKeyMomentsRequired(activityTotal, hints, len(knownRepos)); !tinyActivityWindow(activityTotal, hints) && !hints.ShortNote && minKM > 0 && len(draft.KeyMoments) < minKM {
		reasons = append(reasons, fmt.Sprintf("keyMoments must have at least %d substantive highlights for the amount of activity (see evidence scope)", minKM))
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
	if !tinyActivityWindow(activityTotal, hints) && !hints.ShortNote && activityTotal >= 8 && len(draft.PerformanceReviewNotes) < 1 {
		reasons = append(reasons, "need at least one note-for-later line for the amount of activity")
	}
	if !hints.ShortNote && sectionTooThin(draft.KeyMoments, activityTotal) {
		reasons = append(reasons, "keyMoments are too thin or too few for the amount of activity")
	}
	if !hints.ShortNote && problemsSolvedInsufficient(draft, activityTotal, hints, len(knownRepos)) {
		reasons = append(reasons, "problemsSolved are too thin or too few")
	}
	if !hints.ShortNote && learningsInsufficient(draft, activityTotal, hints, len(knownRepos)) {
		reasons = append(reasons, "learnings are too thin or too few")
	}
	if !hints.ShortNote && (oneLinerMajority(draft.KeyMoments) || oneLinerMajoritySparse(draft.ProblemsSolved) || oneLinerMajoritySparse(draft.Learnings)) {
		reasons = append(reasons, "too many one-line bullets in key sections")
	}
	if minN := minNextChapterRequired(activityTotal, hints, len(knownRepos)); !hints.ShortNote && minN > 0 && len(draft.NextChapter) < minN {
		reasons = append(reasons, fmt.Sprintf("need at least %d next chapter item(s) for the amount of activity", minN))
	}
	rc := effectiveRepoCount(hints, len(knownRepos))
	if minTP := MinTopProjectsRequired(activityTotal, rc); !hints.ShortNote && activityTotal >= 8 && rc > 0 && len(draft.TopProjects) < minTP {
		if rc == 1 {
			reasons = append(reasons, fmt.Sprintf("topProjects must include the active repository for this range (need at least %d)", minTP))
		} else {
			reasons = append(reasons, fmt.Sprintf("topProjects must include at least %d of the %d active repositories for this range", minTP, rc))
		}
	}
	if len(knownRepos) > 0 && len(draft.TopProjects) > 0 && !topProjectsReferenceRealRepos(draft.TopProjects, knownRepos) {
		reasons = append(reasons, "topProjects must reference real repositories from the evidence")
	}
	ns := strings.TrimSpace(draft.NarrativeSummary)
	if !storyBeatsCompleteFull(&draft) && !storyBeatsCompleteShortNote(&draft) {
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
	if !tinyActivityWindow(activityTotal, hints) && activityTotal >= 8 {
		if ListHasStringNearDuplicates(draft.KeyMoments) {
			reasons = append(reasons, "keyMoments contains duplicate or near-duplicate items")
		}
		if ListHasStringNearDuplicates(draft.ProblemsSolved) {
			reasons = append(reasons, "problemsSolved contains duplicate or near-duplicate items")
		}
		if ListHasStringNearDuplicates(draft.Learnings) {
			reasons = append(reasons, "learnings contains duplicate or near-duplicate items")
		}
		if ListHasStringNearDuplicates(draft.NextChapter) {
			reasons = append(reasons, "nextChapter contains duplicate or near-duplicate items")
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

// storyExecutionGrounded is looser than storyHookConcrete: execution may focus on verbs and moves
// without repeating the repo line from storyHook, as long as it reads as concrete engineering work.
func storyExecutionGrounded(exec string, knownRepos []string, hints StoryQualityHints) bool {
	exec = strings.TrimSpace(exec)
	if exec == "" || len([]rune(exec)) < 28 {
		return false
	}
	if storyHookConcrete(exec, knownRepos, hints) {
		return true
	}
	if openingHasConcreteWorkSignals(exec) || openingHasConcreteWorkArea(exec) {
		return true
	}
	low := strings.ToLower(exec)
	verbs := []string{
		"shipped", "landed", "merged", "fixed", "added", "removed", "split", "migrated",
		"tightened", "replaced", "instrumented", "hardened", "wired", "cut", "reduced",
		"improved", "implemented", "introduced", "extracted", "renamed", "refactored",
		"rolled out", "debugged", "traced", "logged", "tested", "optimized", "tuned", "patched",
		"built", "drafted", "scoped", "gated", "guarded", "validated", "typed",
	}
	for _, v := range verbs {
		if strings.Contains(low, v) {
			return true
		}
	}
	return openingRelaxedOK(exec, knownRepos, hints)
}

func splitOpeningParagraphs(opening string) []string {
	opening = strings.TrimSpace(strings.ReplaceAll(strings.ReplaceAll(opening, "\r\n", "\n"), "\r", "\n"))
	if opening == "" {
		return nil
	}
	chunks := strings.Split(opening, "\n\n")
	out := make([]string, 0, len(chunks))
	for _, c := range chunks {
		c = strings.TrimSpace(c)
		if c != "" {
			out = append(out, c)
		}
	}
	return out
}

// validateStoryNarrativePacing enforces paragraph breaks, sentence caps, length, and adjacent-paragraph distinctness.
func validateStoryNarrativePacing(draft finalStoryDraft) []string {
	var reasons []string
	if storyBeatsCompleteShortNote(&draft) || !storyBeatsCompleteFull(&draft) {
		return reasons
	}
	opening := strings.TrimSpace(draft.Opening)
	if strings.Count(opening, "\n\n") < 3 {
		reasons = append(reasons, "composed intro must join storyHook, storyExecution, storyReflection, and storyMeaning with blank lines between each paragraph")
		return reasons
	}
	paras := splitOpeningParagraphs(opening)
	if len(paras) != 4 {
		reasons = append(reasons, fmt.Sprintf("composed intro must have exactly four story paragraphs separated by blank lines (found %d)", len(paras)))
		return reasons
	}
	const storySentenceHardFailWords = 46
	const maxSentencesPerStoryParagraph = 3
	const paragraphIdeaOverlap = 0.58
	for i, p := range paras {
		ns := countSentences(p)
		if ns > maxSentencesPerStoryParagraph {
			reasons = append(reasons, fmt.Sprintf("story paragraph %d must have at most %d sentences (found %d)", i+1, maxSentencesPerStoryParagraph, ns))
		}
		if ns < 1 {
			reasons = append(reasons, fmt.Sprintf("story paragraph %d is empty or not readable as sentences", i+1))
		}
		for _, sent := range splitSentencesForDedupe(p) {
			if len(strings.Fields(sent)) > storySentenceHardFailWords {
				reasons = append(reasons, fmt.Sprintf("story paragraph %d still contains a sentence over %d words after automatic repair; shorten manually", i+1, storySentenceHardFailWords))
				break
			}
		}
	}
	for i := 0; i < len(paras)-1; i++ {
		if narrativeBeatsTooSimilar(paras[i], paras[i+1], paragraphIdeaOverlap) {
			reasons = append(reasons, fmt.Sprintf("story paragraphs %d and %d repeat the same idea; advance the narrative phase instead of restating", i+1, i+2))
		}
	}
	return reasons
}

func storyReflectionHasInsight(s string) bool {
	s = strings.TrimSpace(s)
	if len([]rune(s)) < 28 {
		return false
	}
	low := strings.ToLower(s)
	tokens := []string{
		"?", "what ", "how ", "why ", "felt", "realized", "tension", "revealed", "deeper", "instead", "actually",
		"turned out", "became clear", "surfaced", "surfacing", "friction", "lesson", "unclear", "question",
		"looked like", "kept exposing", "kept returning", "stepping back", "tradeoff", "trade-off", "tradeoffs",
		"emerged", "pattern", "signal", "noise", "surprising", "underneath", "wonder", "uncertainty", "pressure",
		"risk ", "reframed", "shifted", "implication", "mismatch", "gap ", "cost ", "awkward", "fragile",
		"judgment", "hesitat", "collided", "conflicted", "contradict", "paradox", "irony",
	}
	for _, t := range tokens {
		if strings.Contains(low, t) {
			return true
		}
	}
	return len([]rune(s)) >= 110
}

func storyMeaningHasTakeaway(s string) bool {
	s = strings.TrimSpace(s)
	if len([]rune(s)) < 32 {
		return false
	}
	low := strings.ToLower(s)
	tokens := []string{
		"matter", "direction", "promise", "toward", "forward", "bigger", "worth", "meaning",
		"takeaway", "carry", "push", "felt", "read", "through-line", "why ", "progress", "closer",
		"aim", "goal", "next", "lesson", "learned", "intent", "ongoing", "prioritize", "guide",
		"sustain", "from here", "from now", "going forward", "hold", "remains", "stays", "plan ",
		"invest ", "double down", "anchor", "anchors", "cultivate", "shield", "defend",
	}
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
	write(d.StoryExecution)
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

const storySentenceSplitSoftWords = 35

// RepairStoryBeatLongSentences splits long clauses at safe boundaries so pacing validation can stay lenient.
func RepairStoryBeatLongSentences(d *finalStoryDraft) {
	if d == nil {
		return
	}
	if storyBeatsCompleteShortNote(d) {
		d.StoryHook = repairTextLongSentences(d.StoryHook)
		return
	}
	if !storyBeatsCompleteFull(d) {
		return
	}
	d.StoryHook = repairTextLongSentences(d.StoryHook)
	d.StoryExecution = repairTextLongSentences(d.StoryExecution)
	d.StoryReflection = repairTextLongSentences(d.StoryReflection)
	d.StoryMeaning = repairTextLongSentences(d.StoryMeaning)
}

func repairTextLongSentences(s string) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return s
	}
	for iter := 0; iter < 12; iter++ {
		sents := splitSentencesForDedupe(s)
		changed := false
		for i := range sents {
			if len(strings.Fields(sents[i])) <= storySentenceSplitSoftWords {
				continue
			}
			newS := splitLongClauseAtBreak(sents[i], storySentenceSplitSoftWords)
			if newS != sents[i] {
				sents[i] = newS
				changed = true
				break
			}
		}
		if !changed {
			break
		}
		s = strings.Join(sents, " ")
	}
	return strings.TrimSpace(s)
}

func splitLongClauseAtBreak(s string, targetMaxWords int) string {
	if len(strings.Fields(s)) <= targetMaxWords {
		return s
	}
	seps := []string{", ", "; ", " — ", " – "}
	for _, sep := range seps {
		if out := trySplitAtSeparator(s, sep, targetMaxWords); out != s {
			return out
		}
	}
	return s
}

func trySplitAtSeparator(s, sep string, targetMaxWords int) string {
	if len(strings.Fields(s)) <= targetMaxWords {
		return s
	}
	var idxs []int
	start := 0
	for start < len(s) {
		j := strings.Index(s[start:], sep)
		if j < 0 {
			break
		}
		idxs = append(idxs, start+j)
		start += j + len(sep)
	}
	if len(idxs) == 0 {
		return s
	}
	bestPos := -1
	bestScore := 1 << 30
	for _, pos := range idxs {
		left := strings.TrimSpace(s[:pos])
		right := strings.TrimSpace(s[pos+len(sep):])
		nL, nR := len(strings.Fields(left)), len(strings.Fields(right))
		if nL < 5 || nR < 5 {
			continue
		}
		score := max(nL, nR)
		if score < bestScore {
			bestScore = score
			bestPos = pos
		}
	}
	if bestPos < 0 {
		return s
	}
	left := strings.TrimSpace(s[:bestPos])
	right := strings.TrimSpace(s[bestPos+len(sep):])
	right = capitalizeFirstRuneSentence(right)
	rr := []rune(left)
	if len(rr) > 0 {
		last := rr[len(rr)-1]
		if last != '.' && last != '?' && last != '!' {
			left += "."
		}
	}
	return left + " " + right
}

func capitalizeFirstRuneSentence(s string) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return s
	}
	r := []rune(s)
	for i, ch := range r {
		if unicode.IsLetter(ch) {
			r[i] = unicode.ToUpper(ch)
			break
		}
	}
	return string(r)
}

// prependValidationFailureContext adds an evidence-aware summary before raw validator lines (Stage 3 UX).
func prependValidationFailureContext(reasons []string, prepared preparedInput, knownRepos []string) []string {
	if len(reasons) == 0 {
		return reasons
	}
	var b strings.Builder
	fmt.Fprintf(&b, "Evidence this range: %d activities (%d commits, %d PRs, %d issues), %d repositories with signals",
		prepared.ActivitySummary.Total,
		prepared.ActivitySummary.Commits,
		prepared.ActivitySummary.PRs,
		prepared.ActivitySummary.Issues,
		len(knownRepos))
	if len(knownRepos) > 0 {
		b.WriteString(": ")
		b.WriteString(strings.Join(knownRepos, ", "))
	}
	b.WriteString(". ")
	if len(knownRepos) == 1 {
		b.WriteString("Only one repository had activity in this range, so Katha focused the chapter there. ")
	}
	b.WriteString("Katha applied automatic repair (sentence splits where safe, problemsSolved backfill from commits, grounded-phrase scrub). Remaining validation issues below.")
	out := []string{b.String()}
	return append(out, reasons...)
}

// scrubBannedPhrasesFromString rewrites stock phrases small models repeat verbatim so validation
// can stay strict without failing grounded multi-repo prose.
func scrubBannedPhrasesFromString(s string, repoCount int) string {
	if s == "" {
		return s
	}
	low := strings.ToLower(s)
	const needle = "across multiple projects"
	var repl string
	if repoCount <= 1 {
		repl = "in the dominant repository from the evidence"
	} else {
		repl = "across the active repositories in this range"
	}
	for strings.Contains(low, needle) {
		i := strings.Index(low, needle)
		if i < 0 {
			break
		}
		end := i + len(needle)
		s = s[:i] + repl + s[end:]
		low = strings.ToLower(s)
	}
	if repoCount <= 1 {
		low = strings.ToLower(s)
		for strings.Contains(low, "cross-repo") {
			s = strings.ReplaceAll(s, "cross-repo", "in-repo")
			s = strings.ReplaceAll(s, "Cross-repo", "In-repo")
			s = strings.ReplaceAll(s, "Cross-Repo", "In-repo")
			low = strings.ToLower(s)
		}
		const several = "several repositories"
		for strings.Contains(low, several) {
			s = strings.ReplaceAll(s, "several repositories", "this repository")
			s = strings.ReplaceAll(s, "Several repositories", "This repository")
			low = strings.ToLower(s)
		}
	}
	return s
}

// scrubDraftBannedPhrases applies scrubBannedPhrasesFromString to every field scanned for banned phrases.
func scrubDraftBannedPhrases(d *finalStoryDraft, repoCount int) {
	if d == nil {
		return
	}
	d.Title = scrubBannedPhrasesFromString(d.Title, repoCount)
	d.Subtitle = scrubBannedPhrasesFromString(d.Subtitle, repoCount)
	d.Summary = scrubBannedPhrasesFromString(d.Summary, repoCount)
	d.NarrativeSummary = scrubBannedPhrasesFromString(d.NarrativeSummary, repoCount)
	d.Opening = scrubBannedPhrasesFromString(d.Opening, repoCount)
	d.StoryHook = scrubBannedPhrasesFromString(d.StoryHook, repoCount)
	d.StoryExecution = scrubBannedPhrasesFromString(d.StoryExecution, repoCount)
	d.StoryReflection = scrubBannedPhrasesFromString(d.StoryReflection, repoCount)
	d.StoryMeaning = scrubBannedPhrasesFromString(d.StoryMeaning, repoCount)
	for i := range d.TopProjects {
		d.TopProjects[i].Summary = scrubBannedPhrasesFromString(d.TopProjects[i].Summary, repoCount)
		d.TopProjects[i].WhyItMatters = scrubBannedPhrasesFromString(d.TopProjects[i].WhyItMatters, repoCount)
		for j := range d.TopProjects[i].Themes {
			d.TopProjects[i].Themes[j] = scrubBannedPhrasesFromString(d.TopProjects[i].Themes[j], repoCount)
		}
	}
	for i := range d.KeyMoments {
		d.KeyMoments[i] = scrubBannedPhrasesFromString(d.KeyMoments[i], repoCount)
	}
	for i := range d.ProblemsSolved {
		d.ProblemsSolved[i] = scrubBannedPhrasesFromString(d.ProblemsSolved[i], repoCount)
	}
	for i := range d.FrictionPoints {
		d.FrictionPoints[i] = scrubBannedPhrasesFromString(d.FrictionPoints[i], repoCount)
	}
	for i := range d.Learnings {
		d.Learnings[i] = scrubBannedPhrasesFromString(d.Learnings[i], repoCount)
	}
	for i := range d.PerformanceReviewNotes {
		d.PerformanceReviewNotes[i] = scrubBannedPhrasesFromString(d.PerformanceReviewNotes[i], repoCount)
	}
	for i := range d.NextChapter {
		d.NextChapter[i] = scrubBannedPhrasesFromString(d.NextChapter[i], repoCount)
	}
	for i := range d.Themes {
		d.Themes[i] = scrubBannedPhrasesFromString(d.Themes[i], repoCount)
	}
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
