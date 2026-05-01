package pipeline

import (
	"strings"
	"testing"
)

func TestActionableReasons_ExcludesWarnings(t *testing.T) {
	t.Parallel()
	r := StoryValidationResult{
		FatalErrors:      []string{"fatal"},
		RepairableIssues: []string{"repair"},
		Warnings:         []string{"missing highlights", "missing notesForLater"},
	}
	ar := r.ActionableReasons()
	if len(ar) != 2 {
		t.Fatalf("expected 2 actionable, got %d: %v", len(ar), ar)
	}
	for _, s := range ar {
		if strings.Contains(s, "missing") {
			t.Fatalf("warnings must not appear in actionable: %q", s)
		}
	}
}

func TestBuildSupportingSections_BackfillsHighlightsWhenCommitMessagesShort(t *testing.T) {
	t.Parallel()
	var g OllamaJournalGenerator
	d := &finalStoryDraft{}
	inv := []RepoInventoryEntry{{
		RepoName:          "owner/katha",
		TopCommitMessages: []string{"feat: add retry handler for flaky webhooks"},
	}}
	g.buildSupportingSections(d, inv, crossRepoSynthesis{})
	if len(d.KeyMoments) == 0 {
		t.Fatalf("expected keyMoments backfill for short commit message, got %#v", d.KeyMoments)
	}
}

func TestBuildSupportingSections_FallsBackToThemesWhenNoCommits(t *testing.T) {
	t.Parallel()
	var g OllamaJournalGenerator
	d := &finalStoryDraft{}
	inv := []RepoInventoryEntry{{
		RepoName:          "owner/katha",
		TopCommitMessages: nil,
		DetectedThemes:    []string{"reliability tuning"},
	}}
	g.buildSupportingSections(d, inv, crossRepoSynthesis{})
	if len(d.KeyMoments) == 0 {
		t.Fatalf("expected theme fallback highlight, got %#v", d.KeyMoments)
	}
}
