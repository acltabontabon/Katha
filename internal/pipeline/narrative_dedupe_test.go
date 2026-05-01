package pipeline

import (
	"strings"
	"testing"
)

func TestDedupeConsecutiveSentences_charNearDup(t *testing.T) {
	t.Parallel()
	in := "In April 2026, significant refactoring efforts reshaped the pipeline. In April 2026, significant refactoring efforts reshaped the pipeline work."
	got := dedupeConsecutiveSentences(in)
	if strings.Count(got, "April 2026") > 1 {
		t.Fatalf("expected duplicate collapsed, got %q", got)
	}
}

func TestDedupeConsecutiveSentences_keepsDistinct(t *testing.T) {
	t.Parallel()
	in := "Shipped the auth hardening end to end. The hardest part was deciding what not to automate yet."
	got := dedupeConsecutiveSentences(in)
	if !strings.Contains(got, "Shipped") || !strings.Contains(got, "hardest") {
		t.Fatalf("got %q", got)
	}
}

func TestOpeningRemainderAfterFirstSentence(t *testing.T) {
	t.Parallel()
	o := "First sentence is long enough for the splitter. Second carries the thread forward."
	got := openingRemainderAfterFirstSentence(o)
	if !strings.Contains(got, "Second carries") {
		t.Fatalf("got %q", got)
	}
	if strings.Contains(strings.Fields(got)[0], "First") {
		t.Fatalf("should not start with first sentence, got %q", got)
	}
}

func TestNormalizeStage3FinalDraft_narrativeFromRemainderNotFirstSentence(t *testing.T) {
	t.Parallel()
	d := &finalStoryDraft{
		Title:            "T",
		Opening:          "Lead sentence is definitely long enough here. Body continues with acme/api and concrete changes.",
		NarrativeSummary: "",
		TopProjects:      []finalTopProject{{Repo: "acme/api", Summary: "x"}},
		KeyMoments:       []string{"moment one is substantive enough here."},
	}
	normalizeStage3FinalDraft(d, false, nil)
	ns := strings.TrimSpace(d.NarrativeSummary)
	if ns == "" {
		t.Fatal("expected narrativeSummary repair")
	}
	if strings.HasPrefix(ns, "Lead sentence") {
		t.Fatalf("narrativeSummary should not repeat opening lead; got %q", ns)
	}
	if !strings.Contains(ns, "Body continues") && !strings.Contains(ns, "acme") {
		t.Fatalf("expected remainder body in narrativeSummary, got %q", ns)
	}
}

func TestNarrativeFieldHasConsecutiveNearDuplicates(t *testing.T) {
	t.Parallel()
	dup := "Alpha work moved the needle on reliability. Alpha work moved the needle on reliability."
	if !narrativeFieldHasConsecutiveNearDuplicates(dup) {
		t.Fatal("expected consecutive dup")
	}
	ok := "Alpha work moved the needle. Beta tightened validation on edge cases."
	if narrativeFieldHasConsecutiveNearDuplicates(ok) {
		t.Fatal("expected no dup")
	}
}

func TestReasonsAreOnlyNarrativeEchoReasons(t *testing.T) {
	t.Parallel()
	if !reasonsAreOnlyNarrativeEchoReasons([]string{reasonOpeningConsecutiveDup}) {
		t.Fatal("expected echo-only")
	}
	if reasonsAreOnlyNarrativeEchoReasons([]string{reasonOpeningConsecutiveDup, "topProjects must reference real repositories from the evidence"}) {
		t.Fatal("expected mixed reasons not echo-only")
	}
}

func TestPatchOpeningIfThin_skipsNearDuplicatePeriodSummary(t *testing.T) {
	t.Parallel()
	// Opening already paraphrases the period summary opening clause.
	opening := "This stretch centered on hardening the journal pipeline and tightening validation around Stage three output."
	ps := "This stretch centered on hardening the journal pipeline and tightening validation around Stage three output. Later work shifted to UI polish."
	stage2 := crossRepoSynthesis{PeriodSummary: ps, DominantThemes: []string{"reliability engineering"}}
	prep := preparedInput{}
	prep.TopRepositories = []struct {
		Repo          string `json:"repo"`
		ActivityCount int    `json:"activityCount"`
	}{{Repo: "acme/katha"}}
	got := patchOpeningIfThin(opening, stage2, prep, 10)
	if !strings.Contains(got, "reliability engineering") {
		t.Fatalf("expected fallback theme sentence when period line is too similar; got %q", got)
	}
	if strings.Count(got, "This stretch centered") > 1 {
		t.Fatalf("should not append near-duplicate period sentence; got %q", got)
	}
}

func TestTrimNarrativeOpeningCrossField_clearsEcho(t *testing.T) {
	t.Parallel()
	d := &finalStoryDraft{
		Opening:          "First sentence is long enough here. Second adds new detail.",
		NarrativeSummary: "First sentence is long enough here.",
	}
	trimNarrativeOpeningCrossField(d)
	if strings.TrimSpace(d.NarrativeSummary) == "" {
		// acceptable: cleared echo; or replaced with remainder
		return
	}
	if strings.HasPrefix(strings.TrimSpace(d.NarrativeSummary), "First sentence") {
		t.Fatalf("expected echo removed, got %q", d.NarrativeSummary)
	}
}
