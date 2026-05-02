package pipeline

import (
	"errors"
	"strings"
	"testing"
)

func TestExtractJSONCandidateAllowIncomplete_BalancedReturnsComplete(t *testing.T) {
	in := "noise before\n```json\n{\"a\":1}\n```\ntrailing"
	cand, complete := ExtractJSONCandidateAllowIncomplete(in)
	if !complete {
		t.Fatalf("expected complete=true for balanced JSON, got false (cand=%q)", cand)
	}
	if cand != "{\"a\":1}" {
		t.Fatalf("expected balanced candidate, got %q", cand)
	}
}

func TestExtractJSONCandidateAllowIncomplete_UnclosedReturnsIncomplete(t *testing.T) {
	in := `prefix {"chapter":{"title":"x","body":["one"`
	cand, complete := ExtractJSONCandidateAllowIncomplete(in)
	if complete {
		t.Fatalf("expected complete=false for unclosed JSON")
	}
	if !strings.HasPrefix(cand, "{") {
		t.Fatalf("expected candidate starting with '{', got %q", cand)
	}
	if !strings.Contains(cand, `"title":"x"`) {
		t.Fatalf("expected candidate to preserve content, got %q", cand)
	}
}

func TestExtractJSONCandidateAllowIncomplete_NoJSON(t *testing.T) {
	in := "this is just prose"
	cand, complete := ExtractJSONCandidateAllowIncomplete(in)
	if complete || cand != "" {
		t.Fatalf("expected empty/false for no-JSON input, got cand=%q complete=%v", cand, complete)
	}
}

func TestIsStructuralJSONError(t *testing.T) {
	cases := []struct {
		err  error
		want bool
	}{
		{errors.New("unclosed JSON object or array"), true},
		{errors.New("unexpected end of JSON input"), true},
		{errors.New("unterminated string literal"), true},
		{errors.New("unbalanced JSON delimiters"), true},
		{errors.New("invalid character at position 12"), false},
		{errors.New("carryForward must be version 2"), false},
		{nil, false},
	}
	for _, tc := range cases {
		got := IsStructuralJSONError(tc.err)
		if got != tc.want {
			t.Fatalf("IsStructuralJSONError(%v)=%v want %v", tc.err, got, tc.want)
		}
	}
}
