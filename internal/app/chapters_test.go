package app

import (
	"testing"

	"github.com/acltabontabon/katha/internal/domain"
)

func TestSourceCountsForPersistUsesDiagnosticsActivity(t *testing.T) {
	k := domain.Katha{
		Generation: domain.GenerationInfo{
			Diagnostics: domain.GenerationDiagnostics{ActivityCount: 42},
		},
	}
	s := ActivitySummaryDTO{
		CommitCount:      1,
		PullRequestCount: 2,
		IssueCount:       3,
		RepositoryCount:  4,
	}
	c := sourceCountsForPersist(k, s)
	if c.Activity != 42 {
		t.Fatalf("activity: got %d want 42", c.Activity)
	}
	if c.Commits != 1 || c.PRs != 2 || c.Issues != 3 || c.Repos != 4 {
		t.Fatalf("counts: %+v", c)
	}
}

func TestSourceCountsFallbackWhenDiagnosticsZero(t *testing.T) {
	k := domain.Katha{}
	s := ActivitySummaryDTO{CommitCount: 2, PullRequestCount: 3, IssueCount: 5}
	c := sourceCountsForPersist(k, s)
	if c.Activity != 10 {
		t.Fatalf("got %d", c.Activity)
	}
}
