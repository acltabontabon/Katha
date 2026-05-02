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
	out := buildChapterUserPrompt("APR 1 - APR 7, 2026", "chapter", 3, mat, []string{"Earlier title"}, []string{"earlier closing"}, nil)
	if !strings.Contains(out, "APR 1") || !strings.Contains(out, "Chapter number: 3") {
		t.Fatalf("missing range header: %q", out)
	}
	if !strings.Contains(out, "acme/api") || !strings.Contains(out, "rate limiting polish") {
		t.Fatalf("material JSON not embedded: %q", out)
	}
	if !strings.Contains(out, `Return JSON with key "chapter" only`) {
		t.Fatalf("rules block missing: %q", out)
	}
	if !strings.Contains(out, "carryForward") || !strings.Contains(out, "version") {
		t.Fatalf("carryForward v2 rules missing: %q", out)
	}
	if !strings.Contains(out, "whatMovedForward") || !strings.Contains(out, "whyItMattered") {
		t.Fatalf("expected chapter-mode work memory fields: %q", out)
	}
	if !strings.Contains(out, "manager summary") || !strings.Contains(out, "performance review") {
		t.Fatalf("expected banned HR phrasing in carryForward rules: %q", out)
	}
}
