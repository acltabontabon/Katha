package pipeline

import (
	"encoding/json"
	"fmt"
	"log"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"Katha/internal/domain"
)

// normalizeStringSlice converts heterogeneous JSON shapes into []string after map-based decode.
func normalizeStringSlice(input interface{}) []string {
	if input == nil {
		return nil
	}
	switch v := input.(type) {
	case string:
		s := strings.TrimSpace(v)
		if s == "" {
			return nil
		}
		return []string{s}
	case []string:
		out := make([]string, 0, len(v))
		for _, s := range v {
			s = strings.TrimSpace(s)
			if s != "" {
				out = append(out, s)
			}
		}
		return out
	case []interface{}:
		out := make([]string, 0, len(v))
		for _, el := range v {
			switch t := el.(type) {
			case string:
				if s := strings.TrimSpace(t); s != "" {
					out = append(out, s)
				}
			case map[string]interface{}:
				if s := firstNonEmpty(
					stringFromAny(t["text"]),
					stringFromAny(t["label"]),
					stringFromAny(t["name"]),
					stringFromAny(t["title"]),
				); s != "" {
					out = append(out, s)
				} else if compact, err := json.Marshal(t); err == nil {
					out = append(out, string(compact))
				}
			default:
				if s := strings.TrimSpace(fmt.Sprint(t)); s != "" {
					out = append(out, s)
				}
			}
		}
		return out
	case map[string]interface{}:
		keys := make([]string, 0, len(v))
		for k := range v {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		out := make([]string, 0, len(keys))
		for _, k := range keys {
			val := v[k]
			if s := stringFromAny(val); s != "" {
				out = append(out, s)
				continue
			}
			if m, ok := val.(map[string]interface{}); ok {
				if s := firstNonEmpty(
					stringFromAny(m["summary"]),
					stringFromAny(m["description"]),
				); s != "" {
					out = append(out, fmt.Sprintf("%s: %s", k, s))
				}
			}
		}
		return out
	default:
		s := strings.TrimSpace(fmt.Sprint(v))
		if s == "" {
			return nil
		}
		return []string{s}
	}
}

func stringFromAny(v interface{}) string {
	if v == nil {
		return ""
	}
	switch x := v.(type) {
	case string:
		return strings.TrimSpace(x)
	case float64:
		return strings.TrimSpace(strconv.FormatFloat(x, 'f', -1, 64))
	case bool:
		return strconv.FormatBool(x)
	case json.Number:
		return strings.TrimSpace(x.String())
	default:
		return strings.TrimSpace(fmt.Sprint(x))
	}
}

func intFromAny(v interface{}) int {
	if v == nil {
		return 0
	}
	switch x := v.(type) {
	case float64:
		return int(x)
	case int:
		return x
	case int64:
		return int(x)
	case json.Number:
		i, err := x.Int64()
		if err != nil {
			return 0
		}
		return int(i)
	case string:
		i, err := strconv.Atoi(strings.TrimSpace(x))
		if err != nil {
			return 0
		}
		return i
	default:
		return 0
	}
}

func firstNonEmpty(values ...string) string {
	for _, s := range values {
		if strings.TrimSpace(s) != "" {
			return strings.TrimSpace(s)
		}
	}
	return ""
}

var jsonTrailingCommaRE = regexp.MustCompile(`,(\s*[\]}])`)
var jsonLineCommentRE = regexp.MustCompile(`(?m)^\s*//.*$`)
var jsonInlineCommentRE = regexp.MustCompile(`(?m)\s+//.*$`)

// repairLooseJSON fixes common model mistakes (e.g. trailing commas) before json.Unmarshal.
func repairLooseJSON(jsonBlock string) string {
	jsonBlock = strings.TrimSpace(jsonBlock)
	jsonBlock = jsonLineCommentRE.ReplaceAllString(jsonBlock, "")
	jsonBlock = jsonInlineCommentRE.ReplaceAllString(jsonBlock, "")
	return jsonTrailingCommaRE.ReplaceAllString(jsonBlock, "$1")
}

func finalTopProjectFromString(s string) finalTopProject {
	s = strings.TrimSpace(s)
	if s == "" {
		return finalTopProject{}
	}
	for _, sep := range []string{" — ", " – ", " | ", ": ", "\t"} {
		if i := strings.Index(s, sep); i > 0 {
			repo := strings.TrimSpace(s[:i])
			rest := strings.TrimSpace(s[i+len(sep):])
			if repoLooksGrounded(repo) {
				return finalTopProject{Repo: repo, Summary: rest, WhyItMatters: rest}
			}
		}
	}
	if i := strings.Index(s, "/"); i > 0 {
		end := len(s)
		for j := i + 1; j < len(s); j++ {
			if s[j] == ' ' || s[j] == '\t' {
				end = j
				break
			}
		}
		candidate := strings.TrimSpace(s[:end])
		if repoLooksGrounded(candidate) {
			tail := strings.TrimSpace(s[end:])
			tail = strings.TrimPrefix(tail, ":")
			tail = strings.TrimSpace(tail)
			return finalTopProject{Repo: candidate, Summary: tail, WhyItMatters: tail}
		}
	}
	return finalTopProject{Summary: s}
}

func repoLooksGrounded(repo string) bool {
	repo = strings.TrimSpace(repo)
	if repo == "" || len(repo) > 200 {
		return false
	}
	return strings.Count(repo, "/") == 1 && !strings.ContainsAny(repo, " \n\t")
}

func normalizeTopProjects(v interface{}) []finalTopProject {
	if v == nil {
		return nil
	}
	switch x := v.(type) {
	case []interface{}:
		out := make([]finalTopProject, 0, len(x))
		for _, el := range x {
			if str, ok := el.(string); ok {
				fp := finalTopProjectFromString(str)
				if strings.TrimSpace(fp.Repo) != "" || strings.TrimSpace(fp.Summary) != "" {
					out = append(out, fp)
				}
				continue
			}
			m, ok := el.(map[string]interface{})
			if !ok {
				continue
			}
			wh := stringFromAny(m["whatHappened"])
			su := stringFromAny(m["summary"])
			why := firstNonEmpty(stringFromAny(m["whyItMatters"]), stringFromAny(m["whyItMattered"]))
			ev := normalizeStringSlice(m["evidence"])
			if len(ev) == 0 {
				ev = normalizeStringSlice(m["evidenceCommits"])
			}
			out = append(out, finalTopProject{
				Repo:            stringFromAny(m["repo"]),
				Summary:         firstNonEmpty(su, wh),
				WhyItMatters:    why,
				EvidenceCommits: ev,
				ActivityCount:   intFromAny(m["activityCount"]),
				Themes:          normalizeStringSlice(m["themes"]),
			})
		}
		return out
	case map[string]interface{}:
		wh := stringFromAny(x["whatHappened"])
		su := stringFromAny(x["summary"])
		why := firstNonEmpty(stringFromAny(x["whyItMatters"]), stringFromAny(x["whyItMattered"]))
		ev := normalizeStringSlice(x["evidence"])
		if len(ev) == 0 {
			ev = normalizeStringSlice(x["evidenceCommits"])
		}
		return []finalTopProject{
			{
				Repo:            stringFromAny(x["repo"]),
				Summary:         firstNonEmpty(su, wh),
				WhyItMatters:    why,
				EvidenceCommits: ev,
				ActivityCount:   intFromAny(x["activityCount"]),
				Themes:          normalizeStringSlice(x["themes"]),
			},
		}
	default:
		return nil
	}
}

func splitAnchoredField(v interface{}) (text string, evidence []string) {
	if v == nil {
		return "", nil
	}
	switch x := v.(type) {
	case string:
		return strings.TrimSpace(x), nil
	case map[string]interface{}:
		t := firstNonEmpty(
			stringFromAny(x["text"]),
			stringFromAny(x["opening"]),
			stringFromAny(x["summary"]),
		)
		return t, normalizeStringSlice(x["evidence"])
	default:
		return strings.TrimSpace(fmt.Sprint(x)), nil
	}
}

func normalizeAnchoredStrings(v interface{}) (texts []string, evidences [][]string) {
	if v == nil {
		return nil, nil
	}
	switch x := v.(type) {
	case string:
		s := strings.TrimSpace(x)
		if s == "" {
			return nil, nil
		}
		return []string{s}, [][]string{nil}
	case []interface{}:
		for _, el := range x {
			switch t := el.(type) {
			case string:
				if s := strings.TrimSpace(t); s != "" {
					texts = append(texts, s)
					evidences = append(evidences, nil)
				}
			case map[string]interface{}:
				tx := firstNonEmpty(stringFromAny(t["text"]), stringFromAny(t["label"]), stringFromAny(t["summary"]))
				if tx == "" {
					continue
				}
				texts = append(texts, tx)
				ev := normalizeStringSlice(t["evidence"])
				if len(ev) == 0 {
					evidences = append(evidences, nil)
				} else {
					evidences = append(evidences, ev)
				}
			default:
				if s := strings.TrimSpace(fmt.Sprint(t)); s != "" {
					texts = append(texts, s)
					evidences = append(evidences, nil)
				}
			}
		}
		return padEvidenceRows(texts, evidences)
	default:
		return normalizeStringSlice(v), nil
	}
}

func padEvidenceRows(texts []string, evidences [][]string) ([]string, [][]string) {
	for len(evidences) < len(texts) {
		evidences = append(evidences, nil)
	}
	if len(evidences) > len(texts) {
		evidences = evidences[:len(texts)]
	}
	return texts, evidences
}

func subtitleLineFromBody(s string) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return ""
	}
	if i := strings.IndexAny(s, ".!?"); i >= 12 && i < 240 {
		return strings.TrimSpace(s[:i+1])
	}
	return truncateRunes(s, 120)
}

func excerptForSummaryFromOpening(opening string) string {
	opening = strings.TrimSpace(opening)
	if opening == "" {
		return ""
	}
	return subtitleLineFromBody(opening)
}

func joinThemesSnippet(themes []string, maxRunes int) string {
	if len(themes) == 0 {
		return ""
	}
	parts := make([]string, 0, min(len(themes), 4))
	for _, t := range themes {
		t = strings.TrimSpace(t)
		if t != "" {
			parts = append(parts, t)
		}
		if len(parts) >= 4 {
			break
		}
	}
	if len(parts) == 0 {
		return ""
	}
	return truncateRunes(strings.Join(parts, ", "), maxRunes)
}

// fillStoryExecutionIfMissing derives the execution beat when older models return only three narrative fields.
func fillStoryExecutionIfMissing(d *finalStoryDraft) bool {
	if d == nil || strings.TrimSpace(d.StoryExecution) != "" {
		return false
	}
	if strings.TrimSpace(d.StoryHook) == "" || strings.TrimSpace(d.StoryReflection) == "" || strings.TrimSpace(d.StoryMeaning) == "" {
		return false
	}
	s := buildExecutionBackfillFromLists(d.KeyMoments, d.ProblemsSolved)
	if s == "" {
		s = "Changes threaded through small refactors and UI polish named in keyMoments and problemsSolved."
	}
	d.StoryExecution = truncateRunes(s, 480)
	return true
}

func buildExecutionBackfillFromLists(km, ps []string) string {
	var a, b string
	for _, x := range km {
		x = strings.TrimSpace(x)
		if len([]rune(x)) < 20 {
			continue
		}
		if a == "" {
			a = x
			continue
		}
		if x != a {
			b = x
			break
		}
	}
	if b == "" {
		for _, x := range ps {
			x = strings.TrimSpace(x)
			if len([]rune(x)) < 20 {
				continue
			}
			if a == "" {
				a = x
				continue
			}
			if x != a {
				b = x
				break
			}
		}
	}
	if a == "" {
		return ""
	}
	if b != "" {
		return strings.TrimSpace(a + " " + b)
	}
	return a
}

// normalizeStage3FinalDraft fills optional fields, coerces nil slices to empty slices, and pads evidence rows.
// raw is the decoded Stage 3 JSON object (used to read narrative[] and other shapes into storyParagraphs).
// Returns whether any repair was applied and which source populated storyParagraphs when inferred.
func normalizeStage3FinalDraft(d *finalStoryDraft, shortNote bool, raw map[string]interface{}) (bool, string) {
	repaired := false
	if d == nil {
		return false, ""
	}
	if shortNote {
		sp := trimParagraphList(d.StoryParagraphs)
		if len(sp) > 1 {
			best := 0
			for i := 1; i < len(sp); i++ {
				if ParagraphConcreteScore(sp[i]) > ParagraphConcreteScore(sp[best]) {
					best = i
				}
			}
			d.StoryParagraphs = []string{sp[best]}
			sp = d.StoryParagraphs
			repaired = true
		}
		if len(sp) == 1 && strings.TrimSpace(d.StoryHook) == "" {
			d.StoryHook = sp[0]
			repaired = true
		}
		if strings.TrimSpace(d.StoryHook) == "" && strings.TrimSpace(d.Opening) != "" {
			d.StoryHook = strings.TrimSpace(d.Opening)
			repaired = true
		}
	}
	if !shortNote && fillStoryExecutionIfMissing(d) {
		repaired = true
	}
	if storyBeatsComplete(d) {
		composeStoryBeatsIntoOpeningField(d)
		repaired = true
	}
	if !shortNote && storyBeatsCompleteFull(d) && len(trimParagraphList(d.StoryParagraphs)) == 0 {
		h := strings.TrimSpace(d.StoryHook)
		e := strings.TrimSpace(d.StoryExecution)
		r := strings.TrimSpace(d.StoryReflection)
		m := strings.TrimSpace(d.StoryMeaning)
		d.StoryParagraphs = trimParagraphList([]string{h, e, r, m})
		repaired = true
	}
	if strings.TrimSpace(d.NarrativeSummary) == "" && strings.TrimSpace(d.Opening) != "" && !storyBeatsComplete(d) {
		ex := strings.TrimSpace(openingRemainderAfterFirstSentence(d.Opening))
		if ex == "" {
			ex = excerptForSummaryFromOpening(d.Opening)
		}
		if ex != "" {
			d.NarrativeSummary = truncateRunes(ex, 500)
			repaired = true
		}
	}
	if strings.TrimSpace(d.Subtitle) == "" {
		bodyJoin := joinParagraphBlocks(trimParagraphList(d.StoryParagraphs))
		sub := firstNonEmpty(
			subtitleLineFromBody(d.NarrativeSummary),
			subtitleLineFromBody(d.StoryHook),
			subtitleLineFromBody(d.StoryExecution),
			subtitleLineFromBody(d.Opening),
			subtitleLineFromBody(bodyJoin),
			strings.TrimSpace(d.Title),
			joinThemesSnippet(d.Themes, 120),
		)
		if sub != "" {
			d.Subtitle = sub
			repaired = true
		}
	}
	if strings.TrimSpace(d.Summary) == "" {
		bodyJoin := joinParagraphBlocks(trimParagraphList(d.StoryParagraphs))
		sum := firstNonEmpty(strings.TrimSpace(d.NarrativeSummary), excerptForSummaryFromOpening(d.Opening), excerptForSummaryFromOpening(bodyJoin))
		if sum != "" {
			d.Summary = sum
			repaired = true
		}
	}
	if d.TopProjects == nil {
		d.TopProjects = []finalTopProject{}
		repaired = true
	}
	coerce := func(sl *[]string, ev *[][]string) {
		if *sl == nil {
			*sl = []string{}
			repaired = true
		}
		if *ev == nil && len(*sl) > 0 {
			*ev = make([][]string, len(*sl))
			repaired = true
		}
		t0, e0 := len(*sl), len(*ev)
		t, e := padEvidenceRows(*sl, *ev)
		if len(t) != t0 || len(e) != e0 {
			repaired = true
		}
		*sl, *ev = t, e
	}
	coerce(&d.KeyMoments, &d.KeyMomentsEvidence)
	coerce(&d.ProblemsSolved, &d.ProblemsSolvedEvidence)
	coerce(&d.FrictionPoints, &d.FrictionEvidence)
	coerce(&d.Learnings, &d.LearningsEvidence)
	coerce(&d.PerformanceReviewNotes, &d.PerformanceEvidence)
	if d.NextChapter == nil {
		d.NextChapter = []string{}
		repaired = true
	}
	if d.Themes == nil {
		d.Themes = []string{}
		repaired = true
	}
	mapping, _ := ensureCanonicalStoryParagraphs(d, raw)
	if mapping != "" && mapping != "model_storyParagraphs" {
		repaired = true
	}
	defaultStage3StoryType(d, shortNote)
	return repaired, mapping
}

func otherRepositoriesSummaryFromMap(m map[string]interface{}) *domain.OtherRepositoriesSummary {
	if m == nil {
		return nil
	}
	v, ok := m["otherRepositoriesSummary"]
	if !ok || v == nil {
		v, ok = m["other_repositories_summary"]
	}
	if !ok || v == nil {
		return nil
	}
	mm, ok := v.(map[string]interface{})
	if !ok {
		return nil
	}
	repos := normalizeStringSlice(mm["repositories"])
	c := intFromAny(mm["count"])
	if c <= 0 && len(repos) > 0 {
		c = len(repos)
	}
	if c <= 0 {
		return nil
	}
	return &domain.OtherRepositoriesSummary{
		Count:        c,
		Repositories: repos,
		Summary:      strings.TrimSpace(stringFromAny(mm["summary"])),
	}
}

func storyParagraphsRawCountFromMap(m map[string]interface{}) int {
	if m == nil {
		return 0
	}
	n := 0
	switch v := m["storyParagraphs"].(type) {
	case []interface{}:
		for _, el := range v {
			if s, ok := el.(string); ok && strings.TrimSpace(s) != "" {
				n++
			}
		}
	case []string:
		for _, s := range v {
			if strings.TrimSpace(s) != "" {
				n++
			}
		}
	}
	return n
}

func finalStoryDraftFromMap(m map[string]interface{}) finalStoryDraft {
	openingText, openingEv := splitAnchoredField(m["opening"])
	summaryText, _ := splitAnchoredField(m["summary"])
	subtitleText, _ := splitAnchoredField(m["subtitle"])
	combinedSummary := firstNonEmpty(subtitleText, summaryText)
	km, kme := normalizeAnchoredStrings(m["keyMoments"])
	ps, pse := normalizeAnchoredStrings(m["problemsSolved"])
	fp, fe := normalizeAnchoredStrings(m["frictionPoints"])
	lr, le := normalizeAnchoredStrings(m["learnings"])
	if wlr, wle := normalizeAnchoredStrings(m["whatChangedHowYouThink"]); len(wlr) > 0 {
		if len(lr) == 0 {
			lr, le = wlr, wle
		} else {
			lr = append(lr, wlr...)
			le = append(le, wle...)
		}
	}
	pr, pe := normalizeAnchoredStrings(m["performanceReviewNotes"])
	nsPrimary, _ := splitAnchoredField(m["narrativeSummary"])
	nsSnake, _ := splitAnchoredField(m["narrative_summary"])
	narrativeSummary := firstNonEmpty(nsPrimary, nsSnake)
	if strings.TrimSpace(narrativeSummary) == "" && strings.TrimSpace(combinedSummary) != "" {
		ot := strings.TrimSpace(openingText)
		if ot == "" || !paragraphPairDuplicate(ot, combinedSummary) {
			narrativeSummary = combinedSummary
		}
	}
	hook, _ := splitAnchoredField(m["storyHook"])
	if hook == "" {
		hook, _ = splitAnchoredField(m["story_hook"])
	}
	refl, _ := splitAnchoredField(m["storyReflection"])
	if refl == "" {
		refl, _ = splitAnchoredField(m["story_reflection"])
	}
	exec, _ := splitAnchoredField(m["storyExecution"])
	if exec == "" {
		exec, _ = splitAnchoredField(m["story_execution"])
	}
	mean, _ := splitAnchoredField(m["storyMeaning"])
	if mean == "" {
		mean, _ = splitAnchoredField(m["story_meaning"])
	}
	storyParagraphs := normalizeStringSlice(m["storyParagraphs"])
	if len(storyParagraphs) == 0 {
		if p, ok := m["paragraphs"]; ok {
			storyParagraphs = normalizeStringSlice(p)
		}
	}
	storyText, _ := splitAnchoredField(m["story"])
	if storyText == "" {
		storyText, _ = splitAnchoredField(m["Story"])
	}
	introText, _ := splitAnchoredField(m["intro"])
	if introText == "" {
		introText, _ = splitAnchoredField(m["Intro"])
	}
	tags := normalizeStringSlice(m["tags"])
	if len(tags) == 0 {
		tags = normalizeStringSlice(m["themes"])
	}
	var repoMentions []repoMentionS3
	if ms, ok := m["repoMentions"].([]interface{}); ok {
		for _, el := range ms {
			if mm, ok := el.(map[string]interface{}); ok {
				repoMentions = append(repoMentions, repoMentionS3{
					Repo:    stringFromAny(mm["repo"]),
					Mention: stringFromAny(mm["mention"]),
				})
			}
		}
	}
	return finalStoryDraft{
		Title:                    stringFromAny(m["title"]),
		StoryType:                stringFromAny(m["storyType"]),
		StoryParagraphs:          storyParagraphs,
		Themes:                   tags,
		RepoMentions:             repoMentions,
		Subtitle:                 subtitleText,
		Story:                    storyText,
		Intro:                    introText,
		NarrativeSummary:         narrativeSummary,
		Summary:                  combinedSummary,
		StoryHook:                hook,
		StoryExecution:           exec,
		StoryReflection:          refl,
		StoryMeaning:             mean,
		Opening:                  openingText,
		OpeningEvidence:          openingEv,
		TopProjects:              normalizeTopProjects(m["topProjects"]),
		KeyMoments:               km,
		KeyMomentsEvidence:       kme,
		ProblemsSolved:           ps,
		ProblemsSolvedEvidence:   pse,
		FrictionPoints:           fp,
		FrictionEvidence:         fe,
		Learnings:                lr,
		LearningsEvidence:        le,
		PerformanceReviewNotes:   pr,
		PerformanceEvidence:      pe,
		NotesForLater:            normalizeStringSlice(m["notesForLater"]),
		NextChapter:              normalizeStringSlice(m["nextChapter"]),
		OtherRepositoriesSummary: otherRepositoriesSummaryFromMap(m),
	}
}

func repoInterpretationFromMap(m map[string]interface{}) repoInterpretation {
	ev := normalizeStringSlice(m["evidence"])
	if len(ev) == 0 {
		ev = normalizeStringSlice(m["evidenceCommitMessages"])
	}
	problems := normalizeStringSlice(m["problemsSuggestedByActivity"])
	if len(problems) == 0 {
		problems = normalizeStringSlice(m["possibleProblemsSolved"])
	}
	friction := normalizeStringSlice(m["frictionSignals"])
	if len(friction) == 0 {
		friction = normalizeStringSlice(m["possibleFriction"])
	}
	return repoInterpretation{
		Repo:                        stringFromAny(m["repo"]),
		PlainEnglishSummary:         stringFromAny(m["plainEnglishSummary"]),
		Themes:                      normalizeStringSlice(m["themes"]),
		NotableChanges:              normalizeStringSlice(m["notableChanges"]),
		Evidence:                    ev,
		ProblemsSuggestedByActivity: problems,
		FrictionSignals:             friction,
	}
}

func normalizeSynthTopProjects(v interface{}) []synthTopProject {
	if v == nil {
		return nil
	}
	arr, ok := v.([]interface{})
	if !ok {
		return nil
	}
	out := make([]synthTopProject, 0, len(arr))
	for _, el := range arr {
		m, ok := el.(map[string]interface{})
		if !ok {
			continue
		}
		ev := normalizeStringSlice(m["evidence"])
		out = append(out, synthTopProject{
			Repo:          stringFromAny(m["repo"]),
			Summary:       stringFromAny(m["summary"]),
			WhyItMatters:  stringFromAny(m["whyItMatters"]),
			ActivityCount: intFromAny(m["activityCount"]),
			Evidence:      ev,
		})
	}
	return out
}

func crossRepoSynthesisFromMap(m map[string]interface{}) crossRepoSynthesis {
	themes := normalizeStringSlice(m["dominantThemes"])
	if len(themes) == 0 {
		themes = normalizeStringSlice(m["crossCuttingThemes"])
	}
	period := stringFromAny(m["periodSummary"])
	if period == "" {
		period = stringFromAny(m["overallSummary"])
	}
	top := normalizeSynthTopProjects(m["topProjects"])
	if len(top) == 0 {
		// Legacy: no structured topProjects
		for _, r := range normalizeStringSlice(m["topRepos"]) {
			top = append(top, synthTopProject{Repo: r})
		}
	}
	concrete := stringFromAny(m["concreteEvidence"])
	if concrete == "" {
		concrete = strings.Join(normalizeStringSlice(m["concreteEvidence"]), "; ")
	}
	paraPlan := stringFromAny(m["paragraphPlan"])
	if paraPlan == "" {
		paraPlan = strings.Join(normalizeStringSlice(m["paragraphPlan"]), "; ")
	}
	lrn := normalizeStringSlice(m["learnings"])
	if w := normalizeStringSlice(m["whatChangedHowYouThink"]); len(w) > 0 {
		if len(lrn) == 0 {
			lrn = w
		} else {
			lrn = append(lrn, w...)
		}
	}
	out := crossRepoSynthesis{
		PeriodSummary:         period,
		DominantThemes:        themes,
		TopProjects:           top,
		KeyMoments:            normalizeStringSlice(m["keyMoments"]),
		ProblemsSolved:        normalizeStringSlice(m["problemsSolved"]),
		FrictionPoints:        normalizeStringSlice(m["frictionPoints"]),
		Learnings:             lrn,
		NextFocus:             normalizeStringSlice(m["nextFocus"]),
		StoryType:             stringFromAny(m["storyType"]),
		MainThread:            stringFromAny(m["mainThread"]),
		TensionOrFriction:     stringFromAny(m["tensionOrFriction"]),
		WhatChanged:           stringFromAny(m["whatChanged"]),
		NarrativeWhyItMatters: firstNonEmpty(stringFromAny(m["narrativeWhyItMatters"]), stringFromAny(m["narrative_why_it_matters"])),
		ConcreteEvidence:      concrete,
		AvoidOverstating:      stringFromAny(m["avoidOverstating"]),
		ParagraphPlan:         paraPlan,
	}
	if pm, ok := m["primaryThread"].(map[string]interface{}); ok {
		out.PrimaryThread = narrativePrimaryThreadS2{
			Repo:       stringFromAny(pm["repo"]),
			WhyPrimary: stringFromAny(pm["whyPrimary"]),
			MainWork:   stringFromAny(pm["mainWork"]),
		}
	}
	if arr, ok := m["supportingThreads"].([]interface{}); ok {
		for _, el := range arr {
			sm, ok := el.(map[string]interface{})
			if !ok {
				continue
			}
			out.SupportingThreads = append(out.SupportingThreads, narrativeSupportingThreadS2{
				Repo:         stringFromAny(sm["repo"]),
				RoleInStory:  stringFromAny(sm["roleInStory"]),
				Evidence:     normalizeStringSlice(sm["evidence"]),
				MentionStyle: stringFromAny(sm["mentionStyle"]),
			})
		}
	}
	if arr, ok := m["allReposAccountedFor"].([]interface{}); ok {
		for _, el := range arr {
			sm, ok := el.(map[string]interface{})
			if !ok {
				continue
			}
			out.AllReposAccountedFor = append(out.AllReposAccountedFor, RepoAccountedFor{
				Repo:             stringFromAny(sm["repo"]),
				Role:             stringFromAny(sm["role"]),
				MustMention:      boolFromAny(sm["mustMention"]),
				SuggestedMention: stringFromAny(sm["suggestedMention"]),
			})
		}
	}
	if nm, ok := m["narrativeArc"].(map[string]interface{}); ok {
		out.NarrativeArc = narrativeArcS2{
			WhatHappened:  stringFromAny(nm["whatHappened"]),
			WhyItMattered: stringFromAny(nm["whyItMattered"]),
			WhatChanged:   stringFromAny(nm["whatChanged"]),
			WhatComesNext: stringFromAny(nm["whatComesNext"]),
		}
	}
	out.TitleSeeds = normalizeStringSlice(m["titleSeeds"])
	out.AvoidTitlePatterns = normalizeStringSlice(m["avoidTitlePatterns"])
	return out
}

func boolFromAny(v interface{}) bool {
	switch x := v.(type) {
	case bool:
		return x
	case string:
		return strings.EqualFold(strings.TrimSpace(x), "true") || strings.TrimSpace(x) == "1"
	case float64:
		return x != 0
	default:
		return false
	}
}

var urlRedactPattern = regexp.MustCompile(`https?://[^\s"'<>]+`)
var githubPATPattern = regexp.MustCompile(`ghp_[A-Za-z0-9]{20,}`)

func redactSensitiveForLog(s string) string {
	s = urlRedactPattern.ReplaceAllString(s, "[url_redacted]")
	s = githubPATPattern.ReplaceAllString(s, "[token_redacted]")
	return s
}

func truncateForLog(s string, max int) string {
	if len(s) <= max {
		return s
	}
	return s[:max] + "…(truncated)"
}

func logStoryParseFailure(debug bool, rawResponse string, jsonBlock string, parseErr error) {
	raw := truncateForLog(rawResponse, 1500)
	jsonTrunc := truncateForLog(jsonBlock, 2000)
	if !debug {
		raw = redactSensitiveForLog(raw)
		jsonTrunc = redactSensitiveForLog(jsonTrunc)
	}
	log.Printf("katha stage3 JSON parse failure: err=%v json_extract=%q raw_response=%q", parseErr, jsonTrunc, raw)
}

func logStageParseFailure(stage string, debug bool, rawResponse string, jsonBlock string, parseErr error) {
	raw := truncateForLog(rawResponse, 1500)
	jsonTrunc := truncateForLog(jsonBlock, 2000)
	if !debug {
		raw = redactSensitiveForLog(raw)
		jsonTrunc = redactSensitiveForLog(jsonTrunc)
	}
	log.Printf("katha %s JSON parse failure: err=%v json_extract=%q raw_response=%q", stage, parseErr, jsonTrunc, raw)
}
