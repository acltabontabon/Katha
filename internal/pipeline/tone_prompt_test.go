package pipeline

import (
	"strings"
	"testing"
)

func TestNarrativeSystemPrompt_ReflectiveJournalVoice(t *testing.T) {
	s := narrativeSystemPrompt("BASE WRITER", "Stage 3: do the thing.")
	if !strings.Contains(s, "reflective") {
		t.Fatalf("expected reflective in prompt, got:\n%s", s)
	}
	if !strings.Contains(s, "BASE WRITER") || !strings.Contains(s, "Stage 3:") {
		t.Fatalf("missing base or stage instruction:\n%s", s)
	}
}
