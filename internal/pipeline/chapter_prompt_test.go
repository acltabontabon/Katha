package pipeline

import (
	"strings"
	"testing"

	"github.com/acltabontabon/katha/internal/domain"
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
	if strings.Contains(out, "Year Brief") {
		t.Fatalf("non-YTD prompt should not include Year Brief block: %q", out)
	}
	if strings.Contains(out, "Year-to-date hard rules") {
		t.Fatalf("non-YTD prompt should not include Year-to-date hard rules: %q", out)
	}
}

func TestBuildChapterUserPrompt_YearToDateUsesBriefAndCaps(t *testing.T) {
	mat := domain.ChapterMaterial{
		Fragments: []domain.MaterialFragment{
			{Source: "user/katha", Label: "Katha first run", Details: []string{"setup wizard ollama", "github integration"}},
			{Source: "user/litmus", Label: "Litmus graph view", Details: []string{"graph view modes"}},
		},
		Thread: domain.MaterialThread{Label: "Year arc", Summary: "Compressed."},
	}
	brief := &YearBrief{
		RangeLabel:       "JAN 1 - MAY 2, 2026",
		RawActivityCount: 95,
		SourceCount:      5,
		DominantArc:      "Katha first-run path",
		Themes: []YearBriefTheme{
			{Title: "Katha first-run path", Evidence: []string{"setup wizard ollama", "github integration"}, Projects: []string{"katha"}, MonthsActive: []string{"Apr", "May"}, Strength: "high", Score: 12},
			{Title: "Litmus graph view", Evidence: []string{"graph view modes"}, Projects: []string{"litmus"}, MonthsActive: []string{"Apr"}, Strength: "medium", Score: 5},
		},
		TopProjects:  []string{"katha", "litmus"},
		MinorThreads: []string{"json content type fix"},
	}
	out := buildChapterUserPromptWithBrief("JAN 1 - MAY 2, 2026", "year_to_date", 7, mat, brief, nil, nil, nil)
	if !strings.Contains(out, "Year Brief") || !strings.Contains(out, "Raw activity scanned: 95") {
		t.Fatalf("expected Year Brief block with raw count: %q", out)
	}
	if !strings.Contains(out, "Dominant arc:") || !strings.Contains(out, "Katha first-run path") {
		t.Fatalf("expected dominant arc: %q", out)
	}
	if !strings.Contains(out, "strength: high") || !strings.Contains(out, "strength: medium") {
		t.Fatalf("expected strength labels: %q", out)
	}
	if !strings.Contains(out, "Minor threads") {
		t.Fatalf("expected minor threads block: %q", out)
	}
	if !strings.Contains(out, "Year-to-date hard rules") {
		t.Fatalf("expected YTD hard rules section: %q", out)
	}
	if !strings.Contains(out, "ensure all arrays and objects are closed") {
		t.Fatalf("expected explicit JSON-completeness instruction: %q", out)
	}
	if !strings.Contains(out, "2–3 paragraphs") {
		t.Fatalf("expected YTD body cap of 2-3 paragraphs: %q", out)
	}
	if strings.Contains(out, "2–4 paragraphs") {
		t.Fatalf("YTD prompt should not include the chapter-mode 2-4 paragraph rule: %q", out)
	}
	if !strings.Contains(out, "Total body sentence count 4–9") {
		t.Fatalf("expected YTD body rule to state whole-body 4–9 sentence range: %q", out)
	}
	if !strings.Contains(out, "1-sentence paragraph is acceptable as an opening or closing") {
		t.Fatalf("expected YTD body rule to allow 1-sentence open/close: %q", out)
	}
	if !strings.Contains(out, "no paragraph longer than 5 sentences") {
		t.Fatalf("expected YTD body rule to cap paragraphs at 5 sentences: %q", out)
	}
	if strings.Contains(out, "each paragraph 2–4 sentences") {
		t.Fatalf("YTD prompt must not retain the per-paragraph 2–4 sentence rule: %q", out)
	}
	if !strings.Contains(out, "whatMovedForwardLines: 2–4 strings") {
		t.Fatalf("expected YTD carryForward to prefer 2–4 moved-forward lines: %q", out)
	}
	if strings.Contains(out, "whatMovedForwardLines: 3–5 strings") {
		t.Fatalf("YTD prompt must not use monthly_arc 3–5 moved-forward line rule: %q", out)
	}
}
