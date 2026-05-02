package pipeline

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

var ytdSyntheticTitleBanSubstrings = []string{
	"building the foundations",
	"refinement and integration",
	"laying the groundwork",
	"quiet refinement",
}

// titleConflictsWithRecent reports whether title would fail the recent-title similarity checks.
func titleConflictsWithRecent(title string, recent []string) bool {
	return len(validateTitleRecentSimilarity(title, recent)) > 0
}

func ytdTitleLooksSyntheticOrGeneric(title string) bool {
	low := strings.ToLower(strings.TrimSpace(title))
	if low == "" {
		return true
	}
	for _, b := range ytdSyntheticTitleBanSubstrings {
		if strings.Contains(low, b) {
			return true
		}
	}
	return false
}

func toTitleCaseWords(s string) string {
	words := strings.Fields(strings.TrimSpace(s))
	for i, w := range words {
		if w == "" {
			continue
		}
		r, n := utf8.DecodeRuneInString(w)
		if r == utf8.RuneError && n == 1 {
			continue
		}
		rest := ""
		if len(w) > n {
			rest = w[n:]
		}
		// Preserve ALLCAPS tokens (e.g. SFTP, JSON) of length <= 5
		allCaps := true
		for _, rr := range w {
			if unicode.IsLetter(rr) && !unicode.IsUpper(rr) {
				allCaps = false
				break
			}
		}
		if allCaps && len(w) <= 5 {
			words[i] = w
			continue
		}
		words[i] = string(unicode.ToUpper(r)) + strings.ToLower(rest)
	}
	return strings.Join(words, " ")
}

func clampWordCount(words []string, minN, maxN int) []string {
	if len(words) > maxN {
		words = append([]string(nil), words[:maxN]...)
	}
	if len(words) < minN {
		return nil
	}
	return words
}

// buildYTDDeterministicTitleCandidates returns a deterministic ordered list of title candidates
// derived only from Year Brief fields (no LLM body).
func buildYTDDeterministicTitleCandidates(yb YearBrief) []string {
	var out []string
	add := func(s string) {
		s = strings.TrimSpace(s)
		if s == "" {
			return
		}
		out = append(out, s)
	}

	if len(yb.Themes) > 0 {
		t0 := yb.Themes[0]
		base := strings.TrimSpace(t0.Title)
		if base != "" {
			w := clampWordCount(strings.Fields(base), 3, 7)
			if w != nil {
				add(toTitleCaseWords(strings.Join(w, " ")))
			}
			// Verb-led variants grounded in the same theme
			short := clampWordCount(strings.Fields(base), 2, 5)
			if short != nil {
				joined := toTitleCaseWords(strings.Join(short, " "))
				add("Untangling " + joined)
				add("Cleaning Up " + joined)
				add("Katha " + joined)
			}
		}
		if len(t0.Projects) > 0 {
			p := strings.TrimSpace(t0.Projects[0])
			if p != "" {
				pw := clampWordCount(strings.Fields(strings.ReplaceAll(p, "/", " ")), 2, 4)
				if pw != nil {
					add(toTitleCaseWords("Work on " + strings.Join(pw, " ")))
				}
			}
		}
	}

	for _, p := range yb.TopProjects {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		pw := clampWordCount(strings.Fields(strings.ReplaceAll(p, "/", " ")), 2, 4)
		if pw != nil {
			add(toTitleCaseWords(strings.Join(pw, " ") + " Through the Year"))
		}
		break
	}

	da := strings.TrimSpace(yb.DominantArc)
	if da != "" {
		w := clampWordCount(strings.Fields(da), 3, 7)
		if w != nil {
			add(toTitleCaseWords(strings.Join(w, " ")))
		}
	}

	// Dedupe preserving order
	seen := map[string]struct{}{}
	var deduped []string
	for _, s := range out {
		k := strings.ToLower(s)
		if _, ok := seen[k]; ok {
			continue
		}
		seen[k] = struct{}{}
		deduped = append(deduped, s)
	}
	return deduped
}

// DeriveYTDTitleFromYearBrief picks a 3–8 word title grounded in the strongest Year Brief theme,
// passing validateTitleCore and recent-title similarity. Returns ("", false) if none qualify.
func DeriveYTDTitleFromYearBrief(yb YearBrief, recent []string, currentTitle string) (string, bool) {
	_ = currentTitle // reserved for future bias; selection is brief-only for determinism
	for _, cand := range buildYTDDeterministicTitleCandidates(yb) {
		if len(validateTitleCore(cand)) > 0 {
			continue
		}
		if ytdTitleLooksSyntheticOrGeneric(cand) {
			continue
		}
		if titleConflictsWithRecent(cand, recent) {
			continue
		}
		return cand, true
	}
	return "", false
}
