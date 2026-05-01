package pipeline

import (
	"fmt"
	"strings"
	"unicode"
)

const (
	chapterTitleMaxRunes     = 70
	chapterTitleMaxWordsAbs  = 12
	chapterTitleMaxWordsPref = 9
)

var bannedChapterTitleSubstrings = []string{
	"engineering chapter",
	"foundational setup",
	"chapter with",
	"jira",
	"sprint report",
	"project evolution",
	"growth and progress",
	"base workflow",
	"base benchmark",
}

// chapterTitleHardRuleFailures returns human-readable repair hints (each starts with "title: ").
func chapterTitleHardRuleFailures(title string, recent []string) []string {
	t := strings.TrimSpace(title)
	if t == "" {
		return nil
	}
	var out []string
	low := strings.ToLower(t)
	if strings.Contains(t, "|") {
		out = append(out, "title: must not use pipe separators in chapter titles")
	}
	if strings.Contains(t, " / ") || strings.HasPrefix(t, "/") {
		out = append(out, "title: must not use slash-separated combined titles")
	}
	runes := len([]rune(t))
	if runes > chapterTitleMaxRunes {
		out = append(out, fmt.Sprintf("title: chapter title exceeds %d characters", chapterTitleMaxRunes))
	}
	wc := len(strings.Fields(t))
	if wc > chapterTitleMaxWordsAbs {
		out = append(out, fmt.Sprintf("title: chapter title exceeds %d words", chapterTitleMaxWordsAbs))
	} else if wc > chapterTitleMaxWordsPref {
		out = append(out, fmt.Sprintf("title: chapter title should be at most %d words (preferred)", chapterTitleMaxWordsPref))
	}
	if strings.Count(t, ",") >= 3 {
		out = append(out, "title: avoid comma-stuffed titles")
	}
	for _, b := range bannedChapterTitleSubstrings {
		if strings.Contains(low, b) {
			out = append(out, "title: remove banned mechanical phrasing ("+b+")")
		}
	}
	if len(recent) > 0 {
		if titleExactRecentConflict(t, recent) != "" {
			out = append(out, reasonTitleRepeatsRecent)
		}
		if titleSimilarityWarning(t, recent) != "" {
			out = append(out, reasonTitleTooSimilar)
		}
	}
	return out
}

// titleKnownRepoLaundryListFailures returns a repair hint when the title strings together multiple
// evidence repository paths (discourages checklist-style chapter titles in multi-repo ranges).
func titleKnownRepoLaundryListFailures(title string, knownRepos []string) []string {
	t := strings.TrimSpace(title)
	if t == "" || len(knownRepos) == 0 {
		return nil
	}
	low := strings.ToLower(t)
	var hits []string
	seen := make(map[string]struct{})
	for _, r := range knownRepos {
		r = strings.TrimSpace(r)
		if len(r) < 3 {
			continue
		}
		rl := strings.ToLower(r)
		if !strings.Contains(low, rl) {
			continue
		}
		if _, ok := seen[rl]; ok {
			continue
		}
		seen[rl] = struct{}{}
		hits = append(hits, r)
		if len(hits) >= 2 {
			return []string{"title: do not list multiple repository paths; keep the title short and thematic"}
		}
	}
	return nil
}

func isAutomatedTitleRepairReason(r string) bool {
	switch r {
	case reasonTitleRepeatsRecent, reasonTitleTooSimilar, reasonTitleGeneric:
		return true
	}
	return strings.HasPrefix(r, "title: ")
}

func splitTitleRepairReasons(reasons []string) (title []string, other []string) {
	for _, r := range reasons {
		if isAutomatedTitleRepairReason(r) {
			title = append(title, r)
		} else {
			other = append(other, r)
		}
	}
	return title, other
}

// deterministicChapterTitleRepair applies local transforms before any model call.
func deterministicChapterTitleRepair(title string, stage2 crossRepoSynthesis, seed Stage3TitleSeed) string {
	t := strings.TrimSpace(title)
	if t == "" {
		return ""
	}
	if i := strings.Index(t, "|"); i > 0 {
		t = strings.TrimSpace(t[:i])
	}
	t = strings.TrimSpace(strings.ReplaceAll(t, "  ", " "))
	words := strings.Fields(t)
	if len(words) > chapterTitleMaxWordsAbs {
		words = words[:chapterTitleMaxWordsAbs]
		t = strings.Join(words, " ")
	}
	if len([]rune(t)) > chapterTitleMaxRunes {
		t = string(truncateRunes(t, chapterTitleMaxRunes))
		t = strings.TrimSpace(strings.TrimRight(t, ".— "))
	}
	if chapterTitleHardRuleFailures(t, nil) == nil && !isGenericTitle(strings.ToLower(t)) {
		return t
	}
	if det := DeterministicTitleFromSeed(seed); det != "" {
		return truncateChapterTitleWords(det, chapterTitleMaxWordsPref)
	}
	if mt := strings.TrimSpace(stage2.MainThread); mt != "" {
		return titleFromMainThread(mt)
	}
	if len(stage2.DominantThemes) > 0 {
		return truncateChapterTitleWords(sentenceCaseTheme(stage2.DominantThemes[0]), chapterTitleMaxWordsPref)
	}
	return truncateChapterTitleWords(t, chapterTitleMaxWordsPref)
}

func titleFromMainThread(mt string) string {
	mt = strings.TrimSpace(mt)
	if mt == "" {
		return ""
	}
	mt = strings.TrimRight(mt, ". ")
	if end := strings.IndexAny(mt, ".;"); end > 12 && end < 90 {
		mt = strings.TrimSpace(mt[:end])
	}
	return truncateChapterTitleWords(mt, chapterTitleMaxWordsPref)
}

func truncateChapterTitleWords(s string, maxWords int) string {
	s = strings.TrimSpace(s)
	fields := strings.Fields(s)
	if len(fields) <= maxWords {
		return s
	}
	return strings.Join(fields[:maxWords], " ")
}

func titleRepairExamplesBlock() string {
	return `Example chapter titles (tone only; do not copy verbatim):
- "The Boring Work That Matters"
- "A Week of Quiet Foundations"
- "Making the Machine Behave"
- "Tightening the Local Writer"
- "Less Mess, More Story"`
}

func rejectedTitlePatterns(title string) []string {
	low := strings.ToLower(title)
	var out []string
	for _, b := range bannedChapterTitleSubstrings {
		if strings.Contains(low, b) {
			out = append(out, b)
		}
	}
	if strings.Contains(title, "|") {
		out = append(out, "pipe")
	}
	return out
}

func countTitleWords(title string) int {
	return len(strings.Fields(strings.TrimSpace(title)))
}

func titleHasLetter(title string) bool {
	for _, r := range title {
		if unicode.IsLetter(r) {
			return true
		}
	}
	return false
}
