package pipeline

import (
	"fmt"
	"strings"
)

const (
	reasonMissingRepoCoverage = "repo coverage: the draft must mention every repository that had activity (see allReposAccountedFor)"
	reasonTitleRepeatsRecent  = "title: must not exactly match a recent chapter title"
	reasonTitleTooSimilar     = "title: too similar to a recent chapter title (repair for variety)"
	reasonTitleGeneric        = "title: too generic for this period (repair)"
)

// joinDraftCorpusForCoverage concatenates narrative fields used for repo substring search.
func joinDraftCorpusForCoverage(d finalStoryDraft) string {
	var b strings.Builder
	for _, s := range d.StoryParagraphs {
		b.WriteString(s)
		b.WriteByte(' ')
	}
	for _, s := range []string{d.Story, d.StoryHook, d.StoryExecution, d.StoryReflection, d.StoryMeaning, d.Opening, d.Title, d.NarrativeSummary} {
		b.WriteString(s)
		b.WriteByte(' ')
	}
	for _, rm := range d.RepoMentions {
		b.WriteString(rm.Repo)
		b.WriteByte(' ')
		b.WriteString(rm.Mention)
		b.WriteByte(' ')
	}
	for _, tp := range d.TopProjects {
		b.WriteString(tp.Repo)
		b.WriteByte(' ')
		b.WriteString(tp.Summary)
		b.WriteByte(' ')
		b.WriteString(tp.WhyItMatters)
		b.WriteByte(' ')
	}
	if d.OtherRepositoriesSummary != nil {
		for _, r := range d.OtherRepositoriesSummary.Repositories {
			r = strings.TrimSpace(r)
			if r == "" {
				continue
			}
			b.WriteString(r)
			b.WriteByte(' ')
		}
		if sum := strings.TrimSpace(d.OtherRepositoriesSummary.Summary); sum != "" {
			b.WriteString(sum)
			b.WriteByte(' ')
		}
	}
	for _, s := range d.KeyMoments {
		b.WriteString(s)
		b.WriteByte(' ')
	}
	for _, s := range d.ProblemsSolved {
		b.WriteString(s)
		b.WriteByte(' ')
	}
	for _, s := range d.Learnings {
		b.WriteString(s)
		b.WriteByte(' ')
	}
	for _, s := range d.NextChapter {
		b.WriteString(s)
		b.WriteByte(' ')
	}
	return b.String()
}

// repoMentionedInText reports whether full repo name appears (case-insensitive).
func repoMentionedInText(repo, corpus string) bool {
	repo = strings.TrimSpace(repo)
	if repo == "" {
		return false
	}
	return strings.Contains(strings.ToLower(corpus), strings.ToLower(repo))
}

// missingReposInDraft returns inventory repos absent from the draft corpus.
func missingReposInDraft(inv []RepoInventoryEntry, d finalStoryDraft) []string {
	corpus := joinDraftCorpusForCoverage(d)
	var miss []string
	for _, e := range inv {
		if !repoMentionedInText(e.RepoName, corpus) {
			miss = append(miss, e.RepoName)
		}
	}
	return miss
}

// reposMentionedInDraft returns which inventory repos appear in the draft.
func reposMentionedInDraft(inv []RepoInventoryEntry, d finalStoryDraft) []string {
	corpus := joinDraftCorpusForCoverage(d)
	var found []string
	for _, e := range inv {
		if repoMentionedInText(e.RepoName, corpus) {
			found = append(found, e.RepoName)
		}
	}
	return found
}

// missingRepoCoverageReasons returns repair prompts for uncovered repos.
func missingRepoCoverageReasons(inv []RepoInventoryEntry, d finalStoryDraft) []string {
	m := missingReposInDraft(inv, d)
	if len(m) == 0 {
		return nil
	}
	return []string{fmt.Sprintf("%s: %v", reasonMissingRepoCoverage, m)}
}

// titleExactRecentConflict returns a repair reason if title matches a recent title exactly.
func titleExactRecentConflict(title string, recent []string) string {
	t := strings.TrimSpace(strings.ToLower(title))
	if t == "" {
		return ""
	}
	for _, r := range recent {
		if strings.TrimSpace(strings.ToLower(r)) == t {
			return reasonTitleRepeatsRecent
		}
	}
	return ""
}

// titleSimilarityWarning returns a non-empty diagnostic string when title is close to a recent one.
func titleSimilarityWarning(title string, recent []string) string {
	t := normalizeTitleForCompare(title)
	if t == "" {
		return ""
	}
	best := 0.0
	for _, r := range recent {
		sim := jaccardSimilarity(t, normalizeTitleForCompare(r))
		if sim > best {
			best = sim
		}
	}
	if best >= 0.55 && best < 1.0 {
		return fmt.Sprintf("similarity=%.2f to a recent title", best)
	}
	return ""
}

func normalizeTitleForCompare(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	var b strings.Builder
	for _, r := range s {
		if r >= 'a' && r <= 'z' || r >= '0' && r <= '9' {
			b.WriteRune(r)
		} else if r == ' ' || r == '-' || r == '_' {
			b.WriteByte(' ')
		}
	}
	fields := strings.Fields(b.String())
	return strings.Join(fields, " ")
}

func jaccardSimilarity(a, b string) float64 {
	if a == "" || b == "" {
		return 0
	}
	ta := strings.Fields(a)
	tb := strings.Fields(b)
	if len(ta) == 0 || len(tb) == 0 {
		return 0
	}
	setA := map[string]struct{}{}
	for _, w := range ta {
		if len(w) > 2 {
			setA[w] = struct{}{}
		}
	}
	setB := map[string]struct{}{}
	for _, w := range tb {
		if len(w) > 2 {
			setB[w] = struct{}{}
		}
	}
	if len(setA) == 0 || len(setB) == 0 {
		return 0
	}
	inter := 0
	for w := range setA {
		if _, ok := setB[w]; ok {
			inter++
		}
	}
	union := len(setA) + len(setB) - inter
	if union == 0 {
		return 0
	}
	return float64(inter) / float64(union)
}

// genericTitleRepairReason returns a repair hint when the title is still generic after seeding.
func genericTitleRepairReason(title string) string {
	if isGenericTitle(strings.ToLower(strings.TrimSpace(title))) {
		return reasonTitleGeneric
	}
	return ""
}

// softPhraseReplacements maps low-quality phrases to calmer alternatives (deterministic).
var softPhraseReplacements = []struct {
	from string
	to   string
}{
	{"efforts were focused on", "most of the work went into"},
	{"efforts were focused", "the work centered on"},
	{"work was focused on", "most of the work went into"},
	{"work was focused", "the work centered on"},
	{"this period saw", "this chapter followed"},
	{"the period saw", "the chapter followed"},
	{"significant work", "steady work"},
	{"significant activity", "steady activity"},
	{"it is important to note", "worth noting"},
	{"overall,", "taken together,"},
}

// applySoftPhraseSoftening rewrites known weak phrases in story beats (best-effort).
func applySoftPhraseSoftening(d *finalStoryDraft) {
	if d == nil {
		return
	}
	soften := func(s string) string {
		out := s
		low := strings.ToLower(out)
		for _, p := range softPhraseReplacements {
			idx := strings.Index(low, p.from)
			if idx < 0 {
				continue
			}
			// Case-preserving replace of first occurrence only (simple).
			before := out[:idx]
			after := out[idx+len(p.from):]
			mid := p.to
			// Match original case of first char region — keep replacement lower for natural reading
			out = before + mid + after
			low = strings.ToLower(out)
		}
		return out
	}
	d.StoryHook = soften(d.StoryHook)
	d.StoryExecution = soften(d.StoryExecution)
	d.StoryReflection = soften(d.StoryReflection)
	d.StoryMeaning = soften(d.StoryMeaning)
	d.Opening = soften(d.Opening)
}

// scanStylePhraseWarnings lists banned-style phrases still present after softening (non-blocking).
func scanStylePhraseWarnings(d finalStoryDraft) []string {
	corpus := strings.ToLower(joinDraftCorpusForCoverage(d))
	var w []string
	for _, phrase := range bannedPhrases {
		if strings.Contains(corpus, phrase) {
			w = append(w, "style: contains phrase: "+phrase)
		}
	}
	return w
}

// MinTopProjectsRequiredV2 enforces repo coverage in topProjects for non–short_note drafts.
func MinTopProjectsRequiredV2(activityTotal, repoCount int, shortNote bool) int {
	if shortNote || repoCount <= 0 {
		return 0
	}
	if repoCount == 1 {
		return 1
	}
	if activityTotal <= 2 {
		return 0
	}
	return min(repoCount, 5)
}
