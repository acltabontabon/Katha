package pipeline

import (
	"strings"
	"testing"

	"Katha/internal/domain"
)

func TestScrubRepeatTemplatePhrases_removesClosedLoop(t *testing.T) {
	t.Parallel()
	in := "In owner/katha, closed the loop on Introduce canonical story with tests so the change stayed shippable."
	out := scrubRepeatTemplatePhrases(in)
	if strings.Contains(strings.ToLower(out), "closed the loop") {
		t.Fatalf("expected template stripped, got %q", out)
	}
	if !strings.Contains(strings.ToLower(out), "introduce") {
		t.Fatalf("expected subject retained, got %q", out)
	}
}

func TestDedupeCardBulletList_collapsesNearDuplicates(t *testing.T) {
	t.Parallel()
	items := []string{
		"In acme/a: cleared validation, json, parser work so the next changes land without reopening the same gaps.",
		"In acme/a: cleared validation, json recovery so the next changes land without reopening the same gaps.",
		"Something completely different about deployment windows and rollback safety.",
	}
	out := dedupeCardBulletList(items)
	if len(out) > 2 {
		t.Fatalf("expected collapse, got %d: %#v", len(out), out)
	}
}

func TestFinalizeSupportingCards_capsProblemsAndLearnings(t *testing.T) {
	t.Parallel()
	d := &finalStoryDraft{
		StoryParagraphs: []string{"First paragraph with enough concrete detail about owner/repo work here.", "Second paragraph continues with more engineering context and depth."},
		KeyMoments:      []string{"one", "two", "three", "four"},
		ProblemsSolved: []string{
			"alpha issue with many words repeated here for length then more",
			"beta issue with many words repeated here for length then more",
			"gamma should be dropped by cap",
		},
		Learnings: []string{
			"Shipping smaller slices made reviews feel fairer because each diff told one story end to end.",
			"Instrumentation belonged next to the failure site rather than in a dashboard nobody opens during incidents.",
			"Third learning must be removed when the supporting-cards finalize pass clamps the list length.",
		},
		TopProjects: []finalTopProject{
			{Repo: "a/b", Summary: strings.Repeat("word ", 20)},
		},
	}
	hints := StoryQualityHints{ShortNote: false}
	prepared := preparedInput{}
	prepared.ActivitySummary.Total = 20
	FinalizeSupportingCards(d, crossRepoSynthesis{}, nil, prepared, hints)
	if len(d.ProblemsSolved) > 2 {
		t.Fatalf("problemsSolved cap: got %d", len(d.ProblemsSolved))
	}
	if len(d.Learnings) > 2 {
		t.Fatalf("learnings cap: got %d", len(d.Learnings))
	}
	if len(d.KeyMoments) > 3 {
		t.Fatalf("keyMoments cap: got %d", len(d.KeyMoments))
	}
	if c := strings.Fields(d.TopProjects[0].Summary); len(c) > 12 {
		t.Fatalf("topProject summary word cap: got %d words", len(c))
	}
}

func TestBackfillLearningsCard_skipsShortNote(t *testing.T) {
	t.Parallel()
	d := &finalStoryDraft{
		StoryParagraphs: []string{"Only one short paragraph."},
		StoryHook:       "Hook only.",
	}
	hints := StoryQualityHints{ShortNote: true}
	prepared := preparedInput{}
	prepared.ActivitySummary.Total = 20
	backfillLearningsCard(d, crossRepoSynthesis{ReflectionAngle: "Something grounded enough to split into bullets if allowed."}, nil, prepared, hints)
	if len(d.Learnings) > 0 {
		t.Fatalf("expected no learnings backfill for short_note, got %#v", d.Learnings)
	}
}

func TestPatchThinProblemsSolvedFromCommits_noClosedLoopTemplate(t *testing.T) {
	t.Parallel()
	d := finalStoryDraft{ProblemsSolved: nil}
	prepared := preparedInput{
		Activities: []preparedActivity{
			{Type: string(domain.ActivityCommit), Repo: "owner/a", Title: "fix: normalize JSON extraction for story pipeline"},
			{Type: string(domain.ActivityCommit), Repo: "owner/b", Title: "refactor: tighten validation around chapter repair"},
			{Type: string(domain.ActivityCommit), Repo: "owner/b", Title: "chore: cleanup duplicate diagnostics"},
		},
	}
	prepared.ActivitySummary.Total = 12
	hints := StoryQualityHints{}
	patchThinProblemsSolvedFromCommits(&d, prepared, 12, hints, 2)
	for _, line := range d.ProblemsSolved {
		if strings.Contains(strings.ToLower(line), "closed the loop") {
			t.Fatalf("unexpected template phrase in %q", line)
		}
	}
	if len(d.ProblemsSolved) > 2 {
		t.Fatalf("expected at most 2 themed lines, got %d: %#v", len(d.ProblemsSolved), d.ProblemsSolved)
	}
}
