package pipeline

import (
	"fmt"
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

func TestStoryExecutionGrounded_acceptsVerbHeavyExecution(t *testing.T) {
	t.Parallel()
	exec := "Refactored the gateway path and tightened retries on flaky webhooks. Added structured logging so failures were obvious."
	if !storyExecutionGrounded(exec, []string{"acme/api"}, StoryQualityHints{Themes: []string{"reliability"}}) {
		t.Fatal("expected verb-heavy execution without repeating repo to pass")
	}
}

func TestValidateStoryQuality_concreteWorkAreaNotRequiredWhenThemedIntro(t *testing.T) {
	t.Parallel()
	hints := StoryQualityHints{
		Themes:        []string{"xyzzythemeplugh engineering"},
		PeriodSummary: "This period the team threaded concerns through several surfaces without losing narrative thread.",
	}
	d := finalStoryDraft{
		StoryHook:       "Most attention stayed on xyzzythemeplugh engineering and what it asked of the surfaces we touched.",
		StoryExecution:  "Small diffs stacked quietly while guardrails moved ahead of speculative features.",
		StoryReflection: "What surfaced was how fragile confidence feels when signals disagree with instinct.",
		StoryMeaning:    "Next we anchor reviews on the slow signals that predicted pain before launch.",
		KeyMoments: []string{
			"long moment one about reliability tuning",
			"long moment two about telemetry",
			"long moment three about rollout",
		},
		ProblemsSolved: []string{"problem one with enough words here", "problem two with enough words here"},
		Learnings: []string{
			"learning one with enough detail here",
			"learning two with enough detail here",
		},
		FrictionPoints:         []string{"friction one with enough detail"},
		PerformanceReviewNotes: []string{"note one with enough words here"},
		TopProjects: []finalTopProject{
			{Repo: "acme/a", Summary: "s", WhyItMatters: "m"},
			{Repo: "acme/b", Summary: "s2", WhyItMatters: "m2"},
		},
		NextChapter: []string{"next one with enough words here", "next two with enough words here"},
	}
	composeStoryBeatsIntoOpeningField(&d)
	reasons := validateStoryQuality(d, 10, []string{"acme/a", "acme/b"}, hints).All()
	for _, r := range reasons {
		if strings.Contains(r, "concrete work area") {
			t.Fatalf("unexpected reason: %s among %#v", r, reasons)
		}
	}
}

func TestScrubBannedPhrasesFromString_acrossMultipleProjects(t *testing.T) {
	t.Parallel()
	in := "Work landed ACROSS MULTIPLE PROJECTS with care."
	got := scrubBannedPhrasesFromString(in, 2)
	if strings.Contains(strings.ToLower(got), "across multiple projects") {
		t.Fatalf("expected phrase removed, got %q", got)
	}
	if !strings.Contains(strings.ToLower(got), "active repositories") {
		t.Fatalf("expected multi-repo replacement, got %q", got)
	}
}

func TestScrubBannedPhrasesFromString_singleRepo(t *testing.T) {
	t.Parallel()
	in := "Work landed across multiple projects with care."
	got := scrubBannedPhrasesFromString(in, 1)
	if strings.Contains(strings.ToLower(got), "across multiple projects") {
		t.Fatalf("expected phrase removed, got %q", got)
	}
	if !strings.Contains(strings.ToLower(got), "dominant repository") {
		t.Fatalf("expected single-repo replacement, got %q", got)
	}
}

func TestMinTopProjectsRequired_singleRepoHighActivity(t *testing.T) {
	t.Parallel()
	if n := MinTopProjectsRequired(30, 1); n != 1 {
		t.Fatalf("expected 1, got %d", n)
	}
	if n := MinTopProjectsRequired(30, 2); n != 2 {
		t.Fatalf("expected 2, got %d", n)
	}
	if n := MinTopProjectsRequired(30, 5); n != 5 {
		t.Fatalf("expected 5, got %d", n)
	}
}

func TestRepairTextLongSentences_splitsCommaHeavyBeat(t *testing.T) {
	t.Parallel()
	var b strings.Builder
	for i := 0; i < 40; i++ {
		if i > 0 {
			b.WriteString(" ")
		}
		fmt.Fprintf(&b, "w%d", i)
	}
	s := b.String() + ", and then a shorter tail that rounds out the thought with clarity here."
	out := repairTextLongSentences(s)
	worst := 0
	for _, sent := range splitSentencesForDedupe(out) {
		if n := len(strings.Fields(sent)); n > worst {
			worst = n
		}
	}
	if worst > 46 {
		t.Fatalf("expected repair to cap extreme sentence length, worst=%d out=%q", worst, out)
	}
}

func TestStoryReflectionHasInsight_moderateModelPhrasings(t *testing.T) {
	t.Parallel()
	samples := []string{
		"The surprising pattern was how often reliability work looked like a scope negotiation in disguise.",
		"Stepping back, the real tension lived between speed and the kind of correctness you only notice when it breaks.",
		"Underneath the diffs, tradeoffs kept surfacing about what we were willing to defer.",
	}
	for _, s := range samples {
		if !storyReflectionHasInsight(s) {
			t.Fatalf("expected insight ok for %q", s)
		}
	}
}

func TestStoryMeaningHasTakeaway_commonModelPhrasings(t *testing.T) {
	t.Parallel()
	samples := []string{
		"The lesson from this stretch is to invest in observability before new features. That intent will anchor the next sprint.",
		"From here the plan is to keep tightening feedback loops rather than expanding surface area.",
	}
	for _, s := range samples {
		if !storyMeaningHasTakeaway(s) {
			t.Fatalf("expected takeaway ok for %q", s)
		}
	}
}

func TestValidateStoryNarrativePacing_pass(t *testing.T) {
	t.Parallel()
	d := finalStoryDraft{
		Title:           "T",
		StoryHook:       "acme/api carried most commits this period. Reliability themes kept showing up in diffs.",
		StoryExecution:  "feat: structured logging reduced noisy payment alerts. fix: auth refresh edge case in gateway.",
		StoryReflection: "What became clear was how often failures read as trust problems not missing checks. That changed triage order.",
		StoryMeaning:    "We keep pushing observability as a product surface. That is the forward thread.",
		KeyMoments: []string{
			"shipped structured logging around payment webhooks with clearer error trails",
			"tightened rollout toggles so migrations stayed reversible",
		},
		ProblemsSolved:         []string{"solved latency with caching in the gateway", "fixed auth edge case in refresh rotation"},
		FrictionPoints:         []string{"retries in CI when docker lost context"},
		Learnings:              []string{"kept integration tests near adapter boundary", "used test doubles for stable providers"},
		PerformanceReviewNotes: []string{"delivered scoped features with traceable commits"},
		TopProjects: []finalTopProject{
			{Repo: "acme/api", Summary: "s", WhyItMatters: "m"},
		},
		NextChapter: []string{"plan observability follow-ups", "tighten rollout checks on edge tenants"},
	}
	composeStoryBeatsIntoOpeningField(&d)
	d.StoryParagraphs = trimParagraphList(splitParagraphBlocks(d.Opening))
	if reasons := validateStoryNarrativePacing(d); len(reasons) != 0 {
		t.Fatalf("expected pass, got %#v", reasons)
	}
	hints := StoryQualityHints{Themes: []string{"reliability"}}
	if res := validateStoryQuality(d, 5, []string{"acme/api"}, hints); len(res.All()) != 0 {
		t.Fatalf("expected full validate pass, got %#v", res.All())
	}
}

func TestValidateStoryNarrativePacing_tooManySentences(t *testing.T) {
	t.Parallel()
	d := finalStoryDraft{
		StoryHook:       "One sentence here. Two follows with enough length. Three keeps the beat moving forward.",
		StoryExecution:  "First execution line is long enough here. Second line adds more concrete moves. Third line still fits pacing rules.",
		StoryReflection: "Alpha insight is long enough for the gate here. Beta adds a second layer of tension. Gamma should fail the cap now. Delta is one too many.",
		StoryMeaning:    "Forward one is long enough to pass the gate here. Forward two names direction without recap.",
	}
	composeStoryBeatsIntoOpeningField(&d)
	if reasons := validateStoryNarrativePacing(d); len(reasons) == 0 {
		t.Fatal("expected failure for paragraph with four sentences")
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
		StoryParagraphs: []string{
			"Shipped auth refresh in acme/api with pipeline hardening. Follow-up work tightened rollout toggles in acme/web so both surfaces stayed aligned. The week felt like threading reliability through real integration points rather than polishing in isolation.",
		},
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
	if res := validateStoryQuality(d, 20, known, StoryQualityHints{}); res.HasFatal() {
		t.Fatalf("expected no fatal errors, got %#v", res.FatalErrors)
	}
	d2 := d
	d2.Opening = "Growth and progress defined this period. Another sentence here for padding length. Third sentence ties work to acme/api with concrete rollout detail."
	if res := validateStoryQuality(d2, 20, known, StoryQualityHints{}); res.HasFatal() {
		t.Fatalf("banned phrase should not fail validation; got %#v", res.FatalErrors)
	}
	if len(scanStylePhraseWarnings(d2)) == 0 {
		t.Fatal("expected style warning for banned phrase in opening")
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
	for _, r := range reasons.All() {
		if strings.Contains(r, "contains banned phrase") {
			t.Fatalf("banned phrases should be style warnings only, not validation failures; got %q among %#v", r, reasons.All())
		}
	}
	found := false
	for _, w := range scanStylePhraseWarnings(d2) {
		if strings.Contains(w, "the period saw") {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("expected style warning for phrase, warnings=%v validate=%v", scanStylePhraseWarnings(d2), reasons)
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
	if res := validateStoryQuality(d, 20, []string{"r/a", "r/b"}, StoryQualityHints{}); len(res.All()) == 0 {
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
	if res := validateStoryQuality(d, 10, []string{"x/y", "x/z"}, StoryQualityHints{}); len(res.All()) == 0 {
		t.Fatal("expected perf notes failure when notes-for-later empty for activity >= 8")
	}
}

func TestReasonsAreOnlyStoryReflectionInsightReasons(t *testing.T) {
	t.Parallel()
	if !reasonsAreOnlyStoryReflectionInsightReasons([]string{reasonStoryReflectionInsight}) {
		t.Fatal("expected true for single reflection reason")
	}
	if reasonsAreOnlyStoryReflectionInsightReasons([]string{reasonStoryReflectionInsight, reasonStoryMeaningTakeaway}) {
		t.Fatal("expected false for mixed reasons")
	}
	if reasonsAreOnlyStoryReflectionInsightReasons(nil) {
		t.Fatal("expected false for empty")
	}
}

func TestReasonsAreOnlyStoryMeaningTakeawayReasons(t *testing.T) {
	t.Parallel()
	if !reasonsAreOnlyStoryMeaningTakeawayReasons([]string{reasonStoryMeaningTakeaway}) {
		t.Fatal("expected true for single meaning reason")
	}
	if reasonsAreOnlyStoryMeaningTakeawayReasons([]string{reasonStoryHookConcrete}) {
		t.Fatal("expected false for hook reason")
	}
}

func TestReasonsAreOnlyReflectionOrMeaningFailures(t *testing.T) {
	t.Parallel()
	if !reasonsAreOnlyReflectionOrMeaningFailures([]string{reasonStoryReflectionInsight, reasonStoryMeaningTakeaway}) {
		t.Fatal("expected true for both")
	}
	if !reasonsAreOnlyReflectionOrMeaningFailures([]string{reasonStoryReflectionInsight}) {
		t.Fatal("expected true for reflection only")
	}
	if reasonsAreOnlyReflectionOrMeaningFailures([]string{reasonStoryReflectionInsight, reasonStoryHookConcrete}) {
		t.Fatal("expected false when hook mixed in")
	}
}

func TestValidateStoryQuality_MissingNotesForLaterIsWarningNotActionable(t *testing.T) {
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
	res := validateStoryQuality(d, 10, []string{"x/y", "x/z"}, StoryQualityHints{})
	found := false
	for _, w := range res.Warnings {
		if w == "missing notesForLater" {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("expected missing notesForLater warning, got %#v", res.Warnings)
	}
	for _, a := range res.ActionableReasons() {
		if strings.Contains(a, "notesForLater") {
			t.Fatalf("notesForLater must not be actionable: %q", a)
		}
	}
}

func TestValidateStoryQuality_HighlightsIsWarningNotActionable(t *testing.T) {
	t.Parallel()
	d := finalStoryDraft{
		Title:      "T",
		Subtitle:   "S",
		Opening:    "First sentence about x/y service area with real engineering detail and length. Second sentence continues x/z timeline with similar concrete depth here.",
		KeyMoments: nil,
		ProblemsSolved: []string{
			"first problem solved sentence with enough words to pass quality heuristics",
			"second problem solved sentence with enough words to pass quality heuristics",
		},
		Learnings: []string{
			"first learning sentence with enough words to pass quality heuristics here",
			"second learning sentence with enough words to pass quality heuristics here",
		},
		NotesForLater: []string{"watch the rollout"},
		TopProjects: []finalTopProject{
			{Repo: "x/y", Summary: "s", WhyItMatters: "m"},
			{Repo: "x/z", Summary: "s2", WhyItMatters: "m2"},
		},
		NextChapter: []string{"next step one sentence with enough words", "next step two sentence with enough words"},
	}
	res := validateStoryQuality(d, 10, []string{"x/y", "x/z"}, StoryQualityHints{})
	found := false
	for _, w := range res.Warnings {
		if w == "missing highlights" {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("expected missing highlights warning, got %#v", res.Warnings)
	}
	for _, a := range res.ActionableReasons() {
		if strings.Contains(strings.ToLower(a), "highlight") {
			t.Fatalf("highlights must not be actionable: %q", a)
		}
	}
}

func TestValidateStoryQuality_BothOptionalMissingStillNoActionableWhenOtherwiseValid(t *testing.T) {
	t.Parallel()
	d := finalStoryDraft{
		Title:    "T",
		Subtitle: "S",
		StoryParagraphs: []string{
			"First paragraph about x/y and x/z work with enough concrete detail.",
			"Second paragraph continues the narrative with more engineering context here.",
		},
		Opening:    "First sentence about x/y service area with real engineering detail and length. Second sentence continues x/z timeline with similar concrete depth here. Third sentence ties tradeoffs to reviews and follow-on fixes in both repositories.",
		KeyMoments: nil,
		ProblemsSolved: []string{
			"Stabilized flaky webhook retries in x/y by tightening backoff and surfacing failures in structured logs.",
			"Reduced noisy UI regressions in x/z by gating risky refactors behind a small feature flag.",
		},
		Learnings: []string{
			"Keeping integration tests near the adapter boundary made failures easier to interpret without mocking the whole stack.",
			"Observability changes mattered most when they surfaced the real failure mode instead of another generic timeout.",
		},
		PerformanceReviewNotes: []string{},
		TopProjects: []finalTopProject{
			{Repo: "x/y", Summary: "s", WhyItMatters: "m"},
			{Repo: "x/z", Summary: "s2", WhyItMatters: "m2"},
		},
		NextChapter: []string{"next step one sentence with enough words", "next step two sentence with enough words"},
	}
	res := validateStoryQuality(d, 10, []string{"x/y", "x/z"}, StoryQualityHints{})
	if res.HasFatal() {
		t.Fatalf("unexpected fatals: %#v", res.FatalErrors)
	}
	if len(res.ActionableReasons()) != 0 {
		t.Fatalf("expected no actionable issues when only optional cards are empty, got %#v", res.ActionableReasons())
	}
}

func TestValidateStoryQuality_EmptyParagraphsStillFatal(t *testing.T) {
	t.Parallel()
	res := validateStoryQuality(finalStoryDraft{
		Title:           "T",
		StoryParagraphs: nil,
	}, 10, []string{"a/b"}, StoryQualityHints{})
	if !res.HasFatal() {
		t.Fatal("expected fatal for empty storyParagraphs")
	}
}

func TestValidateStoryQuality_MissingTitleStillFatal(t *testing.T) {
	t.Parallel()
	res := validateStoryQuality(finalStoryDraft{
		Title:           "",
		StoryParagraphs: []string{"one paragraph with enough text here."},
	}, 10, []string{"a/b"}, StoryQualityHints{})
	if !res.HasFatal() {
		t.Fatal("expected fatal for missing title")
	}
}

func TestValidateStoryQuality_InventedRepoStillFatal(t *testing.T) {
	t.Parallel()
	res := validateStoryQuality(finalStoryDraft{
		Title:           "Work in acme/a",
		Opening:         "First about acme/a. Second sentence here. Third sentence continues the thread.",
		StoryParagraphs: []string{"p1", "p2", "p3"},
		TopProjects: []finalTopProject{
			{Repo: "evil/unknown", Summary: "s", WhyItMatters: "m"},
		},
	}, 10, []string{"acme/a"}, StoryQualityHints{})
	if !res.HasFatal() {
		t.Fatalf("expected fatal for invented topProjects repo, got %#v", res)
	}
}
