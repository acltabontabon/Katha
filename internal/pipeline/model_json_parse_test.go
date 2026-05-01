package pipeline

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestParseModelJSONFromOllamaHTTPBody_nestedResponse(t *testing.T) {
	t.Parallel()
	inner := `{"title":"Hi","opening":"First sentence about work. Second sentence with r/a detail.","keyMoments":[],"problemsSolved":[],"frictionPoints":[],"learnings":[],"performanceReviewNotes":[],"nextChapter":[],"themes":[],"topProjects":[]}`
	env := map[string]any{"model": "qwen", "response": inner, "done": true}
	body, err := json.Marshal(env)
	if err != nil {
		t.Fatal(err)
	}
	m, err := ParseModelJSONFromOllamaHTTPBody(body)
	if err != nil {
		t.Fatal(err)
	}
	if stringFromAny(m["title"]) != "Hi" {
		t.Fatalf("title: %#v", m["title"])
	}
}

func TestParseModelJSONFromModelText_redactedThinkingAndFence(t *testing.T) {
	t.Parallel()
	raw := "<think>\nx\n</think>\n```json\n" + `{"repo":"a/b","plainEnglishSummary":"Shipped.","themes":[],"notableChanges":[],"problemsSuggestedByActivity":[],"frictionSignals":[],"evidence":[]}` + "\n```\ntrailing prose"
	m, err := ParseModelJSONFromModelText(raw)
	if err != nil {
		t.Fatal(err)
	}
	if stringFromAny(m["repo"]) != "a/b" {
		t.Fatalf("repo: %#v", m["repo"])
	}
}

func TestParseModelJSONFromModelText_escapedQuotes(t *testing.T) {
	t.Parallel()
	raw := `{"title":"Say \"hello\"","opening":"First sentence about work. Second sentence with r/a detail.","keyMoments":[],"problemsSolved":[],"frictionPoints":[],"learnings":[],"performanceReviewNotes":[],"nextChapter":[],"themes":[],"topProjects":[]}`
	m, err := ParseModelJSONFromModelText(raw)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(stringFromAny(m["title"]), "hello") {
		t.Fatalf("title: %q", stringFromAny(m["title"]))
	}
}

func TestParseModelJSONFromOllamaHTTPBody_invalidEnvelope(t *testing.T) {
	t.Parallel()
	_, err := ParseModelJSONFromOllamaHTTPBody([]byte(`not json`))
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestParseModelJSONFromOllamaHTTPBody_missingResponse(t *testing.T) {
	t.Parallel()
	_, err := ParseModelJSONFromOllamaHTTPBody([]byte(`{"done":true}`))
	if err == nil || !strings.Contains(err.Error(), "response") {
		t.Fatalf("got %v", err)
	}
}

func TestJSONParseError_wrapsCause(t *testing.T) {
	t.Parallel()
	_, err := ParseModelJSONFromModelText(`{"title":}`)
	if err == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(strings.ToLower(err.Error()), "json") {
		t.Fatalf("expected json in error: %v", err)
	}
}
