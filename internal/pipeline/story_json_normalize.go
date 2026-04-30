package pipeline

import (
	"encoding/json"
	"fmt"
	"log"
	"regexp"
	"sort"
	"strconv"
	"strings"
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

func normalizeTopProjects(v interface{}) []finalTopProject {
	if v == nil {
		return nil
	}
	switch x := v.(type) {
	case []interface{}:
		out := make([]finalTopProject, 0, len(x))
		for _, el := range x {
			m, ok := el.(map[string]interface{})
			if !ok {
				continue
			}
			wh := stringFromAny(m["whatHappened"])
			su := stringFromAny(m["summary"])
			out = append(out, finalTopProject{
				Repo:            stringFromAny(m["repo"]),
				Summary:         firstNonEmpty(su, wh),
				WhatHappened:    wh,
				WhyItMattered:   stringFromAny(m["whyItMattered"]),
				EvidenceCommits: normalizeStringSlice(m["evidenceCommits"]),
				ActivityCount:   intFromAny(m["activityCount"]),
				Themes:          normalizeStringSlice(m["themes"]),
			})
		}
		return out
	case map[string]interface{}:
		wh := stringFromAny(x["whatHappened"])
		su := stringFromAny(x["summary"])
		return []finalTopProject{
			{
				Repo:            stringFromAny(x["repo"]),
				Summary:         firstNonEmpty(su, wh),
				WhatHappened:    wh,
				WhyItMattered:   stringFromAny(x["whyItMattered"]),
				EvidenceCommits: normalizeStringSlice(x["evidenceCommits"]),
				ActivityCount:   intFromAny(x["activityCount"]),
				Themes:          normalizeStringSlice(x["themes"]),
			},
		}
	default:
		return nil
	}
}

func normalizeEvidence(v interface{}) []modelEvidence {
	if v == nil {
		return nil
	}
	arr, ok := v.([]interface{})
	if !ok {
		return nil
	}
	out := make([]modelEvidence, 0, len(arr))
	for _, el := range arr {
		m, ok := el.(map[string]interface{})
		if !ok {
			continue
		}
		out = append(out, modelEvidence{
			Label: stringFromAny(m["label"]),
			Repo:  stringFromAny(m["repo"]),
			Type:  stringFromAny(m["type"]),
			URL:   stringFromAny(m["url"]),
		})
	}
	return out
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

func finalStoryDraftFromMap(m map[string]interface{}) finalStoryDraft {
	openingText, openingEv := splitAnchoredField(m["opening"])
	summaryText, _ := splitAnchoredField(m["summary"])
	km, kme := normalizeAnchoredStrings(m["keyMoments"])
	ps, pse := normalizeAnchoredStrings(m["problemsSolved"])
	fp, fe := normalizeAnchoredStrings(m["frictionPoints"])
	lr, le := normalizeAnchoredStrings(m["learnings"])
	pr, pe := normalizeAnchoredStrings(m["performanceReviewNotes"])
	return finalStoryDraft{
		Title:                  stringFromAny(m["title"]),
		Summary:                summaryText,
		Opening:                openingText,
		OpeningEvidence:        openingEv,
		Narrative:              stringFromAny(m["narrative"]),
		TopProjects:            normalizeTopProjects(m["topProjects"]),
		Workstreams:            normalizeStringSlice(m["workstreams"]),
		KeyMoments:             km,
		KeyMomentsEvidence:     kme,
		ProblemsSolved:         ps,
		ProblemsSolvedEvidence: pse,
		FrictionPoints:         fp,
		FrictionEvidence:       fe,
		Learnings:              lr,
		LearningsEvidence:      le,
		PerformanceReviewNotes: pr,
		PerformanceEvidence:    pe,
		NextChapter:            normalizeStringSlice(m["nextChapter"]),
		Themes:                 normalizeStringSlice(m["themes"]),
		Evidence:               normalizeEvidence(m["evidence"]),
	}
}

func repoInterpretationFromMap(m map[string]interface{}) repoInterpretation {
	return repoInterpretation{
		Repo:                   stringFromAny(m["repo"]),
		PlainEnglishSummary:    stringFromAny(m["plainEnglishSummary"]),
		Themes:                 normalizeStringSlice(m["themes"]),
		NotableChanges:         normalizeStringSlice(m["notableChanges"]),
		EvidenceCommitMessages: normalizeStringSlice(m["evidenceCommitMessages"]),
		PossibleProblemsSolved: normalizeStringSlice(m["possibleProblemsSolved"]),
		PossibleFriction:       normalizeStringSlice(m["possibleFriction"]),
	}
}

func crossRepoSynthesisFromMap(m map[string]interface{}) crossRepoSynthesis {
	themes := normalizeStringSlice(m["crossCuttingThemes"])
	if len(themes) == 0 {
		themes = normalizeStringSlice(m["dominantThemes"])
	}
	return crossRepoSynthesis{
		OverallSummary:     stringFromAny(m["overallSummary"]),
		CrossCuttingThemes: themes,
		TopRepos:           normalizeStringSlice(m["topRepos"]),
		Workstreams:        normalizeStringSlice(m["workstreams"]),
		KeyMoments:         normalizeStringSlice(m["keyMoments"]),
		ProblemsSolved:     normalizeStringSlice(m["problemsSolved"]),
		FrictionPoints:     normalizeStringSlice(m["frictionPoints"]),
		Learnings:          normalizeStringSlice(m["learnings"]),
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
