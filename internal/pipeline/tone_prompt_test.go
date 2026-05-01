package pipeline

import (
	"strings"
	"testing"

	"Katha/internal/domain"
)

func TestNarrativeSystemPrompt_ReflectiveContainsIntrospective(t *testing.T) {
	s := narrativeSystemPrompt("BASE WRITER", "Stage 3: do the thing.", domain.ToneReflective)
	if !strings.Contains(s, "introspective") {
		t.Fatalf("expected introspective in prompt, got:\n%s", s)
	}
	if !strings.Contains(s, "BASE WRITER") || !strings.Contains(s, "Stage 3:") {
		t.Fatalf("missing base or stage instruction:\n%s", s)
	}
}
