package pipeline

import (
	"fmt"
	"testing"

	"Katha/internal/domain"
)

func TestBuildRepoEvidenceForRepo_RanksAndCaps(t *testing.T) {
	t.Parallel()
	acts := []preparedActivity{
		{Type: string(domain.ActivityCommit), Title: "docs: readme touch", Timestamp: "2026-01-15T12:00:00Z"},
		{Type: string(domain.ActivityCommit), Title: "feat: add auth flow", Timestamp: "2026-01-16T12:00:00Z"},
		{Type: string(domain.ActivityCommit), Title: "fix: handle timeout", Timestamp: "2026-01-17T12:00:00Z"},
		{Type: string(domain.ActivityPR), Title: "Add retries", Timestamp: "2026-01-18T12:00:00Z"},
	}
	ev := buildRepoEvidenceForRepo("acme/app", acts)
	if ev.Repo != "acme/app" {
		t.Fatalf("repo: %q", ev.Repo)
	}
	if len(ev.CommitMessages) < 2 {
		t.Fatalf("expected ranked commits, got %#v", ev.CommitMessages)
	}
	if ev.CommitMessages[0] != "feat: add auth flow" {
		t.Fatalf("feat should rank first, got %q", ev.CommitMessages[0])
	}
	if len(ev.PRTitles) != 1 {
		t.Fatalf("pr titles: %#v", ev.PRTitles)
	}
	if ev.DateRange == "" {
		t.Fatal("expected date range")
	}
}

func TestBuildRepoEvidenceForRepo_CapsAtFifteen(t *testing.T) {
	t.Parallel()
	var acts []preparedActivity
	for i := 0; i < 25; i++ {
		acts = append(acts, preparedActivity{
			Type:      string(domain.ActivityCommit),
			Title:     fmt.Sprintf("feat: unique workstream item %d with enough length", i),
			Timestamp: "2026-01-15T12:00:00Z",
		})
	}
	ev := buildRepoEvidenceForRepo("big/repo", acts)
	if len(ev.CommitMessages) > evidenceCommitCap {
		t.Fatalf("expected at most %d commits, got %d", evidenceCommitCap, len(ev.CommitMessages))
	}
	if ev.CommitsOmitted < 1 {
		t.Fatalf("expected some omitted, got omitted=%d", ev.CommitsOmitted)
	}
}

func TestBuildRepoEvidenceForRepo_DedupesCommits(t *testing.T) {
	t.Parallel()
	acts := []preparedActivity{
		{Type: string(domain.ActivityCommit), Title: "fix: bug", Timestamp: "2026-01-15T12:00:00Z"},
		{Type: string(domain.ActivityCommit), Title: "fix: bug", Timestamp: "2026-01-16T12:00:00Z"},
	}
	ev := buildRepoEvidenceForRepo("r/x", acts)
	if len(ev.CommitMessages) != 1 {
		t.Fatalf("expected dedupe, got %#v", ev.CommitMessages)
	}
}
