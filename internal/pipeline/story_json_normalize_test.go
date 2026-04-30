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

func TestParseModelOutput_TrailingCommaRepair(t *testing.T) {
	t.Parallel()
	raw := `{"title":"T","subtitle":"S.","opening":"First sentence here with enough length. Second sentence with r/a detail.","keyMoments":[],"problemsSolved":[],"frictionPoints":[],"learnings":[],"performanceReviewNotes":[],"nextChapter":[],"themes":[],"topProjects":[{"repo":"r/a","summary":"x","whyItMatters":"y","activityCount":0,"evidence":[]},],}`
	out, err := parseModelOutput(raw, true)
	if err != nil {
		t.Fatal(err)
	}
	if out.Title != "T" || len(out.TopProjects) != 1 {
		t.Fatalf("got %#v err=%v", out, err)
	}
}

func TestNormalizeTopProjects_StringEntries(t *testing.T) {
	t.Parallel()
	raw := `{"title":"T","subtitle":"S","opening":"A. B.","topProjects":["acme/api — ship auth flow", "acme/web — tighten validation"],"keyMoments":[],"problemsSolved":[],"frictionPoints":[],"learnings":[],"performanceReviewNotes":[],"nextChapter":[],"themes":[]}`
	out, err := parseModelOutput(raw, true)
	if err != nil {
		t.Fatal(err)
	}
	if len(out.TopProjects) != 2 || out.TopProjects[0].Repo != "acme/api" || out.TopProjects[1].Repo != "acme/web" {
		t.Fatalf("topProjects: %#v", out.TopProjects)
	}
}

func TestParseModelOutput_MinimalValid(t *testing.T) {
	t.Parallel()
	raw := `{"title":"T","subtitle":"One-line subtitle.","opening":"First sentence about real work. Second sentence with repo/name detail.","keyMoments":[],"problemsSolved":[],"frictionPoints":[],"learnings":[],"performanceReviewNotes":[],"nextChapter":[],"themes":[],"topProjects":[]}`
	out, err := parseModelOutput(raw, true)
	if err != nil {
		t.Fatal(err)
	}
	if out.Subtitle != "One-line subtitle." {
		t.Fatalf("subtitle: %q", out.Subtitle)
	}
}

func TestParseModelOutput_TopProjectsThemesAsString(t *testing.T) {
	t.Parallel()
	raw := `{"title":"T","subtitle":"S","opening":"First. Second.","topProjects":[{"repo":"r/a","summary":"x","whyItMatters":"y","activityCount":3,"themes":"single"}],"keyMoments":[],"problemsSolved":[],"frictionPoints":[],"learnings":[],"performanceReviewNotes":[],"nextChapter":[],"themes":[]}`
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
	raw := `{"repo":"acme/api","plainEnglishSummary":"worked on reliability","themes":["stability"],"notableChanges":{"one":"retry queue","two":"timeout handling"},"evidence":["fix: timeout"],"problemsSuggestedByActivity":[],"frictionSignals":[]}`
	out, err := parseRepoInterpretation(raw, true)
	if err != nil {
		t.Fatal(err)
	}
	if len(out.NotableChanges) != 2 {
		t.Fatalf("notableChanges: %#v", out.NotableChanges)
	}
	if len(out.Evidence) != 1 {
		t.Fatalf("evidence: %#v", out.Evidence)
	}
}

func TestParseCrossRepoSynthesis_PeriodSummary(t *testing.T) {
	t.Parallel()
	raw := `{"periodSummary":"solid sprint","dominantThemes":["reliability"],"topProjects":[{"repo":"acme/api","summary":"api work","whyItMatters":"stability","activityCount":3,"evidence":["fix: timeout"]}],"keyMoments":[],"problemsSolved":[],"frictionPoints":[],"learnings":[],"nextFocus":[]}`
	out, err := parseCrossRepoSynthesis(raw, true)
	if err != nil {
		t.Fatal(err)
	}
	if out.PeriodSummary != "solid sprint" {
		t.Fatalf("periodSummary: %q", out.PeriodSummary)
	}
	if len(out.DominantThemes) != 1 || out.DominantThemes[0] != "reliability" {
		t.Fatalf("dominantThemes: %#v", out.DominantThemes)
	}
	if len(out.TopProjects) != 1 || out.TopProjects[0].Repo != "acme/api" {
		t.Fatalf("topProjects: %#v", out.TopProjects)
	}
}

func TestFinalStoryDraftFromMap_AnchoredKeyMoments(t *testing.T) {
	t.Parallel()
	m := map[string]interface{}{
		"title": "T", "subtitle": "Sub", "summary": "S", "opening": "O",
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
		"title": "T", "subtitle": "St", "summary": "S", "opening": "O",
		"keyMoments": []interface{}{},
	}
	b, _ := json.Marshal(m)
	var decoded map[string]interface{}
	_ = json.Unmarshal(b, &decoded)
	out := finalStoryDraftFromMap(decoded)
	if out.Subtitle != "St" {
		t.Fatalf("got subtitle %#v", out.Subtitle)
	}
}
