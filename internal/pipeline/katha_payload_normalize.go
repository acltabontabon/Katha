package pipeline

import (
	"fmt"
	"strings"

	"Katha/internal/domain"
)

const (
	normalizationPreviewMaxRunes = 200
	maxRemovedPreviews           = 12
	summaryOverlapJaccard        = 0.72
	maxNewTokensForSummary       = 2
)

func appendRemovedPreview(diag *domain.NormalizationDiagnostics, s string) {
	if diag == nil {
		return
	}
	if len(diag.RemovedContentPreviews) >= maxRemovedPreviews {
		return
	}
	p := previewRunes(s, normalizationPreviewMaxRunes)
	if p == "" {
		return
	}
	diag.RemovedContentPreviews = append(diag.RemovedContentPreviews, p)
}

func markFieldChanged(diag *domain.NormalizationDiagnostics, field string) {
	if diag == nil {
		return
	}
	for _, x := range diag.FieldsChanged {
		if x == field {
			return
		}
	}
	diag.FieldsChanged = append(diag.FieldsChanged, field)
}

func isTruncatedFragment(p string) bool {
	p = strings.TrimSpace(p)
	if p == "" {
		return true
	}
	// Drop obvious ellipsis truncation tails, not every short sentence (tiny windows can be brief).
	if strings.HasSuffix(p, "…") && len([]rune(p)) < 36 {
		return true
	}
	if len([]rune(p)) < 3 {
		return true
	}
	return false
}

func splitParagraphBlocks(s string) []string {
	s = strings.TrimSpace(strings.ReplaceAll(strings.ReplaceAll(s, "\r\n", "\n"), "\r", "\n"))
	if s == "" {
		return nil
	}
	chunks := strings.Split(s, "\n\n")
	out := make([]string, 0, len(chunks))
	for _, c := range chunks {
		c = strings.TrimSpace(c)
		if c != "" {
			out = append(out, c)
		}
	}
	return out
}

func joinParagraphBlocks(paras []string) string {
	return strings.TrimSpace(strings.Join(paras, "\n\n"))
}

func countNewMeaningfulTokens(prior, candidate string) int {
	pc := significantTokens(candidate)
	if len(pc) == 0 {
		return 0
	}
	priorTok := significantTokens(prior)
	n := 0
	for w := range pc {
		if priorTok[w] == 0 {
			n++
		}
	}
	return n
}

func isCompressedSummaryOfPrior(priorCorpus, candidate string) bool {
	priorCorpus = strings.TrimSpace(priorCorpus)
	candidate = strings.TrimSpace(candidate)
	if priorCorpus == "" || candidate == "" {
		return false
	}
	j := jaccardTokens(significantTokens(priorCorpus), significantTokens(candidate))
	if j < summaryOverlapJaccard {
		return false
	}
	return countNewMeaningfulTokens(priorCorpus, candidate) <= maxNewTokensForSummary
}

func dedupeParagraphsInOrder(paras []string, diag *domain.NormalizationDiagnostics, field string) []string {
	out := make([]string, 0, len(paras))
	for _, p := range paras {
		p = strings.TrimSpace(p)
		if p == "" || isTruncatedFragment(p) {
			continue
		}
		merged := false
		for i, kept := range out {
			if kept == p {
				diag.RemovedDuplicateParagraphs++
				appendRemovedPreview(diag, p)
				markFieldChanged(diag, field)
				merged = true
				break
			}
			if IsNearDuplicate(kept, p) {
				markFieldChanged(diag, field)
				if ParagraphConcreteScore(p) > ParagraphConcreteScore(kept) {
					appendRemovedPreview(diag, kept)
					out[i] = p
					diag.RemovedNearDuplicateParagraphs++
				} else {
					appendRemovedPreview(diag, p)
					diag.RemovedNearDuplicateParagraphs++
				}
				merged = true
				break
			}
		}
		if merged {
			continue
		}
		if len(out) > 0 {
			prior := joinParagraphBlocks(out)
			if isCompressedSummaryOfPrior(prior, p) {
				diag.RemovedNearDuplicateParagraphs++
				appendRemovedPreview(diag, p)
				markFieldChanged(diag, field)
				continue
			}
		}
		out = append(out, p)
	}
	return out
}

func normalizeMultilineStringField(m map[string]interface{}, key string, diag *domain.NormalizationDiagnostics) {
	v, ok := m[key]
	if !ok || v == nil {
		return
	}
	s := stringFromAny(v)
	if s == "" {
		return
	}
	paras := splitParagraphBlocks(s)
	if len(paras) <= 1 && !strings.Contains(s, "\n\n") {
		paras = []string{strings.TrimSpace(s)}
	}
	next := dedupeParagraphsInOrder(paras, diag, key)
	joined := joinParagraphBlocks(next)
	if joined != strings.TrimSpace(s) {
		m[key] = joined
	}
}

func normalizeStringSliceField(m map[string]interface{}, key string, storyCorpus string, diag *domain.NormalizationDiagnostics) {
	v, ok := m[key]
	if !ok || v == nil {
		return
	}
	items := normalizeStringSlice(v)
	if len(items) == 0 {
		m[key] = items
		return
	}
	out := make([]string, 0, len(items))
	for _, it := range items {
		it = strings.TrimSpace(it)
		if it == "" {
			continue
		}
		dup := false
		for _, k := range out {
			if k == it {
				diag.RemovedDuplicateListItems++
				appendRemovedPreview(diag, it)
				markFieldChanged(diag, key)
				dup = true
				break
			}
			if IsNearDuplicate(k, it) {
				diag.RemovedDuplicateListItems++
				appendRemovedPreview(diag, it)
				markFieldChanged(diag, key)
				dup = true
				break
			}
		}
		if dup {
			continue
		}
		if storyCorpus != "" && isCompressedSummaryOfPrior(storyCorpus, it) && countNewMeaningfulTokens(storyCorpus, it) <= maxNewTokensForSummary {
			diag.RemovedDuplicateListItems++
			appendRemovedPreview(diag, it)
			markFieldChanged(diag, key)
			continue
		}
		out = append(out, it)
	}
	m[key] = out
}

func stringFieldFromMap(m map[string]interface{}, keys ...string) string {
	for _, k := range keys {
		if v, ok := m[k]; ok && v != nil {
			if s := stringFromAny(v); s != "" {
				return s
			}
		}
	}
	return ""
}

func mergeWhatChangedHowYouThinkIntoLearnings(m map[string]interface{}, diag *domain.NormalizationDiagnostics) {
	w, ok := m["whatChangedHowYouThink"]
	if !ok || w == nil {
		return
	}
	wsl := normalizeStringSlice(w)
	if len(wsl) == 0 {
		return
	}
	cur := normalizeStringSlice(m["learnings"])
	if len(cur) == 0 {
		m["learnings"] = wsl
	} else {
		m["learnings"] = append(append([]string(nil), cur...), wsl...)
	}
	delete(m, "whatChangedHowYouThink")
	markFieldChanged(diag, "learnings")
}

func buildStoryCorpusFromMap(m map[string]interface{}) string {
	var spLines []string
	if sp, ok := m["storyParagraphs"]; ok && sp != nil {
		if arr, ok2 := sp.([]interface{}); ok2 {
			for _, el := range arr {
				spLines = append(spLines, stringFromAny(el))
			}
		}
	}
	parts := []string{
		strings.Join(spLines, " "),
		stringFieldFromMap(m, "opening", "Opening"),
		stringFieldFromMap(m, "story", "Story"),
		stringFieldFromMap(m, "intro", "Intro"),
		stringFieldFromMap(m, "storyHook", "story_hook"),
		stringFieldFromMap(m, "storyExecution", "story_execution"),
		stringFieldFromMap(m, "storyReflection", "story_reflection"),
		stringFieldFromMap(m, "storyMeaning", "story_meaning"),
	}
	var b strings.Builder
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		if b.Len() > 0 {
			b.WriteByte(' ')
		}
		b.WriteString(p)
	}
	return strings.TrimSpace(b.String())
}

// NormalizeKathaPayload mutates the JSON map in place: dedupes narrative paragraphs and list-like arrays.
func NormalizeKathaPayload(m map[string]interface{}) domain.NormalizationDiagnostics {
	var diag domain.NormalizationDiagnostics
	if m == nil {
		return diag
	}
	// Aliases: story / intro -> opening when opening empty
	opening := stringFieldFromMap(m, "opening", "Opening")
	story := stringFieldFromMap(m, "story", "Story")
	intro := stringFieldFromMap(m, "intro", "Intro")
	if opening == "" && story != "" {
		m["opening"] = story
		markFieldChanged(&diag, "opening")
		opening = story
	}
	if stringFieldFromMap(m, "opening", "Opening") == "" && intro != "" {
		m["opening"] = intro
		markFieldChanged(&diag, "opening")
	}
	// highlights -> keyMoments when keyMoments missing
	km := m["keyMoments"]
	if km == nil {
		if h := m["highlights"]; h != nil {
			if sl := normalizeStringSlice(h); len(sl) > 0 {
				m["keyMoments"] = sl
				markFieldChanged(&diag, "keyMoments")
			}
		}
	}
	narrativeKeys := []string{
		"opening", "summary", "Summary", "subtitle", "Subtitle",
		"narrativeSummary", "narrative_summary",
		"storyHook", "story_hook", "storyExecution", "story_execution",
		"storyReflection", "story_reflection", "storyMeaning", "story_meaning",
		"story", "Story", "intro", "Intro",
	}
	for _, k := range narrativeKeys {
		normalizeMultilineStringField(m, k, &diag)
	}
	if p, ok := m["paragraphs"]; ok && p != nil {
		if arr, ok2 := p.([]interface{}); ok2 {
			var lines []string
			for _, el := range arr {
				lines = append(lines, stringFromAny(el))
			}
			next := dedupeParagraphsInOrder(lines, &diag, "paragraphs")
			if len(next) == 0 {
				delete(m, "paragraphs")
			} else {
				out := make([]interface{}, len(next))
				for i, s := range next {
					out[i] = s
				}
				m["paragraphs"] = out
			}
		}
	}
	if sp, ok := m["storyParagraphs"]; ok && sp != nil {
		if arr, ok2 := sp.([]interface{}); ok2 {
			var lines []string
			for _, el := range arr {
				lines = append(lines, stringFromAny(el))
			}
			next := dedupeParagraphsInOrder(lines, &diag, "storyParagraphs")
			if len(next) == 0 {
				delete(m, "storyParagraphs")
			} else {
				out := make([]interface{}, len(next))
				for i, s := range next {
					out[i] = s
				}
				m["storyParagraphs"] = out
			}
		}
	}
	corpus := buildStoryCorpusFromMap(m)
	mergeWhatChangedHowYouThinkIntoLearnings(m, &diag)
	listKeys := []string{
		"highlights", "learnings", "problemsSolved", "notesForLater",
		"nextChapter", "nextFocus", "keyMoments", "frictionPoints",
		"performanceReviewNotes", "dominantThemes", "themes",
	}
	for _, k := range listKeys {
		normalizeStringSliceField(m, k, corpus, &diag)
	}
	normalizeTopProjectsInMap(m, corpus, &diag)
	return diag
}

func normalizeTopProjectsInMap(m map[string]interface{}, storyCorpus string, diag *domain.NormalizationDiagnostics) {
	v, ok := m["topProjects"]
	if !ok || v == nil {
		return
	}
	arr, ok := v.([]interface{})
	if !ok || len(arr) == 0 {
		return
	}
	type scored struct {
		raw interface{}
		txt string
	}
	var items []scored
	for _, el := range arr {
		txt := ""
		switch t := el.(type) {
		case string:
			txt = strings.TrimSpace(t)
		case map[string]interface{}:
			txt = strings.TrimSpace(firstNonEmpty(
				stringFromAny(t["summary"]),
				stringFromAny(t["whatHappened"]),
				stringFromAny(t["whyItMatters"]),
				stringFromAny(t["repo"]),
			))
		default:
			txt = strings.TrimSpace(fmt.Sprint(t))
		}
		if txt == "" {
			continue
		}
		items = append(items, scored{raw: el, txt: txt})
	}
	out := make([]interface{}, 0, len(items))
	for _, it := range items {
		dup := false
		for _, kept := range out {
			kt := ""
			switch t := kept.(type) {
			case string:
				kt = strings.TrimSpace(t)
			case map[string]interface{}:
				kt = strings.TrimSpace(firstNonEmpty(
					stringFromAny(t["summary"]),
					stringFromAny(t["whatHappened"]),
					stringFromAny(t["whyItMatters"]),
					stringFromAny(t["repo"]),
				))
			}
			if kt != "" && (kt == it.txt || IsNearDuplicate(kt, it.txt)) {
				diag.RemovedDuplicateListItems++
				appendRemovedPreview(diag, it.txt)
				markFieldChanged(diag, "topProjects")
				dup = true
				break
			}
		}
		if dup {
			continue
		}
		if storyCorpus != "" && isCompressedSummaryOfPrior(storyCorpus, it.txt) && countNewMeaningfulTokens(storyCorpus, it.txt) <= maxNewTokensForSummary {
			diag.RemovedDuplicateListItems++
			appendRemovedPreview(diag, it.txt)
			markFieldChanged(diag, "topProjects")
			continue
		}
		out = append(out, it.raw)
	}
	if len(out) != len(arr) {
		m["topProjects"] = out
	}
}

// OpeningParagraphsNearDuplicateFree returns false if any two paragraphs in opening are near-duplicates.
func OpeningParagraphsNearDuplicateFree(opening string) bool {
	paras := splitParagraphBlocks(opening)
	for i := 0; i < len(paras); i++ {
		for j := i + 1; j < len(paras); j++ {
			if IsNearDuplicate(paras[i], paras[j]) {
				return false
			}
		}
	}
	return true
}

// OpeningHasTrailingCompressedSummary returns true if the last paragraph mostly repeats earlier ones.
func OpeningHasTrailingCompressedSummary(opening string) bool {
	paras := splitParagraphBlocks(opening)
	if len(paras) < 2 {
		return false
	}
	last := paras[len(paras)-1]
	prior := joinParagraphBlocks(paras[:len(paras)-1])
	return isCompressedSummaryOfPrior(prior, last)
}

// ListHasStringNearDuplicates returns true if the slice contains a near-duplicate pair.
func ListHasStringNearDuplicates(items []string) bool {
	for i := 0; i < len(items); i++ {
		for j := i + 1; j < len(items); j++ {
			if IsNearDuplicate(items[i], items[j]) {
				return true
			}
		}
	}
	return false
}

// NormalizationDiagnosticsSignificant is true when normalization removed or changed content worth surfacing in dev UI.
func NormalizationDiagnosticsSignificant(d domain.NormalizationDiagnostics) bool {
	return d.RemovedDuplicateParagraphs > 0 ||
		d.RemovedNearDuplicateParagraphs > 0 ||
		d.RemovedDuplicateListItems > 0 ||
		len(d.FieldsChanged) > 0
}
