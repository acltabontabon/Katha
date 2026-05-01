package pipeline

import (
	"strings"
	"testing"

	"Katha/internal/domain"
)

func TestDedupeCanonicalParagraphs_exactDup(t *testing.T) {
	t.Parallel()
	a := "alpha beta gamma delta epsilon zeta eta theta."
	out, n := DedupeCanonicalParagraphs([]string{a, a})
	if len(out) != 1 || n != 1 {
		t.Fatalf("out=%v n=%d", out, n)
	}
}

func TestMergeStorySources_storyAndSummaryIdentical(t *testing.T) {
	t.Parallel()
	txt := "I set up a base benchmark for json_col_benchmark. The commit introduced a foundational structure. It was a starting point for further testing and comparison."
	d := finalStoryDraft{
		Story:    txt,
		Summary:  txt,
		Subtitle: "",
	}
	var diag domain.StoryCanonicalDiagnostics
	got := mergeStorySources(&d, &diag)
	if len(got) != 1 {
		t.Fatalf("want 1 paragraph got %d: %v", len(got), got)
	}
	if diag.DuplicateSourceFieldsRemoved < 1 {
		t.Fatalf("expected duplicate source removal, diag=%+v", diag)
	}
}

func TestMergeStorySources_storyHookMatchesStoryParagraphs(t *testing.T) {
	t.Parallel()
	p := "Work landed in org/repo with a clear testing focus this week."
	d := finalStoryDraft{
		StoryParagraphs: []string{p},
		StoryHook:       p,
	}
	var diag domain.StoryCanonicalDiagnostics
	got := mergeStorySources(&d, &diag)
	if len(got) != 1 {
		t.Fatalf("got %v", got)
	}
}

func TestMergeStorySources_storyReflectionRepeatsHookDropped(t *testing.T) {
	t.Parallel()
	h := "Shipped migration-backed rollout toggles in acme/api with structured logging on flaky payment webhooks."
	d := finalStoryDraft{
		StoryHook:       h,
		StoryReflection: h,
	}
	var diag domain.StoryCanonicalDiagnostics
	got := mergeStorySources(&d, &diag)
	if len(got) != 1 {
		t.Fatalf("got %v dupRemovedFields=%d", got, diag.DuplicateSourceFieldsRemoved)
	}
}

func TestEnforceStoryTypeCaps_shortNotePicksStrongest(t *testing.T) {
	t.Parallel()
	weak := "Some work happened."
	strong := "Shipped migration-backed rollout toggles in acme/api with structured logging on flaky payment webhooks and tests."
	var diag domain.StoryCanonicalDiagnostics
	out := enforceStoryTypeCaps([]string{weak, strong}, StoryTypeShortNote, &diag)
	if len(out) != 1 || !strings.Contains(out[0], "acme/api") {
		t.Fatalf("got %v", out)
	}
}

func TestEnforceStoryTypeCaps_focusedChapterDropsDupSecond(t *testing.T) {
	t.Parallel()
	p1 := "Refactored the auth layer in org/app to simplify token refresh handling."
	p2 := "Refactored the auth layer in org/app to simplify token refresh handling."
	var diag domain.StoryCanonicalDiagnostics
	out := enforceStoryTypeCaps([]string{p1, p2, "Next we wire observability before expanding surface area."}, StoryTypeFocusedChapter, &diag)
	if len(out) != 2 {
		t.Fatalf("got %v removed=%d", out, diag.DuplicateParagraphsRemoved)
	}
}

func TestApplyCanonicalStoryToKatha_clearsEchoingSummary(t *testing.T) {
	t.Parallel()
	body := "Only one canonical paragraph about org/repo work."
	d := finalStoryDraft{StoryHook: body, Opening: body}
	var k domain.Katha
	k.Summary = body
	k.NarrativeSummary = body
	sc := ApplyCanonicalStoryToKatha(&k, &d, StoryTypeShortNote, EvidenceMeta{})
	if len(k.StoryParagraphs) != 1 {
		t.Fatalf("storyParagraphs=%v", k.StoryParagraphs)
	}
	if strings.TrimSpace(k.Summary) != "" || strings.TrimSpace(k.NarrativeSummary) != "" {
		t.Fatalf("summary fields should be cleared when echoing body: summary=%q narrativeSummary=%q", k.Summary, k.NarrativeSummary)
	}
	if sc.StoryType != StoryTypeShortNote || !sc.SmallActivityModeApplied {
		t.Fatalf("diag=%+v", sc)
	}
}

func TestApplyCanonicalStoryToKatha_diagnosticsCounts(t *testing.T) {
	t.Parallel()
	d := finalStoryDraft{
		StoryParagraphs: []string{"aaa bbb ccc ddd eee fff ggg hhh.", "aaa bbb ccc ddd eee fff ggg hhh."},
	}
	var k domain.Katha
	sc := ApplyCanonicalStoryToKatha(&k, &d, StoryTypeFocusedChapter, EvidenceMeta{})
	if sc.CanonicalParagraphCountAfterDedupe != 1 {
		t.Fatalf("after=%d want 1 paragraphs=%v", sc.CanonicalParagraphCountAfterDedupe, k.StoryParagraphs)
	}
	if sc.DuplicateParagraphsRemoved+sc.DuplicateSourceFieldsRemoved < 1 {
		t.Fatalf("expected dedupe diagnostics, got %+v", sc)
	}
}
