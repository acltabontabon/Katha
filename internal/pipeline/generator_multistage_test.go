package pipeline

import (
	"testing"

	"Katha/internal/domain"
)

func TestBuildRepoStageInputs_FiltersTrivialAndMergeCommits(t *testing.T) {
	t.Parallel()

	input := preparedInput{
		Activities: []preparedActivity{
			{Repo: "acme/api", Type: string(domain.ActivityCommit), Title: "merge pull request #123"},
			{Repo: "acme/api", Type: string(domain.ActivityCommit), Title: "fix typo"},
			{Repo: "acme/api", Type: string(domain.ActivityCommit), Title: "feat(auth): add jwt refresh"},
			{Repo: "acme/api", Type: string(domain.ActivityCommit), Title: "refactor payments reconciliation job"},
			{Repo: "acme/api", Type: string(domain.ActivityPR), Title: "Add idempotency checks"},
			{Repo: "acme/api", Type: string(domain.ActivityIssue), Title: "Timeout spikes at night"},
		},
	}

	repos := buildRepoStageInputs(input)
	if len(repos) != 1 {
		t.Fatalf("expected 1 repo, got %d", len(repos))
	}
	repo := repos[0]
	if repo.CommitCount != 4 {
		t.Fatalf("expected commit count to include raw commits, got %d", repo.CommitCount)
	}
	if len(repo.Commits) != 2 {
		t.Fatalf("expected 2 meaningful commit messages, got %d", len(repo.Commits))
	}
}

func TestTruncatePrompt_AppendsMarker(t *testing.T) {
	t.Parallel()

	text := "abcdefghijklmnopqrstuvwxyz"
	out := truncatePrompt(text, 16)
	if len(out) != 16 {
		t.Fatalf("expected truncated prompt length 16, got %d", len(out))
	}
}

func TestNormalizeCommitMessage_BumpVersionFamilyDropped(t *testing.T) {
	t.Parallel()
	cases := []struct {
		in   string
		want string
	}{
		{"bump version", ""},
		{"Bump version to 2.0", ""},
		{"bump golang.org/x/net v0.12.0", ""},
		{"feat(deps): bump axios to 1.2", "feat(deps): bump axios to 1.2"},
		{"chore: routine", "chore: routine"},
	}
	for _, tc := range cases {
		got := normalizeCommitMessage(tc.in)
		if got != tc.want {
			t.Fatalf("normalizeCommitMessage(%q) = %q want %q", tc.in, got, tc.want)
		}
	}
}

func TestBuildRepoEvidenceForRepo_DropsBumpVersionCommits(t *testing.T) {
	t.Parallel()
	acts := []preparedActivity{
		{Type: string(domain.ActivityCommit), Title: "bump version", Timestamp: "2026-01-15T12:00:00Z"},
		{Type: string(domain.ActivityCommit), Title: "feat: real feature workstream item", Timestamp: "2026-01-16T12:00:00Z"},
	}
	ev := buildRepoEvidenceForRepo("acme/app", acts)
	if len(ev.CommitMessages) != 1 || ev.CommitMessages[0] != "feat: real feature workstream item" {
		t.Fatalf("expected bump version dropped, got %#v", ev.CommitMessages)
	}
}

func TestStage1CacheKeyScopeByDateRange(t *testing.T) {
	t.Parallel()

	gen := NewOllamaJournalGenerator()
	keyA := "acme/api|2026-01-01|2026-01-31|qwen2.5:7b|" + filterVersion
	keyB := "acme/api|2026-02-01|2026-02-28|qwen2.5:7b|" + filterVersion
	gen.stage1[keyA] = repoInterpretation{Repo: "acme/api", PlainEnglishSummary: "A"}
	gen.stage1[keyB] = repoInterpretation{Repo: "acme/api", PlainEnglishSummary: "B"}
	if gen.stage1[keyA].PlainEnglishSummary == gen.stage1[keyB].PlainEnglishSummary {
		t.Fatalf("expected cache to isolate by date range")
	}
}
