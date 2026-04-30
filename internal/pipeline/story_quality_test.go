package pipeline

import "testing"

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

func TestValidateStoryQuality_BannedPhrase(t *testing.T) {
	t.Parallel()
	d := finalStoryDraft{
		Title:   "Concrete work in api",
		Summary: "We shipped fixes.",
		Opening: "First real sentence about the feature. Second sentence about the pipeline.",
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
		PerformanceReviewNotes: []string{"delivered scoped features with traceable commits across two repos"},
		NextChapter:            []string{"next", "steps"},
	}
	if reasons := validateStoryQuality(d, 20); len(reasons) != 0 {
		t.Fatalf("expected pass, got %#v", reasons)
	}
	d2 := d
	d2.Opening = "Growth and progress defined this period. Another sentence here for padding length."
	if reasons := validateStoryQuality(d2, 20); len(reasons) == 0 {
		t.Fatal("expected banned phrase failure")
	}
}
