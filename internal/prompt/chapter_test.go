package prompt

import (
	"strings"
	"testing"

	"github.com/acltabontabon/katha/internal/domain"
)

func TestBuildChapterUserPrompt(t *testing.T) {
	material := domain.ChapterMaterial{
		Thread: domain.MaterialThread{Label: "Thread", Summary: "Summary"},
	}

	prompt := BuildChapterUserPrompt("Jan 2024", "chapter", material)
	if !strings.Contains(prompt, "Writing mode: chapter") {
		t.Errorf("prompt missing writing mode")
	}
	if !strings.Contains(prompt, "Jan 2024") {
		t.Errorf("prompt missing range label")
	}
	// Stateless contract: prompt must not embed any previous-chapter context.
	for _, banned := range []string{"recentTitles", "recentClosingLines", "recentArchiveHints", "Chapter number"} {
		if strings.Contains(prompt, banned) {
			t.Errorf("prompt should not contain %q (stateless contract)", banned)
		}
	}
}

func TestBuildChapterUserPromptWithBrief(t *testing.T) {
	material := domain.ChapterMaterial{}
	briefBlock := "This is a year brief block"

	prompt := BuildChapterUserPromptWithBrief("2024", "year_to_date", material, briefBlock)
	if !strings.Contains(prompt, briefBlock) {
		t.Errorf("prompt missing brief block")
	}
}

func TestBuildChapterUserPrompt_closingLineRulesQuality(t *testing.T) {
	material := domain.ChapterMaterial{
		Thread: domain.MaterialThread{Label: "Katha", Summary: "Local writer setup"},
	}
	p := BuildChapterUserPrompt("Jan 2024", "chapter", material)
	if !strings.Contains(p, "28 words") || !strings.Contains(p, "10") {
		t.Errorf("expected closingLine word band in prompt")
	}
	if !strings.Contains(p, "margin-note") {
		t.Errorf("expected closingLine margin-note intent in prompt")
	}
	if !strings.Contains(p, "blunt lesson") || !strings.Contains(p, "future-self note") {
		t.Errorf("expected allowed closingLine styles in prompt")
	}
	if !strings.Contains(p, "because") || !strings.Contains(p, "when") {
		t.Errorf("expected concrete hinge examples in closingLine rules")
	}
}
