package pipeline

import (
	"strings"
	"testing"
)

func TestCountSentences(t *testing.T) {
	t.Parallel()
	if n := countSentences("One thing happened. Another followed."); n < 2 {
		t.Fatalf("expected >=2 sentences, got %d", n)
	}
	if n := countSentences("Short."); n != 0 {
		t.Fatalf("short fragment should not count, got %d", n)
	}
}

func TestCountOpeningUnits_Newlines(t *testing.T) {
	t.Parallel()
	s := "Shipped auth refresh in acme/api\n\nHardened webhook retries in payments service"
	if n := countOpeningUnits(s); n < 2 {
		t.Fatalf("expected 2 units from blank-line split, got %d", n)
	}
}

func TestCountOpeningUnits_Semicolons(t *testing.T) {
	t.Parallel()
	s := "feat: add wizard; fix: token refresh edge case; refactor: split pipeline stages"
	if n := countOpeningUnits(s); n < 2 {
		t.Fatalf("expected >=2 units from semicolons, got %d", n)
	}
}

func TestReasonsAreOnlyStoryHookReasons(t *testing.T) {
	t.Parallel()
	if reasonsAreOnlyStoryHookReasons(nil) {
		t.Fatal("empty reasons should be false")
	}
	if !reasonsAreOnlyStoryHookReasons([]string{reasonStoryHookConcrete}) {
		t.Fatal("single hook reason should match")
	}
	if reasonsAreOnlyStoryHookReasons([]string{reasonStoryHookConcrete, reasonStoryReflectionInsight}) {
		t.Fatal("mixed reasons should not match")
	}
}

func TestValidateStoryQuality_BannedPhrase(t *testing.T) {
	t.Parallel()
	d := finalStoryDraft{
		Title:    "Concrete work in api",
		Subtitle: "Subtitle line.",
		Summary:  "We shipped fixes.",
		Opening:  "Shipped auth refresh in acme/api with pipeline hardening. Follow-up work tightened rollout toggles in acme/web so both surfaces stayed aligned. The week felt like threading reliability through real integration points rather than polishing in isolation.",
		KeyMoments: []string{
			"shipped the auth refresh path end-to-end including migration and rollout toggles",
			"cut incident noise by adding structured logging around the flaky payment webhook",
			"paired with infra to tighten docker health checks so CI failures were actionable",
		},
		ProblemsSolved: []string{
			"solved latency with caching layer and request coalescing in the gateway",
			"fixed auth edge case in refresh token rotation for concurrent sessions",
		},
		FrictionPoints: []string{"retries in CI when the runner lost docker context intermittently"},
		Learnings: []string{
			"practical learning about test doubles and contract tests for providers",
			"keeping integration tests close to the adapter boundary reduced flake",
		},
		PerformanceReviewNotes: []string{
			"delivered scoped features with traceable commits spanning two repositories",
			"owned reliability improvements with measurable incident reduction",
		},
		TopProjects: []finalTopProject{
			{Repo: "acme/api", Summary: "s", WhyItMatters: "m"},
			{Repo: "acme/web", Summary: "s2", WhyItMatters: "m2"},
		},
		NextChapter: []string{"next", "steps"},
	}
	known := []string{"acme/api", "acme/web"}
	if reasons := validateStoryQuality(d, 20, known, StoryQualityHints{}); len(reasons) != 0 {
		t.Fatalf("expected pass, got %#v", reasons)
	}
	d2 := d
	d2.Opening = "Growth and progress defined this period. Another sentence here for padding length."
	if reasons := validateStoryQuality(d2, 20, known, StoryQualityHints{}); len(reasons) == 0 {
		t.Fatal("expected banned phrase failure")
	}
}

func TestValidateStoryQuality_GenericRecapBannedPhrase(t *testing.T) {
	t.Parallel()
	d := finalStoryDraft{
		Title:    "Concrete work in api",
		Subtitle: "Subtitle line.",
		Summary:  "We shipped fixes.",
		Opening:  "Shipped auth refresh in acme/api with pipeline hardening. Follow-up work tightened rollout toggles in acme/web so both surfaces stayed aligned. The week felt like threading reliability through real integration points rather than polishing in isolation.",
		KeyMoments: []string{
			"shipped the auth refresh path end-to-end including migration and rollout toggles",
			"cut incident noise by adding structured logging around the flaky payment webhook",
			"paired with infra to tighten docker health checks so CI failures were actionable",
		},
		ProblemsSolved: []string{
			"solved latency with caching layer and request coalescing in the gateway",
			"fixed auth edge case in refresh token rotation for concurrent sessions",
		},
		FrictionPoints: []string{"retries in CI when the runner lost docker context intermittently"},
		Learnings: []string{
			"practical learning about test doubles and contract tests for providers",
			"keeping integration tests close to the adapter boundary reduced flake",
		},
		PerformanceReviewNotes: []string{
			"delivered scoped features with traceable commits spanning two repositories",
			"owned reliability improvements with measurable incident reduction",
		},
		TopProjects: []finalTopProject{
			{Repo: "acme/api", Summary: "s", WhyItMatters: "m"},
			{Repo: "acme/web", Summary: "s2", WhyItMatters: "m2"},
		},
		NextChapter: []string{"next", "steps"},
	}
	known := []string{"acme/api", "acme/web"}
	d2 := d
	d2.Opening = "Shipped auth in acme/api. The period saw significant refactoring across services. Third sentence adds r/a context so opening gates stay satisfied."
	reasons := validateStoryQuality(d2, 20, known, StoryQualityHints{})
	if len(reasons) == 0 {
		t.Fatal("expected banned generic recap phrase failure")
	}
	found := false
	for _, r := range reasons {
		if strings.Contains(r, "contains banned phrase") && strings.Contains(r, "the period saw") {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("expected banned phrase reason, got %#v", reasons)
	}
}

func TestValidateStoryQuality_AsIReflectOpening(t *testing.T) {
	t.Parallel()
	d := finalStoryDraft{
		Title:                  "T",
		Subtitle:               "S",
		Opening:                "As I reflect on the week, we shipped fixes. Second sentence with feat: detail. Third sentence adds r/a context so gates stay satisfied.",
		KeyMoments:             []string{"long moment one about work", "long moment two about work", "long moment three about work"},
		ProblemsSolved:         []string{"one problem solved with detail", "two problems solved"},
		Learnings:              []string{"learning one", "learning two"},
		PerformanceReviewNotes: []string{"note one", "note two"},
		TopProjects: []finalTopProject{
			{Repo: "r/a", Summary: "s", WhyItMatters: "m"},
			{Repo: "r/b", Summary: "s2", WhyItMatters: "m2"},
		},
	}
	if reasons := validateStoryQuality(d, 20, []string{"r/a", "r/b"}, StoryQualityHints{}); len(reasons) == 0 {
		t.Fatal("expected as I reflect failure")
	}
}

func TestValidateStoryQuality_PerfNotesThin(t *testing.T) {
	t.Parallel()
	long := "This is a long enough key moment sentence about concrete engineering work that should pass the one-liner heuristic without issue here."
	d := finalStoryDraft{
		Title:    "T",
		Subtitle: "S",
		Opening:  "First sentence about x/y service area with real engineering detail and length. Second sentence continues x/z timeline with similar concrete depth here.",
		KeyMoments: []string{
			long + " one",
			long + " two",
			long + " three",
		},
		ProblemsSolved:         []string{"first problem solved sentence with enough words to pass quality heuristics", "second problem solved sentence with enough words to pass quality heuristics"},
		Learnings:              []string{"first learning sentence with enough words to pass quality heuristics here", "second learning sentence with enough words to pass quality heuristics here"},
		PerformanceReviewNotes: []string{},
		TopProjects: []finalTopProject{
			{Repo: "x/y", Summary: "s", WhyItMatters: "m"},
			{Repo: "x/z", Summary: "s2", WhyItMatters: "m2"},
		},
		NextChapter: []string{"next step one sentence with enough words", "next step two sentence with enough words"},
	}
	if reasons := validateStoryQuality(d, 10, []string{"x/y", "x/z"}, StoryQualityHints{}); len(reasons) == 0 {
		t.Fatal("expected perf notes failure when notes-for-later empty for activity >= 8")
	}
}
