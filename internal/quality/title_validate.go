package quality

import (
	"regexp"
	"strings"
	"unicode"

	"github.com/acltabontabon/katha/internal/domain"
)

const titleNearDuplicateJaccard = 0.85

// repoListTitleRE matches "Foo, Bar, and Baz" style catalog titles (capitalized headwords).
var repoListTitleRE = regexp.MustCompile(`^[A-Z][\w-]*,\s+[A-Z][\w-]*,\s+and\s+.+$`)

// titleStoryVerbs tokens that signal journal movement (not a repo roll-call).
var titleStoryVerbs = map[string]struct{}{
	"started": {}, "start": {}, "became": {}, "become": {}, "making": {}, "make": {}, "made": {},
	"got": {}, "getting": {}, "found": {}, "find": {}, "took": {}, "take": {}, "held": {}, "hold": {}, "holding": {},
	"visible": {}, "fragile": {}, "connect": {}, "connected": {}, "connecting": {}, "trust": {}, "trusted": {},
	"cleaner": {}, "clean": {}, "cleaning": {}, "cleaned": {}, "clearer": {}, "clear": {}, "clearly": {},
	"less": {}, "more": {}, "real": {}, "easier": {}, "easy": {},
	"shape": {}, "shapes": {}, "shaped": {},
	"showing": {}, "showed": {}, "began": {}, "begin": {}, "talking": {}, "talked": {}, "speak": {}, "spoke": {},
	"names": {}, "named": {}, "naming": {}, "show": {}, "seams": {}, "seam": {},
	"guessing": {}, "guessed": {}, "month": {}, "week": {}, "path": {}, "paths": {},
	"giving": {}, "give": {}, "gave": {}, "needed": {}, "need": {}, "fixing": {}, "fixed": {}, "fix": {},
	"smaller": {}, "tighter": {}, "tighten": {}, "where": {}, "when": {}, "from": {}, "through": {}, "into": {},
}

var titleWeakKathaWords = []string{
	"quiet", "shaping", "foundation", "foundations", "thread", "pieces", "piece",
}

// titleCorporateTokens banned in titles when standing as abstract labels.
var titleCorporateTokens = []string{
	"improvements", "improvement", "enhancements", "enhancement", "optimization", "optimisation",
	"alignment", "integration", "progress", "refactoring",
}

var titleBannedPhrases = []string{
	"quiet refinement",
	"laying groundwork",
	"laying the groundwork",
	"building foundations",
	"building the foundations",
	"building foundation",
	"shaping pieces",
	"paths and puzzles",
	"path and puzzle",
	"integration and improvement",
	"setup and tooling",
	"setup work",
	"progress across projects",
	"refactoring and tooling",
	"tooling improvements",
	"refactoring and improvements",
	"project updates",
	"setup work",
}

func fragmentDisplayNames(frags []domain.MaterialFragment) []string {
	seen := map[string]struct{}{}
	var out []string
	for _, f := range frags {
		l := strings.TrimSpace(f.Label)
		if l != "" {
			k := strings.ToLower(l)
			if _, ok := seen[k]; !ok {
				seen[k] = struct{}{}
				out = append(out, l)
			}
		}
		src := strings.TrimSpace(f.Source)
		if src == "" {
			continue
		}
		base := src
		if i := strings.LastIndex(src, "/"); i >= 0 && i+1 < len(src) {
			base = strings.TrimSpace(src[i+1:])
		}
		if base == "" {
			continue
		}
		k := strings.ToLower(base)
		if _, ok := seen[k]; !ok {
			seen[k] = struct{}{}
			out = append(out, base)
		}
	}
	return out
}

func titleContainsWholePhrase(titleLower, phrase string) bool {
	if phrase == "" {
		return false
	}
	re := regexp.MustCompile(`(?i)\b` + regexp.QuoteMeta(phrase) + `\b`)
	return re.MatchString(titleLower)
}

func titleStorySignal(titleLower string) bool {
	for w := range titleStoryVerbs {
		if titleContainsWholePhrase(titleLower, w) {
			return true
		}
	}
	return false
}

// titlePossessiveProjectArc is true when a single project is centered with a possessive + movement (e.g. "Katha's First Run Got Less Fragile").
func titlePossessiveProjectArc(title string, names []string) bool {
	tl := strings.ToLower(strings.TrimSpace(title))
	for _, n := range names {
		n = strings.TrimSpace(n)
		if len(n) < 2 {
			continue
		}
		poss := strings.ToLower(n + "'s")
		poss2 := strings.ToLower(n + "’s")
		if strings.Contains(tl, poss) || strings.Contains(tl, poss2) {
			return titleStorySignal(tl)
		}
	}
	return false
}

func countMaterialNamesInTitle(title string, names []string) int {
	tl := strings.ToLower(strings.TrimSpace(title))
	n := 0
	for _, name := range names {
		name = strings.TrimSpace(name)
		if len(name) < 2 {
			continue
		}
		if titleContainsWholePhrase(tl, strings.ToLower(name)) {
			n++
		}
	}
	return n
}

func titleMaterialContentTokens(thread domain.MaterialThread, frags []domain.MaterialFragment) []string {
	var parts []string
	parts = append(parts, thread.Label, thread.Summary)
	for _, f := range frags {
		parts = append(parts, f.Label)
		for _, d := range f.Details {
			parts = append(parts, d)
		}
	}
	var all []string
	for _, p := range parts {
		all = append(all, wordTokens(p)...)
	}
	return all
}

func titleConcreteOverlapScore(title string, contentToks []string) float64 {
	if len(contentToks) == 0 {
		return 0
	}
	tt := wordTokens(title)
	if len(tt) == 0 {
		return 0
	}
	set := map[string]struct{}{}
	for _, w := range contentToks {
		if len(w) >= 4 {
			set[w] = struct{}{}
		}
	}
	if len(set) == 0 {
		return 0
	}
	hit := 0
	for _, w := range tt {
		if len(w) < 4 {
			continue
		}
		if _, ok := set[w]; ok {
			hit++
		}
	}
	return float64(hit) / float64(len(tt))
}

func titleGenericNounPile(title string) bool {
	tl := strings.ToLower(strings.TrimSpace(title))
	if !strings.Contains(tl, " and ") {
		return false
	}
	// "X and Y" with both sides looking like abstract gerund/noun labels
	if titleStorySignal(tl) {
		return false
	}
	bannedPairs := []string{
		"refactoring and", "building and", "tooling and", "setup and",
		"progress and", "integration and", "improvements and",
	}
	for _, p := range bannedPairs {
		if strings.Contains(tl, p) {
			return true
		}
	}
	return false
}

func validateChapterTitle(
	ch domain.ChapterNarrative,
	thread domain.MaterialThread,
	frags []domain.MaterialFragment,
	recentTitles []string,
	recentDedup []domain.RecentChapterDedup,
	currentRange domain.TimeRange,
	writingMode string,
) []string {
	title := strings.TrimSpace(ch.Title)
	if title == "" {
		return []string{"title: empty"}
	}
	var issues []string
	tl := strings.ToLower(title)
	names := fragmentDisplayNames(frags)

	if repoListTitleRE.MatchString(strings.TrimSpace(title)) {
		issues = append(issues, "title: comma-separated catalog pattern (X, Y, and Z)")
	}

	// Comma-heavy with "and" — soft second signal for list-like titles
	if strings.Count(title, ",") >= 2 && strings.Contains(tl, " and ") && !titleStorySignal(tl) {
		issues = append(issues, "title: reads like a list of items rather than a journal moment")
	}

	nMatch := countMaterialNamesInTitle(title, names)
	if nMatch >= 2 && !titleStorySignal(tl) && !titlePossessiveProjectArc(title, names) {
		issues = append(issues, "title: multiple project names without a clear movement verb")
	}

	for _, p := range titleBannedPhrases {
		if strings.Contains(tl, p) {
			issues = append(issues, "title: generic Katha cliché or banned phrase")
			break
		}
	}

	for _, tok := range titleCorporateTokens {
		if titleContainsWholePhrase(tl, tok) {
			issues = append(issues, "title: corporate or abstract label vocabulary")
			break
		}
	}

	if titleGenericNounPile(title) {
		issues = append(issues, "title: generic noun pile (e.g. refactoring and tooling)")
	}

	contentToks := titleMaterialContentTokens(thread, frags)
	overlap := titleConcreteOverlapScore(title, contentToks)
	if !titleStorySignal(tl) {
		for _, w := range titleWeakKathaWords {
			if titleContainsWholePhrase(tl, w) && overlap < 0.15 {
				issues = append(issues, "title: overused Katha word without grounding in concrete material")
				break
			}
		}
	}

	// Recent titles: exact and near-duplicate (allow reuse only when SameChapterIdentity matches a row).
	titleNorm := normalizeTitleForDedup(title)
	if titleNorm != "" {
		allowedExactReuse := false
		exactDupDifferentIdentity := false
		for _, prev := range recentDedup {
			prevTitle := strings.TrimSpace(prev.Title)
			if prevTitle == "" {
				continue
			}
			prevNorm := normalizeTitleForDedup(prevTitle)
			if prevNorm == "" || prevNorm != titleNorm {
				continue
			}
			if domain.SameChapterIdentity(currentRange, frags, prev) {
				allowedExactReuse = true
			} else {
				exactDupDifferentIdentity = true
			}
		}
		if exactDupDifferentIdentity {
			issues = append(issues, "title: duplicates a recent chapter title for a different range or material")
		} else {
			for _, prev := range recentDedup {
				prevTitle := strings.TrimSpace(prev.Title)
				if prevTitle == "" {
					continue
				}
				if domain.SameChapterIdentity(currentRange, frags, prev) {
					continue
				}
				prevNorm := normalizeTitleForDedup(prevTitle)
				if prevNorm == titleNorm {
					continue
				}
				if j := jaccardWordSets(wordTokens(title), wordTokens(prevTitle)); j >= titleNearDuplicateJaccard {
					issues = append(issues, "title: too similar to a recent chapter title for a different range or material")
					break
				}
			}
		}
		if !allowedExactReuse && !exactDupDifferentIdentity {
			for _, rt := range recentTitles {
				rt = strings.TrimSpace(rt)
				if rt == "" {
					continue
				}
				if normalizeTitleForDedup(rt) == titleNorm {
					issues = append(issues, "title: matches a recent chapter title")
					break
				}
			}
		}
	}

	_ = writingMode // reserved for range-specific tuning
	return issues
}

func normalizeTitleForDedup(s string) string {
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
