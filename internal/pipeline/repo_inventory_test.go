package pipeline

import (
	"strings"
	"testing"
)

func TestComputeDeterministicStoryType(t *testing.T) {
	t.Parallel()
	if g := ComputeDeterministicStoryType(1, 10, 3); g != StoryTypeShortNote {
		t.Fatalf("commits<=2 -> short_note, got %q", g)
	}
	if g := ComputeDeterministicStoryType(3, 10, 1); g != StoryTypeShortNote {
		t.Fatalf("1 repo <=3 commits -> short_note, got %q", g)
	}
	if g := ComputeDeterministicStoryType(4, 10, 1); g != StoryTypeFocusedChapter {
		t.Fatalf("1 repo 4+ commits -> focused_chapter, got %q", g)
	}
	if g := ComputeDeterministicStoryType(5, 10, 2); g != StoryTypeMultiRepoChapter {
		t.Fatalf("multi repo -> multi_repo_chapter, got %q", g)
	}
}

func TestBuildRepoInventory_rolesAndScore(t *testing.T) {
	t.Parallel()
	ev := []repoEvidence{
		{
			Repo:            "org/heavy",
			ActivityCount:   20,
			CommitMessages:  []string{"feat(api): one", "fix: two", "chore: three"},
			PRTitles:        []string{"PR1", "PR2"},
			IssueTitles:     []string{"I1"},
			DateRange:       "2026-01-01 to 2026-01-07",
			InferredThemes:  nil,
			CommitsIncluded: 3,
		},
		{
			Repo:            "org/light",
			ActivityCount:   1,
			CommitMessages:  []string{"docs: tiny"},
			PRTitles:        nil,
			IssueTitles:     nil,
			DateRange:       "2026-01-02 to 2026-01-03",
			InferredThemes:  nil,
			CommitsIncluded: 1,
		},
	}
	inv := BuildRepoInventory(ev)
	if len(inv) != 2 {
		t.Fatalf("len=%d", len(inv))
	}
	if inv[0].RepoName != "org/heavy" || inv[0].Role != RepoRolePrimary {
		t.Fatalf("primary mismatch: %+v", inv[0])
	}
	if inv[1].Role != RepoRoleMinor && inv[1].Role != RepoRoleSupporting {
		t.Fatalf("expected minor or supporting for light repo, got %q", inv[1].Role)
	}
	if inv[0].ActivityScore < inv[1].ActivityScore {
		t.Fatalf("heavy should score higher: %d vs %d", inv[0].ActivityScore, inv[1].ActivityScore)
	}
}

func TestMergeAllReposAccountedFor_keepsModelMention(t *testing.T) {
	t.Parallel()
	inv := []RepoInventoryEntry{{RepoName: "a/b", Role: RepoRolePrimary, ActivityScore: 10}}
	existing := []RepoAccountedFor{{Repo: "a/b", Role: "supporting", MustMention: true, SuggestedMention: "model line"}}
	out := mergeAllReposAccountedFor(inv, existing)
	if len(out) != 1 || out[0].SuggestedMention != "model line" {
		t.Fatalf("%+v", out)
	}
}

func TestMissingReposInDraft(t *testing.T) {
	t.Parallel()
	inv := []RepoInventoryEntry{{RepoName: "org/a"}, {RepoName: "org/b"}}
	d := finalStoryDraft{
		StoryHook:   "Work in org/a continued.",
		TopProjects: []finalTopProject{{Repo: "org/b", Summary: "x"}},
	}
	m := missingReposInDraft(inv, d)
	if len(m) != 0 {
		t.Fatalf("expected none missing, got %v", m)
	}
	d2 := finalStoryDraft{StoryHook: "Only org/a."}
	if m := missingReposInDraft(inv, d2); len(m) != 1 || m[0] != "org/b" {
		t.Fatalf("got %v", m)
	}
}

func TestMinTopProjectsRequiredV2(t *testing.T) {
	t.Parallel()
	if n := MinTopProjectsRequiredV2(10, 3, false); n != 3 {
		t.Fatalf("got %d", n)
	}
	if n := MinTopProjectsRequiredV2(10, 7, false); n != 5 {
		t.Fatalf("got %d", n)
	}
	if n := MinTopProjectsRequiredV2(10, 2, true); n != 0 {
		t.Fatalf("short note: %d", n)
	}
}

func TestTitleExactRecentConflict(t *testing.T) {
	t.Parallel()
	if titleExactRecentConflict("Hello World", []string{"hello world"}) == "" {
		t.Fatal("expected conflict")
	}
	if titleExactRecentConflict("Distinct Title", []string{"Other"}) != "" {
		t.Fatal("unexpected conflict")
	}
}

func TestApplySoftPhraseSoftening(t *testing.T) {
	t.Parallel()
	d := finalStoryDraft{StoryHook: "This period saw refactors land in the service."}
	applySoftPhraseSoftening(&d)
	if strings.Contains(strings.ToLower(d.StoryHook), "this period saw") {
		t.Fatalf("still contains phrase: %q", d.StoryHook)
	}
}
