package pipeline

import (
	"strings"
	"testing"
)

func TestExtractJSONObject_stripsThinkBlock(t *testing.T) {
	t.Parallel()
	raw := "<think>\nreasoning here\n</think>\n\n" + `{"repo":"acme/a","plainEnglishSummary":"Shipped fixes.","themes":[],"notableChanges":[],"problemsSuggestedByActivity":[],"frictionSignals":[],"evidence":[]}`
	got, err := extractJSONObject(raw)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(got, `"repo":"acme/a"`) {
		t.Fatalf("expected repo in JSON, got %q", got)
	}
}

func TestExtractJSONObject_stripsThinkingFence(t *testing.T) {
	t.Parallel()
	raw := "```thinking\nplanning...\n```\n\n{\"repo\":\"r/x\",\"plainEnglishSummary\":\"Work happened.\"}"
	got, err := extractJSONObject(raw)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(got, `"repo":"r/x"`) {
		t.Fatalf("expected repo in JSON, got %q", got)
	}
}

func TestExtractJSON_markdownJsonFence(t *testing.T) {
	t.Parallel()
	raw := "```json\n{\"a\":1,\"b\":\"brace } in string\"}\n```"
	got, err := extractJSON(raw)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(got, `"a":1`) || !strings.Contains(got, "brace } in string") {
		t.Fatalf("expected parsed object, got %q", got)
	}
}

func TestExtractJSONObject_plainJSON(t *testing.T) {
	t.Parallel()
	raw := `{"summary":"x","themes":["a"]}`
	got, err := extractJSONObject(raw)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(got, `"summary":"x"`) || !strings.Contains(got, `"themes":["a"]`) {
		t.Fatalf("got %q", got)
	}
}

func TestExtractJSONObject_markdownFencedJSON(t *testing.T) {
	t.Parallel()
	raw := "```json\n{\"summary\":\"x\",\"themes\":[\"a\"]}\n```"
	got, err := extractJSONObject(raw)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(got, `"summary":"x"`) {
		t.Fatalf("got %q", got)
	}
}

func TestExtractJSONObject_rejectsJSONArray(t *testing.T) {
	t.Parallel()
	raw := `[1,2,3]`
	_, err := extractJSONObject(raw)
	if err == nil {
		t.Fatal("expected error for JSON array when object required")
	}
}

func TestExtractJSONFromModelOutput_firstArray(t *testing.T) {
	t.Parallel()
	raw := `here is [1,2]`
	got, _, err := extractJSONFromModelOutput(raw)
	if err != nil {
		t.Fatal(err)
	}
	if got != `[1,2]` {
		t.Fatalf("want [1,2], got %q", got)
	}
}
