package pipeline

import (
	"strings"
	"unicode"

	"Katha/internal/domain"
)

const cardBulletJaccardDupThreshold = 0.65

func scrubRepeatTemplatePhrases(s string) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return s
	}
	for _, ph := range []string{
		"closed the loop on ",
		"closed the loop ",
		"addressed in ",
	} {
		low := strings.ToLower(s)
		for {
			idx := strings.Index(low, ph)
			if idx < 0 {
				break
			}
			s = strings.TrimSpace(s[:idx] + s[idx+len(ph):])
			low = strings.ToLower(s)
		}
	}
	s = strings.TrimSpace(s)
	if s == "" {
		return s
	}
	rs := []rune(s)
	if unicode.IsLetter(rs[0]) && unicode.IsLower(rs[0]) {
		rs[0] = unicode.ToUpper(rs[0])
		s = string(rs)
	}
	return s
}

func trimToMaxWords(s string, maxWords int) string {
	s = strings.TrimSpace(s)
	if maxWords <= 0 || s == "" {
		return ""
	}
	fields := strings.Fields(s)
	if len(fields) <= maxWords {
		return s
	}
	return strings.Join(fields[:maxWords], " ")
}

// cardBulletsDuplicate is a looser duplicate check for short list bullets (supporting cards).
func cardBulletsDuplicate(a, b string) bool {
	a = strings.TrimSpace(a)
	b = strings.TrimSpace(b)
	if a == "" || b == "" {
		return false
	}
	if IsNearDuplicate(a, b) {
		return true
	}
	pa := meaningfulWordPrefixTokens(a, 6)
	pb := meaningfulWordPrefixTokens(b, 6)
	if len(pa) >= 6 && len(pb) >= 6 {
		same := 0
		for i := 0; i < 6; i++ {
			if pa[i] != pb[i] {
				break
			}
			same++
		}
		if same >= 6 {
			return true
		}
	}
	ja, jb := significantTokens(a), significantTokens(b)
	if len(ja) > 0 && len(jb) > 0 && jaccardTokens(ja, jb) >= cardBulletJaccardDupThreshold {
		return true
	}
	return false
}

func dedupeCardBulletList(items []string) []string {
	var out []string
	for _, raw := range items {
		it := strings.TrimSpace(scrubRepeatTemplatePhrases(raw))
		if it == "" {
			continue
		}
		dup := false
		for _, prev := range out {
			if cardBulletsDuplicate(it, prev) {
				dup = true
				break
			}
		}
		if !dup {
			out = append(out, it)
		}
	}
	return out
}

func storyCorpusForSupportingDedupe(d *finalStoryDraft) string {
	if d == nil {
		return ""
	}
	var parts []string
	parts = append(parts, d.StoryHook, d.StoryExecution, d.StoryReflection, d.StoryMeaning)
	parts = append(parts, trimParagraphList(d.StoryParagraphs)...)
	parts = append(parts, d.KeyMoments...)
	return strings.Join(parts, "\n")
}

func learningOverlapsCorpus(line, corpus string) bool {
	line = strings.TrimSpace(line)
	if line == "" || corpus == "" {
		return false
	}
	for _, chunk := range strings.Split(corpus, "\n") {
		chunk = strings.TrimSpace(chunk)
		if chunk == "" {
			continue
		}
		if IsNearDuplicate(line, chunk) {
			return true
		}
		ja, jb := significantTokens(line), significantTokens(chunk)
		if len(ja) > 0 && len(jb) > 0 && jaccardTokens(ja, jb) >= 0.72 {
			return true
		}
	}
	return false
}

func learningConcreteEnough(s string) bool {
	s = strings.TrimSpace(s)
	if len(strings.Fields(s)) < 5 {
		return false
	}
	low := strings.ToLower(s)
	if strings.Contains(low, "improved efficiency") || strings.Contains(low, "leveraged synergies") {
		return false
	}
	return true
}

func splitReflectionToBullets(ref string, maxBullets, maxWordsEach int) []string {
	ref = strings.TrimSpace(ref)
	if ref == "" {
		return nil
	}
	var chunks []string
	for _, sep := range []string{". ", "; ", " — ", " - "} {
		if !strings.Contains(ref, sep) {
			continue
		}
		var parts []string
		for _, p := range strings.Split(ref, sep) {
			p = strings.TrimSpace(p)
			if len(strings.Fields(p)) >= 5 {
				parts = append(parts, trimToMaxWords(p, maxWordsEach))
			}
		}
		if len(parts) > 0 {
			chunks = parts
			break
		}
	}
	if len(chunks) == 0 {
		chunks = []string{trimToMaxWords(ref, maxWordsEach)}
	}
	if len(chunks) > maxBullets {
		chunks = chunks[:maxBullets]
	}
	return chunks
}

func heuristicLearningLines(activities []preparedActivity, inv []RepoInventoryEntry) []string {
	var b strings.Builder
	for _, a := range activities {
		if a.Type == string(domain.ActivityCommit) {
			b.WriteString(strings.ToLower(a.Title))
			b.WriteByte(' ')
		}
	}
	for _, e := range inv {
		for _, t := range e.DetectedThemes {
			b.WriteString(strings.ToLower(t))
			b.WriteByte(' ')
		}
	}
	low := b.String()
	var out []string
	if strings.Contains(low, "valid") && (strings.Contains(low, "json") || strings.Contains(low, "normaliz") || strings.Contains(low, "parser")) {
		out = append(out, "The story quality improved most when structure moved out of the model and into Katha.")
	}
	if strings.Contains(low, "docker") || strings.Contains(low, "setup") || strings.Contains(low, "ci") ||
		(strings.Contains(low, "build") && strings.Contains(low, "script")) {
		out = append(out, "A smoother setup is not cosmetic; it decides whether the tool feels usable.")
	}
	if strings.Contains(low, "refactor") || strings.Contains(low, "cleanup") || strings.Contains(low, "dedupe") {
		out = append(out, "The unglamorous cleanup is what makes the next visible feature easier to trust.")
	}
	return out
}

// backfillLearningsCard fills learnings when empty (full chapters only).
func backfillLearningsCard(d *finalStoryDraft, stage2 crossRepoSynthesis, inv []RepoInventoryEntry, prepared preparedInput, hints StoryQualityHints) {
	if d == nil || len(trimList(d.Learnings)) > 0 {
		return
	}
	if hints.ShortNote || storyBeatsCompleteShortNote(d) {
		return
	}
	activityTotal := prepared.ActivitySummary.Total
	if tinyActivityWindow(activityTotal, hints) {
		return
	}
	corpus := storyCorpusForSupportingDedupe(d)
	var candidates []string
	if ra := strings.TrimSpace(stage2.ReflectionAngle); len(ra) >= 20 {
		candidates = append(candidates, splitReflectionToBullets(ra, 2, 18)...)
	}
	candidates = append(candidates, heuristicLearningLines(prepared.Activities, inv)...)
	var picked []string
	for _, c := range candidates {
		c = trimToMaxWords(strings.TrimSpace(c), 18)
		if !learningConcreteEnough(c) {
			continue
		}
		if learningOverlapsCorpus(c, corpus) {
			continue
		}
		dup := false
		for _, p := range picked {
			if cardBulletsDuplicate(c, p) {
				dup = true
				break
			}
		}
		if dup {
			continue
		}
		picked = append(picked, c)
		if len(picked) >= 2 {
			break
		}
	}
	if len(picked) == 0 {
		return
	}
	d.Learnings = picked
}

func finalizeTopProjectSummaries(d *finalStoryDraft) {
	if d == nil {
		return
	}
	for i := range d.TopProjects {
		d.TopProjects[i].Summary = trimToMaxWords(strings.TrimSpace(d.TopProjects[i].Summary), 12)
		if d.TopProjects[i].WhyItMatters != "" {
			d.TopProjects[i].WhyItMatters = trimToMaxWords(strings.TrimSpace(d.TopProjects[i].WhyItMatters), 12)
		}
	}
}

// FinalizeSupportingCards dedupes supporting list bullets, applies word caps, trims top project summaries,
// and backfills learnings for full chapters when grounded.
func FinalizeSupportingCards(d *finalStoryDraft, stage2 crossRepoSynthesis, inv []RepoInventoryEntry, prepared preparedInput, hints StoryQualityHints) {
	if d == nil {
		return
	}
	for i := range d.KeyMoments {
		d.KeyMoments[i] = scrubRepeatTemplatePhrases(d.KeyMoments[i])
	}
	for i := range d.ProblemsSolved {
		d.ProblemsSolved[i] = scrubRepeatTemplatePhrases(d.ProblemsSolved[i])
	}
	for i := range d.Learnings {
		d.Learnings[i] = scrubRepeatTemplatePhrases(d.Learnings[i])
	}

	d.KeyMoments = dedupeCardBulletList(d.KeyMoments)
	d.ProblemsSolved = dedupeCardBulletList(d.ProblemsSolved)
	d.Learnings = dedupeCardBulletList(d.Learnings)

	backfillLearningsCard(d, stage2, inv, prepared, hints)
	if len(trimList(d.Learnings)) > 0 {
		d.Learnings = dedupeCardBulletList(d.Learnings)
	}

	for i := range d.KeyMoments {
		d.KeyMoments[i] = trimToMaxWords(d.KeyMoments[i], 22)
	}
	for i := range d.ProblemsSolved {
		d.ProblemsSolved[i] = trimToMaxWords(d.ProblemsSolved[i], 22)
	}
	for i := range d.Learnings {
		d.Learnings[i] = trimToMaxWords(d.Learnings[i], 18)
	}

	if len(d.KeyMoments) > 3 {
		d.KeyMoments = d.KeyMoments[:3]
	}
	if len(d.ProblemsSolved) > 2 {
		d.ProblemsSolved = d.ProblemsSolved[:2]
	}
	if len(d.Learnings) > 2 {
		d.Learnings = d.Learnings[:2]
	}

	finalizeTopProjectSummaries(d)
	if len(d.TopProjects) > 5 {
		d.TopProjects = d.TopProjects[:5]
	}
}
