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
	recentTitles := []string{"Title 1"}
	recentClosing := []string{"Closing 1"}
	recentHints := []string{"Hint 1"}

	prompt := BuildChapterUserPrompt("Jan 2024", "chapter", 1, material, recentTitles, recentClosing, recentHints)
	if !strings.Contains(prompt, "Chapter number: 1") {
		t.Errorf("prompt missing chapter number")
	}
	if !strings.Contains(prompt, "Writing mode: chapter") {
		t.Errorf("prompt missing writing mode")
	}
	if !strings.Contains(prompt, "Jan 2024") {
		t.Errorf("prompt missing range label")
	}
}

func TestBuildChapterUserPromptWithBrief(t *testing.T) {
	material := domain.ChapterMaterial{}
	briefBlock := "This is a year brief block"

	prompt := BuildChapterUserPromptWithBrief("2024", "year_to_date", 1, material, briefBlock, nil, nil, nil)
	if !strings.Contains(prompt, briefBlock) {
		t.Errorf("prompt missing brief block")
	}
}

func TestBuildChapterUserPrompt_closingLineRulesQuality(t *testing.T) {
	material := domain.ChapterMaterial{
		Thread: domain.MaterialThread{Label: "Katha", Summary: "Local writer setup"},
	}
	p := BuildChapterUserPrompt("Jan 2024", "chapter", 1, material, nil, nil, nil)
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
