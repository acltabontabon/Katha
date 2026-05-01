package pipeline

import (
	"encoding/json"
	"strings"
	"testing"
)

// Never json.Unmarshal the full Ollama HTTP body as stage output: decode the envelope first,
// then parse the "response" field as stage JSON.
func TestParseOllamaGenerateEnvelope_extractsResponseField(t *testing.T) {
	t.Parallel()
	long := strings.Repeat("x", 2500)
	inner := map[string]string{"summary": "ok", "pad": long}
	innerJSON, err := json.Marshal(inner)
	if err != nil {
		t.Fatal(err)
	}
	envelope := map[string]any{
		"model":    "qwen3:8b",
		"response": string(innerJSON),
		"done":     true,
	}
	body, err := json.Marshal(envelope)
	if err != nil {
		t.Fatal(err)
	}
	got, err := ParseOllamaGenerateEnvelope(body)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(got, `"summary":"ok"`) {
		prefixLen := 80
		if len(got) < prefixLen {
			prefixLen = len(got)
		}
		t.Fatalf("expected inner JSON in response field, got len=%d prefix=%q", len(got), got[:prefixLen])
	}
	var m map[string]string
	if err := json.Unmarshal([]byte(got), &m); err != nil {
		t.Fatalf("stage parse of response field: %v", err)
	}
	if m["summary"] != "ok" {
		t.Fatalf("unexpected decoded summary: %q", m["summary"])
	}
}

func TestParseModelJSONFromOllamaHTTPBody_fullEnvelope(t *testing.T) {
	t.Parallel()
	innerObj := map[string]interface{}{
		"repo": "acme/z", "plainEnglishSummary": "Did work.", "themes": []string{},
		"notableChanges": []string{}, "problemsSuggestedByActivity": []string{}, "frictionSignals": []string{}, "evidence": []string{},
	}
	innerJSON, err := json.Marshal(innerObj)
	if err != nil {
		t.Fatal(err)
	}
	body, err := json.Marshal(map[string]any{"response": string(innerJSON), "done": true})
	if err != nil {
		t.Fatal(err)
	}
	m, err := ParseModelJSONFromOllamaHTTPBody(body)
	if err != nil {
		t.Fatal(err)
	}
	if stringFromAny(m["repo"]) != "acme/z" {
		t.Fatalf("got %#v", m)
	}
}
