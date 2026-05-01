package pipeline

import (
	"encoding/json"
	"strings"
)

// buildNarrativeTraceMap assembles developer-only JSON for GenerationDiagnostics.NarrativeTrace.
func buildNarrativeTraceMap(
	inv []RepoInventoryEntry,
	storyType string,
	s2 crossRepoSynthesis,
	draft finalStoryDraft,
	selectedTitle string,
	recentCompared []string,
	missingBefore, missingAfter []string,
	coverageRepairApplied bool,
) map[string]interface{} {
	active := RepoNamesFromInventory(inv)
	var primary, supporting, minor []string
	for _, e := range inv {
		switch e.Role {
		case RepoRolePrimary:
			primary = append(primary, e.RepoName)
		case RepoRoleSupporting:
			supporting = append(supporting, e.RepoName)
		case RepoRoleMinor:
			minor = append(minor, e.RepoName)
		}
	}
	mentioned := reposMentionedInDraft(inv, draft)
	out := map[string]interface{}{
		"activeReposCount":          len(active),
		"activeRepos":               active,
		"repoInventory":             inv,
		"primaryRepo":               strings.Join(primary, ","),
		"supportingRepos":           supporting,
		"minorRepos":                minor,
		"storyType":                 storyType,
		"reposMentionedInStory":     mentioned,
		"missingReposBeforeRepair":  missingBefore,
		"missingReposAfterRepair":   missingAfter,
		"repoCoverageRepairApplied": coverageRepairApplied,
		"recentTitlesCompared":      recentCompared,
		"selectedTitle":             strings.TrimSpace(selectedTitle),
		"titleSimilarityWarning":    "",
		"styleWarnings":             []string(nil),
	}
	if len(s2.TitleSeeds) > 0 {
		out["titleSeedsFromStage2"] = s2.TitleSeeds
	}
	return out
}

// mergeNarrativeTraceStyleWarnings copies style warnings into an existing trace JSON blob.
// BuildStage3NarrativeTraceBytes finalizes developer diagnostics after Stage 3.
func BuildStage3NarrativeTraceBytes(inv []RepoInventoryEntry, st string, s2 crossRepoSynthesis, d finalStoryDraft, recent []string, missBefore []string, coverageRepair bool, style []string, titleWarn string) json.RawMessage {
	missAfter := missingReposInDraft(inv, d)
	m := buildNarrativeTraceMap(inv, st, s2, d, d.Title, recent, missBefore, missAfter, coverageRepair)
	b, err := json.Marshal(m)
	if err != nil {
		return nil
	}
	return mergeNarrativeTraceStyleWarnings(b, style, titleWarn)
}

func mergeNarrativeTraceStyleWarnings(trace json.RawMessage, style []string, titleWarn string) json.RawMessage {
	var m map[string]interface{}
	if len(trace) == 0 {
		m = map[string]interface{}{}
	} else if err := json.Unmarshal(trace, &m); err != nil {
		m = map[string]interface{}{}
	}
	if len(style) > 0 {
		m["styleWarnings"] = style
	}
	if strings.TrimSpace(titleWarn) != "" {
		m["titleSimilarityWarning"] = titleWarn
	}
	b, err := json.Marshal(m)
	if err != nil {
		return trace
	}
	return b
}
