package pipeline

import (
	"encoding/json"
	"testing"
)

func TestNormalizeStringSlice_String(t *testing.T) {
	t.Parallel()
	got := normalizeStringSlice("solo")
	if len(got) != 1 || got[0] != "solo" {
		t.Fatalf("got %#v", got)
	}
}

func TestNormalizeStringSlice_ObjectAsMap(t *testing.T) {
	t.Parallel()
	input := map[string]interface{}{
		"payments": "hardening retries",
		"auth":     "session refresh",
	}
	got := normalizeStringSlice(input)
	if len(got) != 2 {
		t.Fatalf("expected 2 entries, got %#v", got)
	}
}

func TestParseModelOutput_WorkstreamsAsObject(t *testing.T) {
	t.Parallel()
	raw := `{"title":"T","summary":"S","opening":"O","narrative":"N","workstreams":{"a":"one","b":"two"},"keyMoments":[],"problemsSolved":[],"frictionPoints":[],"learnings":[],"performanceReviewNotes":[],"nextChapter":[],"themes":[],"topProjects":[],"evidence":[]}`
	out, err := parseModelOutput(raw, true)
	if err != nil {
		t.Fatal(err)
	}
	if len(out.Workstreams) != 2 {
		t.Fatalf("workstreams: %#v", out.Workstreams)
	}
}

func TestParseModelOutput_WorkstreamsAsString(t *testing.T) {
	t.Parallel()
	raw := `{"title":"T","summary":"S","opening":"O","workstreams":"only repo","keyMoments":null,"problemsSolved":[],"frictionPoints":[],"learnings":[],"performanceReviewNotes":[],"nextChapter":"one item","themes":[],"topProjects":[],"evidence":[]}`
	out, err := parseModelOutput(raw, true)
	if err != nil {
		t.Fatal(err)
	}
	if len(out.Workstreams) != 1 || out.Workstreams[0] != "only repo" {
		t.Fatalf("workstreams: %#v", out.Workstreams)
	}
	if len(out.NextChapter) != 1 {
		t.Fatalf("nextChapter: %#v", out.NextChapter)
	}
}

func TestParseModelOutput_TopProjectsThemesAsString(t *testing.T) {
	t.Parallel()
	raw := `{"title":"T","summary":"S","opening":"O","topProjects":[{"repo":"r/a","summary":"x","activityCount":3,"themes":"single"}],"workstreams":[],"keyMoments":[],"problemsSolved":[],"frictionPoints":[],"learnings":[],"performanceReviewNotes":[],"nextChapter":[],"themes":[],"evidence":[]}`
	out, err := parseModelOutput(raw, true)
	if err != nil {
		t.Fatal(err)
	}
	if len(out.TopProjects) != 1 || len(out.TopProjects[0].Themes) != 1 {
		t.Fatalf("themes: %#v", out.TopProjects)
	}
}

func TestParseRepoInterpretation_NotableChangesObject(t *testing.T) {
	t.Parallel()
	raw := `{"repo":"acme/api","plainEnglishSummary":"worked on reliability","themes":["stability"],"notableChanges":{"one":"retry queue","two":"timeout handling"},"evidenceCommitMessages":["fix: timeout"],"possibleProblemsSolved":[],"possibleFriction":[]}`
	out, err := parseRepoInterpretation(raw, true)
	if err != nil {
		t.Fatal(err)
	}
	if len(out.NotableChanges) != 2 {
		t.Fatalf("notableChanges: %#v", out.NotableChanges)
	}
}

func TestParseCrossRepoSynthesis_WorkstreamsString(t *testing.T) {
	t.Parallel()
	raw := `{"overallSummary":"solid sprint","crossCuttingThemes":["reliability"],"topRepos":["acme/api"],"workstreams":"api stability","keyMoments":[],"problemsSolved":[],"frictionPoints":[],"learnings":[]}`
	out, err := parseCrossRepoSynthesis(raw, true)
	if err != nil {
		t.Fatal(err)
	}
	if len(out.Workstreams) != 1 || out.Workstreams[0] != "api stability" {
		t.Fatalf("workstreams: %#v", out.Workstreams)
	}
	if len(out.CrossCuttingThemes) != 1 || out.CrossCuttingThemes[0] != "reliability" {
		t.Fatalf("crossCuttingThemes: %#v", out.CrossCuttingThemes)
	}
}

func TestFinalStoryDraftFromMap_AnchoredKeyMoments(t *testing.T) {
	t.Parallel()
	m := map[string]interface{}{
		"title": "T", "summary": "S", "opening": "O", "narrative": "N",
		"keyMoments": []interface{}{
			map[string]interface{}{"text": "Shipped auth", "evidence": []interface{}{"feat: oauth"}},
		},
		"problemsSolved":         []interface{}{},
		"frictionPoints":         []interface{}{},
		"learnings":              []interface{}{},
		"performanceReviewNotes": []interface{}{},
		"nextChapter":            []interface{}{"a", "b"},
		"themes":                 []interface{}{},
		"topProjects":            []interface{}{},
		"evidence":               []interface{}{},
		"workstreams":            []interface{}{},
	}
	out := finalStoryDraftFromMap(m)
	if len(out.KeyMoments) != 1 || out.KeyMoments[0] != "Shipped auth" {
		t.Fatalf("keyMoments: %#v", out.KeyMoments)
	}
	if len(out.KeyMomentsEvidence) != 1 || len(out.KeyMomentsEvidence[0]) != 1 {
		t.Fatalf("keyMomentsEvidence: %#v", out.KeyMomentsEvidence)
	}
}

func TestFinalStoryDraftFromMap_JSONRoundTrip(t *testing.T) {
	t.Parallel()
	m := map[string]interface{}{
		"title": "T", "summary": "S", "opening": "O",
		"workstreams": []interface{}{"a", map[string]interface{}{"label": "b"}},
	}
	b, _ := json.Marshal(m)
	var decoded map[string]interface{}
	_ = json.Unmarshal(b, &decoded)
	out := finalStoryDraftFromMap(decoded)
	if len(out.Workstreams) != 2 {
		t.Fatalf("got %#v", out.Workstreams)
	}
}
