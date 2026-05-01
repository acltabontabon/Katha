package pipeline

import (
	"strings"
	"testing"

	"Katha/internal/domain"
)

func TestBuildSupportingSections_eightReposNoSyntheticTopProject(t *testing.T) {
	t.Parallel()
	var g OllamaJournalGenerator
	names := []string{"g/a", "g/b", "g/c", "g/d", "g/e", "g/f", "g/h", "g/i"}
	inv := make([]RepoInventoryEntry, 8)
	for i := 0; i < 8; i++ {
		inv[i] = RepoInventoryEntry{
			RepoName:           names[i],
			TotalActivityCount: 10 - i,
			ActivityScore:      100 - i*5,
			StrongestSignals:   []string{"signal"},
			DetectedThemes:     []string{"theme"},
		}
	}
	d := &finalStoryDraft{}
	g.buildSupportingSections(d, inv, crossRepoSynthesis{})
	if len(d.TopProjects) != 5 {
		t.Fatalf("topProjects len want 5 got %d", len(d.TopProjects))
	}
	for _, tp := range d.TopProjects {
		if isSyntheticTopProjectRepoLabel(tp.Repo) {
			t.Fatalf("unexpected synthetic repo %q", tp.Repo)
		}
	}
	if d.OtherRepositoriesSummary == nil || d.OtherRepositoriesSummary.Count != 3 {
		t.Fatalf("otherRepositoriesSummary=%v", d.OtherRepositoriesSummary)
	}
	if len(d.OtherRepositoriesSummary.Repositories) != 3 {
		t.Fatalf("repositories=%v", d.OtherRepositoriesSummary.Repositories)
	}
	tpRepair := repairTopProjectsRollup(d, "", RepoNamesFromInventory(inv), inv)
	if tpRepair == nil {
		t.Fatal("expected repair diagnostics")
	}
}

func TestRepairTopProjectsRollup_otherRepositoriesRemovedNoFatal(t *testing.T) {
	t.Parallel()
	known := []string{"a/b", "c/d", "e/f"}
	inv := []RepoInventoryEntry{
		{RepoName: "a/b", ActivityScore: 10},
		{RepoName: "c/d", ActivityScore: 9},
		{RepoName: "e/f", ActivityScore: 8},
	}
	d := &finalStoryDraft{
		Title:           "T",
		StoryParagraphs: []string{"First about work across repos with enough concrete detail here.", "Second continues the engineering narrative with more grounded specifics.", "Third ties outcomes to the week without inventing scope."},
		Opening:         "First about a/b. Second about c/d. Third about e/f and tradeoffs.",
		TopProjects: []finalTopProject{
			{Repo: "a/b", Summary: "s", WhyItMatters: "m"},
			{Repo: "Other repositories", Summary: "rollup text"},
		},
		KeyMoments:     []string{"long enough highlight one about concrete work", "long enough highlight two about concrete work"},
		ProblemsSolved: []string{"first problem solved sentence with enough words to pass quality heuristics", "second problem solved sentence with enough words to pass quality heuristics"},
		Learnings:      []string{"first learning sentence with enough words to pass quality heuristics here", "second learning sentence with enough words to pass quality heuristics here"},
		NextChapter:    []string{"next step one sentence with enough words", "next step two sentence with enough words"},
	}
	repairTopProjectsRollup(d, "", known, inv)
	vr := validateStoryQuality(*d, 20, known, StoryQualityHints{RepoCount: 3})
	if vr.HasFatal() {
		t.Fatalf("unexpected fatals: %v", vr.FatalErrors)
	}
	for _, tp := range d.TopProjects {
		if isSyntheticTopProjectRepoLabel(tp.Repo) {
			t.Fatalf("synthetic still present: %q", tp.Repo)
		}
	}
}

func TestRepairTopProjectsRollup_fakeRepoStillFatal(t *testing.T) {
	t.Parallel()
	known := []string{"a/b"}
	d := &finalStoryDraft{
		Title:           "T",
		StoryParagraphs: []string{"First about work with enough concrete detail here in a/b.", "Second continues the engineering narrative with more grounded specifics.", "Third ties outcomes to the week without inventing scope."},
		Opening:         "First about a/b. Second continues. Third finishes the thread.",
		TopProjects:     []finalTopProject{{Repo: "evil/fake", Summary: "s", WhyItMatters: "m"}},
		KeyMoments:      []string{"long enough highlight one about concrete work", "long enough highlight two about concrete work"},
		ProblemsSolved:  []string{"first problem solved sentence with enough words to pass quality heuristics", "second problem solved sentence with enough words to pass quality heuristics"},
		Learnings:       []string{"first learning sentence with enough words to pass quality heuristics here", "second learning sentence with enough words to pass quality heuristics here"},
		NextChapter:     []string{"next step one sentence with enough words", "next step two sentence with enough words"},
	}
	repairTopProjectsRollup(d, "", known, []RepoInventoryEntry{{RepoName: "a/b", ActivityScore: 10}})
	vr := validateStoryQuality(*d, 20, known, StoryQualityHints{RepoCount: 1})
	if !vr.HasFatal() {
		t.Fatalf("expected fatal for unknown repo, got %#v", vr)
	}
}

func TestCanonicalizeRepoPath_trimsSlashAndSpace(t *testing.T) {
	t.Parallel()
	if got := canonicalizeRepoPath("", "  g/a/b/  "); got != "g/a/b" {
		t.Fatalf("got %q", got)
	}
	if got := canonicalizeRepoPath("gitlab", "consumer/infra/k8s"); got != "consumer/infra/k8s" {
		t.Fatalf("gitlab path got %q", got)
	}
	if got := canonicalizeRepoPath("github", "Owner/Repo"); got != "owner/repo" {
		t.Fatalf("github path got %q", got)
	}
}

func TestTitleKnownRepoLaundryListFailures_twoPaths(t *testing.T) {
	t.Parallel()
	known := []string{"acme/api", "acme/web"}
	got := titleKnownRepoLaundryListFailures("acme/api and acme/web week", known)
	if len(got) == 0 {
		t.Fatal("expected title repair hint")
	}
}

func TestOtherRepositoriesSummaryFromMap(t *testing.T) {
	t.Parallel()
	m := map[string]interface{}{
		"otherRepositoriesSummary": map[string]interface{}{
			"count":        2,
			"repositories": []interface{}{"a/b", "c/d"},
			"summary":      "Supporting repos.",
		},
	}
	s := otherRepositoriesSummaryFromMap(m)
	if s == nil || s.Count != 2 || len(s.Repositories) != 2 {
		t.Fatalf("got %#v", s)
	}
}

func TestJoinDraftCorpusForCoverage_includesOtherRepositoriesSummary(t *testing.T) {
	t.Parallel()
	d := finalStoryDraft{
		StoryParagraphs: []string{"body"},
		OtherRepositoriesSummary: &domain.OtherRepositoriesSummary{
			Repositories: []string{"x/y", "x/z"},
			Summary:      "Also touched support repos.",
		},
	}
	c := joinDraftCorpusForCoverage(d)
	if !strings.Contains(c, "x/y") || !strings.Contains(c, "Also touched") {
		t.Fatalf("corpus missing rollup: %q", c)
	}
}
