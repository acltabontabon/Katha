package pipeline

import (
	"strings"

	"Katha/internal/domain"
)

const (
	canonicalJaccardDupThreshold   = 0.72
	canonicalTokenContainmentRatio = 0.70
	canonicalPrefixWordCount       = 10
)

// EvidenceMeta carries counts used for canonical story shaping and diagnostics.
type EvidenceMeta struct {
	KnownRepos      []string
	SelectedCommits int
	ActivityTotal   int
	UniqueRepoCount int
}

// paragraphPairDuplicate is true when two paragraphs should collapse to one for rendering.
func paragraphPairDuplicate(a, b string) bool {
	a = strings.TrimSpace(a)
	b = strings.TrimSpace(b)
	if a == "" || b == "" {
		return false
	}
	if a == b {
		return true
	}
	if IsNearDuplicate(a, b) {
		return true
	}
	ja := significantTokens(a)
	jb := significantTokens(b)
	if len(ja) > 0 && len(jb) > 0 && jaccardTokens(ja, jb) >= canonicalJaccardDupThreshold {
		return true
	}
	if tokenContainmentDuplicate(a, b) {
		return true
	}
	pa := meaningfulWordPrefixTokens(a, canonicalPrefixWordCount)
	pb := meaningfulWordPrefixTokens(b, canonicalPrefixWordCount)
	if len(pa) >= canonicalPrefixWordCount && len(pb) >= canonicalPrefixWordCount {
		same := true
		for i := 0; i < canonicalPrefixWordCount; i++ {
			if pa[i] != pb[i] {
				same = false
				break
			}
		}
		if same {
			return true
		}
	}
	return false
}

// tokenContainmentDuplicate is true when one paragraph covers most of the other's meaningful tokens.
func tokenContainmentDuplicate(a, b string) bool {
	sa := significantTokens(a)
	sb := significantTokens(b)
	if len(sa) == 0 || len(sb) == 0 {
		return false
	}
	if len(sa) > len(sb) {
		sa, sb = sb, sa
	}
	// sa is shorter
	if len(sa) < 4 {
		return false
	}
	hit := 0
	for w := range sa {
		if sb[w] > 0 {
			hit++
		}
	}
	return float64(hit)/float64(len(sa)) >= canonicalTokenContainmentRatio
}

// DedupeCanonicalParagraphs removes weaker near-duplicate paragraphs in order.
func DedupeCanonicalParagraphs(paras []string) ([]string, int) {
	out := make([]string, 0, len(paras))
	removed := 0
	for _, p := range paras {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		merged := false
		for i, kept := range out {
			if paragraphPairDuplicate(kept, p) {
				removed++
				if ParagraphConcreteScore(p) > ParagraphConcreteScore(kept) {
					out[i] = p
				}
				merged = true
				break
			}
		}
		if merged {
			continue
		}
		if len(out) > 0 {
			prior := strings.Join(out, "\n\n")
			if isCompressedSummaryOfPrior(prior, p) {
				removed++
				continue
			}
		}
		out = append(out, p)
	}
	return out, removed
}

func trimParagraphList(in []string) []string {
	var out []string
	for _, s := range in {
		s = strings.TrimSpace(s)
		if s == "" {
			continue
		}
		out = append(out, s)
	}
	return out
}

func appendDistinctParagraph(out *[]string, corpus *strings.Builder, p string, diag *domain.StoryCanonicalDiagnostics) {
	p = strings.TrimSpace(p)
	if p == "" {
		return
	}
	if corpus.Len() > 0 {
		prior := corpus.String()
		if isCompressedSummaryOfPrior(prior, p) {
			diag.DuplicateSourceFieldsRemoved++
			return
		}
	}
	for _, k := range *out {
		if paragraphPairDuplicate(k, p) {
			diag.DuplicateSourceFieldsRemoved++
			return
		}
	}
	*out = append(*out, p)
	if corpus.Len() > 0 {
		corpus.WriteByte(' ')
	}
	corpus.WriteString(p)
}

func mergeStorySources(d *finalStoryDraft, diag *domain.StoryCanonicalDiagnostics) []string {
	diag.RawStoryFieldPresent = strings.TrimSpace(d.Story) != ""
	diag.RawSummaryFieldPresent = strings.TrimSpace(d.Summary) != "" || strings.TrimSpace(d.Subtitle) != ""
	diag.RawStoryHookPresent = strings.TrimSpace(d.StoryHook) != ""
	diag.RawStoryReflectionPresent = strings.TrimSpace(d.StoryReflection) != ""
	diag.RawStoryMeaningPresent = strings.TrimSpace(d.StoryMeaning) != ""

	var out []string
	var corpus strings.Builder

	if raw := trimParagraphList(d.StoryParagraphs); len(raw) > 0 {
		for _, p := range raw {
			appendDistinctParagraph(&out, &corpus, p, diag)
		}
		// Optional beats only if they add distinct material (model may still emit beats alongside storyParagraphs).
		for _, extra := range []string{d.StoryHook, d.StoryExecution, d.StoryReflection, d.StoryMeaning} {
			appendDistinctParagraph(&out, &corpus, extra, diag)
		}
		return out
	}

	for _, p := range splitParagraphBlocks(d.Story) {
		appendDistinctParagraph(&out, &corpus, p, diag)
	}
	for _, p := range splitParagraphBlocks(d.Opening) {
		appendDistinctParagraph(&out, &corpus, p, diag)
	}
	for _, p := range splitParagraphBlocks(d.Intro) {
		appendDistinctParagraph(&out, &corpus, p, diag)
	}
	for _, extra := range []string{d.StoryHook, d.StoryExecution, d.StoryReflection, d.StoryMeaning} {
		appendDistinctParagraph(&out, &corpus, extra, diag)
	}
	for _, p := range splitParagraphBlocks(d.NarrativeSummary) {
		appendDistinctParagraph(&out, &corpus, p, diag)
	}
	sumLine := strings.TrimSpace(firstNonEmpty(d.Subtitle, d.Summary))
	if sumLine != "" {
		appendDistinctParagraph(&out, &corpus, sumLine, diag)
	}
	return out
}

func enforceStoryTypeCaps(paras []string, storyType string, diag *domain.StoryCanonicalDiagnostics) []string {
	switch strings.ToLower(strings.TrimSpace(storyType)) {
	case StoryTypeShortNote:
		if len(paras) <= 1 {
			return paras
		}
		best := 0
		for i := 1; i < len(paras); i++ {
			if ParagraphConcreteScore(paras[i]) > ParagraphConcreteScore(paras[best]) {
				best = i
			}
		}
		diag.DuplicateParagraphsRemoved += len(paras) - 1
		return []string{paras[best]}
	case StoryTypeFocusedChapter:
		if len(paras) == 0 {
			return paras
		}
		out := []string{paras[0]}
		for i := 1; i < len(paras) && len(out) < 3; i++ {
			if paragraphPairDuplicate(out[len(out)-1], paras[i]) {
				diag.DuplicateParagraphsRemoved++
				continue
			}
			out = append(out, paras[i])
		}
		return out
	default:
		const maxMulti = 5
		if len(paras) > maxMulti {
			diag.DuplicateParagraphsRemoved += len(paras) - maxMulti
			return append([]string(nil), paras[:maxMulti]...)
		}
		return paras
	}
}

func proseNearDuplicateOfBody(body, field string) bool {
	field = strings.TrimSpace(field)
	if field == "" {
		return false
	}
	body = strings.TrimSpace(body)
	if body == "" {
		return false
	}
	return paragraphPairDuplicate(body, field) || isCompressedSummaryOfPrior(body, field)
}

// ApplyCanonicalStoryToKatha fills StoryParagraphs, StoryType, Opening, Narrative; clears echoing summary fields.
func ApplyCanonicalStoryToKatha(k *domain.Katha, d *finalStoryDraft, detStoryType string, _ EvidenceMeta) domain.StoryCanonicalDiagnostics {
	var diag domain.StoryCanonicalDiagnostics
	diag.StoryType = strings.TrimSpace(detStoryType)
	diag.SmallActivityModeApplied = strings.EqualFold(strings.TrimSpace(detStoryType), StoryTypeShortNote)

	merged := mergeStorySources(d, &diag)
	diag.CanonicalParagraphCountBeforeDedupe = len(merged)
	deduped, rm := DedupeCanonicalParagraphs(merged)
	diag.DuplicateParagraphsRemoved += rm
	deduped = enforceStoryTypeCaps(deduped, detStoryType, &diag)
	diag.CanonicalParagraphCountAfterDedupe = len(deduped)

	if len(deduped) == 0 && strings.TrimSpace(d.Title) != "" {
		deduped = []string{"Activity for this range is light; the chapter title captures the thread for now."}
	}

	k.StoryParagraphs = deduped
	k.StoryType = diag.StoryType
	joined := strings.Join(deduped, "\n\n")
	k.Opening = joined
	k.Narrative = joined

	body := joined
	if proseNearDuplicateOfBody(body, k.Summary) {
		k.Summary = ""
	}
	if proseNearDuplicateOfBody(body, k.NarrativeSummary) {
		k.NarrativeSummary = ""
	}
	return diag
}
