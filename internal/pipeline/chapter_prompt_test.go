package pipeline

import (
	"strings"
	"testing"

	"Katha/internal/domain"
)

func TestBuildChapterUserPrompt_IncludesRangeMaterialAndRules(t *testing.T) {
	mat := domain.ChapterMaterial{
		Fragments: []domain.MaterialFragment{
			{Source: "acme/api", Label: "api", Details: []string{"rate limiting polish"}},
		},
		Thread: domain.MaterialThread{Label: "Boundary care", Summary: "I circled the same edges all week."},
	}
	out := buildChapterUserPrompt("CHAPTER · APR 1 - APR 7, 2026", "chapter", 3, mat, []string{"Earlier title"}, []string{"earlier closing"}, nil)
	if !strings.Contains(out, "CHAPTER") || !strings.Contains(out, "Chapter number: 3") {
		t.Fatalf("missing range header: %q", out)
	}
	if !strings.Contains(out, "acme/api") || !strings.Contains(out, "rate limiting polish") {
		t.Fatalf("material JSON not embedded: %q", out)
	}
	if !strings.Contains(out, `Return JSON with key "chapter" only`) {
		t.Fatalf("rules block missing: %q", out)
	}
	if !strings.Contains(out, "carryForward") {
		t.Fatalf("carryForward rules missing: %q", out)
	}
	if !strings.Contains(out, "optional") {
		t.Fatalf("expected optional carryForward fields mentioned: %q", out)
	}
	if !strings.Contains(out, "still felt preparatory") || !strings.Contains(out, "local enhancements") {
		t.Fatalf("expected tightened carryForward summary/nextThread guidance: %q", out)
	}
	if !strings.Contains(out, "Team service-based") || !strings.Contains(out, "Graph view modes") {
		t.Fatalf("expected tightened carryForward evidence guidance: %q", out)
	}
}
