package main

import (
	"strings"
	"testing"
)

func TestOllamaGenerationSuggestedAction_storyIncompleteCopy(t *testing.T) {
	t.Parallel()
	msg := ollamaGenerationSuggestedAction("story_incomplete")
	low := strings.ToLower(msg)
	if strings.Contains(low, "opening") || strings.Contains(low, "narrative summary") {
		t.Fatalf("copy should not frame opening or narrative summary as required: %q", msg)
	}
}
