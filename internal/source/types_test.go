package source_test

import (
	"testing"
	"time"

	"github.com/acltabontabon/katha/internal/domain"
	"github.com/acltabontabon/katha/internal/source"
)

func TestToRawActivitiesSetsSourceAndKinds(t *testing.T) {
	ts := time.Date(2026, 1, 2, 15, 4, 5, 0, time.UTC)
	n := &source.NormalizedActivityResult{
		Provider: source.IDGitLab,
		Commits: []source.NormalizedCommit{
			{
				Provider:     source.IDGitLab,
				RepoFullName: "g/p",
				ID:           "abc",
				ShortID:      "abc123",
				Message:      "hello\nworld",
				AuthoredAt:   ts,
				WebURL:       "https://gitlab.com/g/p/-/commit/abc",
			},
		},
		PullRequests: []source.NormalizedPullRequest{
			{
				Provider:     source.IDGitLab,
				RepoFullName: "g/p",
				Number:       7,
				Title:        "MR",
				UpdatedAt:    ts,
				WebURL:       "https://gitlab.com/g/p/-/merge_requests/7",
			},
		},
		Issues: []source.NormalizedIssue{
			{
				Provider:     source.IDGitLab,
				RepoFullName: "g/p",
				Number:       3,
				Title:        "Issue",
				UpdatedAt:    ts,
				WebURL:       "https://gitlab.com/g/p/-/issues/3",
			},
		},
	}
	raw := n.ToRawActivities()
	if len(raw) != 3 {
		t.Fatalf("len=%d", len(raw))
	}
	for _, a := range raw {
		if a.Source != source.IDGitLab {
			t.Fatalf("source %q", a.Source)
		}
	}
	if raw[0].Type != domain.ActivityCommit || raw[1].Type != domain.ActivityPR || raw[2].Type != domain.ActivityIssue {
		t.Fatalf("types: %+v %+v %+v", raw[0].Type, raw[1].Type, raw[2].Type)
	}
}

func TestToRawActivitiesAppendsExtraRaw(t *testing.T) {
	ts := time.Date(2026, 1, 2, 15, 4, 5, 0, time.UTC)
	n := &source.NormalizedActivityResult{
		Provider: source.IDGitLab,
		ExtraRaw: []domain.RawActivity{
			{ID: "x1", Source: source.IDGitLab, Type: domain.ActivityFeature, Title: "Extra", Timestamp: ts, Repo: "g/p"},
		},
	}
	raw := n.ToRawActivities()
	if len(raw) != 1 || raw[0].ID != "x1" {
		t.Fatalf("got %+v", raw)
	}
}
