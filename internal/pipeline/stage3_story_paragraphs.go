package pipeline

import (
	"errors"
	"sort"
	"strings"
	"unicode"

	"Katha/internal/domain"
)

const proseFallbackMinRunes = 40

// storyIncompleteError marks valid JSON that still lacks required story content after normalization.
type storyIncompleteError struct {
	msg      string
	reason   string
	contract *domain.Stage3StoryIncompleteDiagnostics
}

func (e *storyIncompleteError) Error() string {
	if e == nil {
		return ""
	}
	return e.msg
}

func (e *storyIncompleteError) FailureReason() string {
	if e == nil {
		return ""
	}
	return e.reason
}

func (e *storyIncompleteError) ContractDiagnostics() *domain.Stage3StoryIncompleteDiagnostics {
	if e == nil {
		return nil
	}
	return e.contract
}

func isStoryIncompleteError(err error) bool {
	var s *storyIncompleteError
	return err != nil && errors.As(err, &s)
}

func storyIncompleteContractFromError(err error) *domain.Stage3StoryIncompleteDiagnostics {
	var s *storyIncompleteError
	if err != nil && errors.As(err, &s) {
		return s.ContractDiagnostics()
	}
	var ge *GenerationError
	if err != nil && errors.As(err, &ge) && ge.Cause != nil {
		return storyIncompleteContractFromError(ge.Cause)
	}
	return nil
}

func sortedJSONKeys(m map[string]interface{}) []string {
	if len(m) == 0 {
		return nil
	}
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

func looksLikeProse(s string) bool {
	s = strings.TrimSpace(s)
	if len([]rune(s)) < proseFallbackMinRunes {
		return false
	}
	spaces := strings.Count(s, " ")
	if spaces < 4 && !strings.Contains(s, ".") {
		return false
	}
	letters := 0
	for _, r := range s {
		if unicode.IsLetter(r) {
			letters++
		}
	}
	return letters >= 20
}

func paragraphsFromNarrativeField(v interface{}) []string {
	if v == nil {
		return nil
	}
	switch t := v.(type) {
	case string:
		return splitParagraphBlocks(t)
	case []interface{}:
		out := make([]string, 0, len(t))
		for _, el := range t {
			switch x := el.(type) {
			case string:
				if strings.TrimSpace(x) != "" {
					out = append(out, strings.TrimSpace(x))
				}
			}
		}
		return out
	default:
		return nil
	}
}

func appendDistinctStoryParagraphs(dst *[]string, corpus *strings.Builder, p string) {
	p = strings.TrimSpace(p)
	if p == "" {
		return
	}
	if corpus.Len() > 0 {
		prior := corpus.String()
		if isCompressedSummaryOfPrior(prior, p) {
			return
		}
	}
	for _, k := range *dst {
		if paragraphPairDuplicate(k, p) {
			return
		}
	}
	*dst = append(*dst, p)
	if corpus.Len() > 0 {
		corpus.WriteByte(' ')
	}
	corpus.WriteString(p)
}

func legacyProseFieldsPresent(m map[string]interface{}, d *finalStoryDraft) []string {
	var found []string
	add := func(name string, ok bool) {
		if !ok {
			return
		}
		for _, x := range found {
			if x == name {
				return
			}
		}
		found = append(found, name)
	}
	if m != nil {
		for _, pair := range []struct {
			key string
		}{
			{"story"}, {"narrative"}, {"content"}, {"body"}, {"opening"}, {"summary"}, {"narrativeSummary"}, {"narrative_summary"}, {"intro"},
			{"storyHook"}, {"story_hook"}, {"storyExecution"}, {"story_execution"}, {"storyReflection"}, {"story_reflection"}, {"storyMeaning"}, {"story_meaning"},
		} {
			if s := stringFieldFromMap(m, pair.key); s != "" {
				add(pair.key, true)
			}
		}
		if _, ok := m["narrative"]; ok {
			if paras := paragraphsFromNarrativeField(m["narrative"]); len(paras) > 0 {
				add("narrative", true)
			}
		}
	}
	if d != nil {
		if strings.TrimSpace(d.Story) != "" {
			add("story", true)
		}
		if strings.TrimSpace(d.Opening) != "" {
			add("opening", true)
		}
		if strings.TrimSpace(d.NarrativeSummary) != "" {
			add("narrativeSummary", true)
		}
		if strings.TrimSpace(d.StoryHook) != "" {
			add("storyHook", true)
		}
	}
	sort.Strings(found)
	return found
}

// ensureCanonicalStoryParagraphs sets d.StoryParagraphs from the canonical merge rules.
// If storyParagraphs already has non-empty entries, it only trims unless allowExtend is needed — it does not append.
func ensureCanonicalStoryParagraphs(d *finalStoryDraft, raw map[string]interface{}) (fallbackMapping string, legacy []string) {
	if d == nil {
		return "", nil
	}
	legacy = legacyProseFieldsPresent(raw, d)

	existing := trimParagraphList(d.StoryParagraphs)
	if len(existing) > 0 {
		d.StoryParagraphs = existing
		return "model_storyParagraphs", legacy
	}

	var out []string
	var corpus strings.Builder

	tryBlocks := func(label string, blocks []string) {
		if len(blocks) == 0 {
			return
		}
		if fallbackMapping == "" {
			fallbackMapping = label
		}
		for _, b := range blocks {
			appendDistinctStoryParagraphs(&out, &corpus, b)
		}
	}

	// 2 story
	tryBlocks("story", splitParagraphBlocks(d.Story))
	// 3 narrative (raw JSON may carry types draft does not store)
	if raw != nil {
		tryBlocks("narrative", paragraphsFromNarrativeField(raw["narrative"]))
	}
	// 4–8 draft string fields
	tryBlocks("opening", splitParagraphBlocks(d.Opening))
	tryBlocks("intro", splitParagraphBlocks(d.Intro))
	tryBlocks("storyHook", []string{d.StoryHook})
	tryBlocks("summary", splitParagraphBlocks(d.Summary))
	tryBlocks("narrativeSummary", splitParagraphBlocks(d.NarrativeSummary))
	// Legacy beats (only when canonical list still empty)
	if len(out) == 0 {
		for _, label := range []struct {
			name string
			text string
		}{
			{"storyHook", d.StoryHook},
			{"storyExecution", d.StoryExecution},
			{"storyReflection", d.StoryReflection},
			{"storyMeaning", d.StoryMeaning},
		} {
			tryBlocks(label.name, []string{label.text})
		}
	}

	d.StoryParagraphs = out
	return fallbackMapping, legacy
}

// proseRescueFromRawMap fills storyParagraphs from loose prose keys on the raw object (last resort).
func proseRescueFromRawMap(d *finalStoryDraft, raw map[string]interface{}) bool {
	if d == nil || raw == nil {
		return false
	}
	if len(trimParagraphList(d.StoryParagraphs)) > 0 {
		return false
	}
	candidates := []string{
		stringFieldFromMap(raw, "story", "Story"),
		stringFieldFromMap(raw, "narrative"),
		stringFieldFromMap(raw, "content"),
		stringFieldFromMap(raw, "body"),
		stringFieldFromMap(raw, "opening"),
		stringFieldFromMap(raw, "summary"),
		stringFieldFromMap(raw, "narrativeSummary", "narrative_summary"),
		stringFieldFromMap(raw, "intro", "Intro"),
	}
	if paras := paragraphsFromNarrativeField(raw["narrative"]); len(paras) > 0 {
		var corpus strings.Builder
		var out []string
		for _, p := range paras {
			appendDistinctStoryParagraphs(&out, &corpus, p)
		}
		if len(out) > 0 {
			d.StoryParagraphs = out
			return true
		}
	}
	for _, s := range candidates {
		if looksLikeProse(s) {
			d.StoryParagraphs = trimParagraphList(splitParagraphBlocks(s))
			return len(d.StoryParagraphs) > 0
		}
	}
	return false
}

func defaultStage3StoryType(d *finalStoryDraft, shortNote bool) {
	if d == nil {
		return
	}
	if strings.TrimSpace(d.StoryType) != "" {
		return
	}
	if shortNote {
		d.StoryType = StoryTypeShortNote
		return
	}
	d.StoryType = StoryTypeFocusedChapter
}

func buildStoryIncompleteDiagnostics(m map[string]interface{}, d *finalStoryDraft, failureReason, mapping string, fallbackUsed bool, beforeTrim, afterTrim int) *domain.Stage3StoryIncompleteDiagnostics {
	out := &domain.Stage3StoryIncompleteDiagnostics{
		RawModelJSONKeys:               sortedJSONKeys(m),
		StoryParagraphsBeforeTrimCount: beforeTrim,
		StoryParagraphsAfterTrimCount:  afterTrim,
		LegacyFieldsFound:              legacyProseFieldsPresent(m, d),
		FallbackMappingUsed:            mapping,
		StoryParagraphFallbackUsed:     fallbackUsed,
		FailureReason:                  failureReason,
	}
	if d != nil {
		out.NormalizedTitlePresent = strings.TrimSpace(d.Title) != ""
		out.NormalizedStoryType = strings.TrimSpace(d.StoryType)
	}
	return out
}

func validateStage3StoryContract(d *finalStoryDraft, m map[string]interface{}, mapping string, rescueUsed bool) error {
	if d == nil {
		return &storyIncompleteError{
			msg:      "story draft is nil",
			reason:   "nil_draft",
			contract: buildStoryIncompleteDiagnostics(m, nil, "nil_draft", mapping, rescueUsed, storyParagraphsRawCountFromMap(m), 0),
		}
	}
	beforeTrim := storyParagraphsRawCountFromMap(m)
	afterTrim := len(trimParagraphList(d.StoryParagraphs))
	if strings.TrimSpace(d.Title) == "" {
		return &storyIncompleteError{
			msg:      "missing title after normalization",
			reason:   "missing_title",
			contract: buildStoryIncompleteDiagnostics(m, d, "missing_title", mapping, rescueUsed, beforeTrim, afterTrim),
		}
	}
	paras := trimParagraphList(d.StoryParagraphs)
	if len(paras) == 0 {
		return &storyIncompleteError{
			msg:      "missing storyParagraphs after normalization",
			reason:   "empty_story_paragraphs",
			contract: buildStoryIncompleteDiagnostics(m, d, "empty_story_paragraphs", mapping, rescueUsed, beforeTrim, 0),
		}
	}
	body := strings.Join(paras, "\n\n")
	if body != "" && !OpeningParagraphsNearDuplicateFree(body) {
		return &storyIncompleteError{
			msg:      "storyParagraphs contain duplicate or near-duplicate paragraphs after normalization",
			reason:   "duplicate_paragraphs",
			contract: buildStoryIncompleteDiagnostics(m, d, "duplicate_paragraphs", mapping, rescueUsed, beforeTrim, len(paras)),
		}
	}
	if body != "" && OpeningHasTrailingCompressedSummary(body) {
		return &storyIncompleteError{
			msg:      "storyParagraphs end with a repeated summary-style paragraph after normalization",
			reason:   "trailing_summary_echo",
			contract: buildStoryIncompleteDiagnostics(m, d, "trailing_summary_echo", mapping, rescueUsed, beforeTrim, len(paras)),
		}
	}
	return nil
}
