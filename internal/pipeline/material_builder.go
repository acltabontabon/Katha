package pipeline

import (
	"regexp"
	"sort"
	"strings"
	"unicode"

	"Katha/internal/domain"
)

var commitTypePrefixRE = regexp.MustCompile(`(?i)^(?:feat|fix|refactor|perf|docs|test|chore|build|ci|style|revert)(?:\([^)]*\))?\s*:\s*`)

var weakDetailWord = map[string]bool{
	"fix": true, "update": true, "merge": true, "bump": true, "chore": true,
	"wip": true, "lint": true, "deps": true, "commit": true, "pr": true,
}

// BuildChapterMaterial buckets normalized activity into fragment groups and source counts.
func BuildChapterMaterial(ra domain.RangeActivity, provider string) (domain.ChapterMaterial, domain.ChapterSourceTouched) {
	p := strings.TrimSpace(strings.ToLower(provider))
	if p == "" {
		p = "github"
	}
	byRepo := map[string][]domain.NormalizedActivity{}
	for _, a := range ra.Activities {
		r := strings.TrimSpace(a.Repo)
		if r == "" {
			continue
		}
		byRepo[r] = append(byRepo[r], a)
	}
	if len(byRepo) == 0 {
		return domain.ChapterMaterial{}, domain.ChapterSourceTouched{
			Provider: p, MainSources: 0, SmallerTouches: 0, ScannedSources: 0,
		}
	}

	type scored struct {
		repo  string
		score int
		acts  []domain.NormalizedActivity
	}
	var repos []scored
	for repo, acts := range byRepo {
		sc := scoreRepo(acts)
		repos = append(repos, scored{repo: repo, score: sc, acts: acts})
	}
	sort.Slice(repos, func(i, j int) bool {
		if repos[i].score != repos[j].score {
			return repos[i].score > repos[j].score
		}
		return repos[i].repo < repos[j].repo
	})

	scanned := len(repos)
	// Main repos: top up to 5 with score >= 2, else at least the top repo.
	var main []scored
	for _, r := range repos {
		if len(main) >= 5 {
			break
		}
		if r.score >= 2 {
			main = append(main, r)
		}
	}
	if len(main) == 0 && len(repos) > 0 {
		main = []scored{repos[0]}
	}

	var frags []domain.MaterialFragment
	for _, m := range main {
		details := extractDetailPhrases(m.acts)
		if len(details) == 0 {
			continue
		}
		label := shortRepoLabel(m.repo)
		frags = append(frags, domain.MaterialFragment{
			Source:  m.repo,
			Label:   label,
			Details: details,
		})
	}

	mainShown := len(frags)
	if mainShown == 0 && len(repos) > 0 {
		// Sparse week: one fragment from strongest repo even if phrases are thin.
		details := extractDetailPhrases(repos[0].acts)
		if len(details) == 0 {
			details = []string{"small steady edits"}
		}
		frags = append(frags, domain.MaterialFragment{
			Source:  repos[0].repo,
			Label:   shortRepoLabel(repos[0].repo),
			Details: details[:min(4, len(details))],
		})
		mainShown = 1
	}

	smaller := scanned - mainShown
	if smaller < 0 {
		smaller = 0
	}

	src := domain.ChapterSourceTouched{
		Provider:       p,
		MainSources:    mainShown,
		SmallerTouches: smaller,
		ScannedSources: scanned,
	}

	thread := domain.MaterialThread{
		Label:   "work in motion",
		Summary: "I moved between concrete surfaces—scripts, flows, and edges—without forcing a single headline moment.",
	}
	if len(frags) > 0 && len(frags[0].Details) > 0 {
		thread.Label = "threads across work"
	}

	return domain.ChapterMaterial{Fragments: frags, Thread: thread}, src
}

func scoreRepo(acts []domain.NormalizedActivity) int {
	n := 0
	for _, a := range acts {
		n++
		switch a.Kind {
		case domain.ActivityPR:
			n += 2
		case domain.ActivityIssue:
			n += 1
		}
	}
	return n
}

func extractDetailPhrases(acts []domain.NormalizedActivity) []string {
	seen := map[string]struct{}{}
	var out []string
	for _, a := range acts {
		line := strings.TrimSpace(a.Summary)
		if line == "" {
			continue
		}
		line = commitTypePrefixRE.ReplaceAllString(line, "")
		line = strings.Join(strings.Fields(line), " ")
		if line == "" {
			continue
		}
		phrase := phraseFromLine(line)
		if phrase == "" || isWeakPhrase(phrase) {
			continue
		}
		key := strings.ToLower(phrase)
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}
		out = append(out, phrase)
		if len(out) >= 4 {
			break
		}
	}
	return out
}

func phraseFromLine(line string) string {
	words := tokenizeWords(line)
	if len(words) < 2 {
		return ""
	}
	n := len(words)
	if n > 4 {
		n = 4
	}
	return strings.Join(words[:n], " ")
}

func tokenizeWords(s string) []string {
	var cur strings.Builder
	var words []string
	flush := func() {
		w := strings.TrimSpace(cur.String())
		cur.Reset()
		if w != "" {
			words = append(words, strings.ToLower(w))
		}
	}
	for _, r := range s {
		if unicode.IsLetter(r) || unicode.IsNumber(r) || r == '-' || r == '_' {
			cur.WriteRune(r)
		} else {
			flush()
		}
	}
	flush()
	return words
}

func isWeakPhrase(phrase string) bool {
	if strings.Contains(phrase, "...") || strings.Contains(phrase, "…") {
		return true
	}
	ws := strings.Fields(strings.ToLower(phrase))
	if len(ws) < 2 {
		return true
	}
	weak := 0
	for _, w := range ws {
		if weakDetailWord[w] {
			weak++
		}
	}
	return weak >= len(ws)
}

// FragmentGroupNeedsPhraseHop returns true when many details look like raw commit noise.
func FragmentGroupNeedsPhraseHop(f domain.MaterialFragment) bool {
	if len(f.Details) == 0 {
		return true
	}
	weak := 0
	for _, d := range f.Details {
		if isWeakPhrase(d) || len([]rune(d)) > 28 {
			weak++
		}
	}
	return weak >= len(f.Details)-1 && len(f.Details) > 0
}

func shortRepoLabel(repo string) string {
	parts := strings.Split(repo, "/")
	if len(parts) >= 2 {
		return strings.TrimSpace(parts[len(parts)-1])
	}
	return strings.TrimSpace(repo)
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
