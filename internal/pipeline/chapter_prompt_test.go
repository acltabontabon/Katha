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
	if !strings.Contains(out, `Return JSON with keys "chapter" and "material"`) {
		t.Fatalf("rules block missing: %q", out)
	}
}
