package gitlab

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/acltabontabon/katha/internal/source"
)

func projectPathSuffix(r *http.Request) string {
	ep := r.URL.EscapedPath()
	const prefix = "/api/v4/projects/"
	if !strings.HasPrefix(ep, prefix) {
		return ""
	}
	return strings.TrimPrefix(ep, prefix)
}

func TestFetchActivity_returnsEventsAndCommits(t *testing.T) {
	t.Parallel()
	tsIn := time.Date(2026, 2, 10, 12, 0, 0, 0, time.UTC)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/api/v4/user":
			_ = json.NewEncoder(w).Encode(map[string]any{"id": 1, "username": "alice", "email": "alice@company.com", "public_email": ""})
		case r.URL.Path == "/api/v4/events":
			_ = json.NewEncoder(w).Encode([]gitlabEvent{})
		case r.URL.Path == "/api/v4/projects" && r.Method == http.MethodGet:
			_ = json.NewEncoder(w).Encode([]projectResp{{
				ID:                1,
				PathWithNamespace: "g/p",
				Path:              "p",
				WebURL:            "http://example.com/g/p",
				DefaultBranch:     "main",
			}})
		case r.URL.Path == "/api/v4/projects/1/events":
			_ = json.NewEncoder(w).Encode([]gitlabEvent{{
				ID:         9001,
				ProjectID:  1,
				ActionName: "pushed",
				TargetType: "",
				CreatedAt:  tsIn.Format(time.RFC3339),
				AuthorID:   1,
				AuthorUser: "alice",
				PushData: &struct {
					CommitCount int    `json:"commit_count"`
					Action      string `json:"action"`
					RefType     string `json:"ref_type"`
					CommitFrom  string `json:"commit_from"`
					CommitTo    string `json:"commit_to"`
					Ref         string `json:"ref"`
					CommitTitle string `json:"commit_title"`
				}{CommitTitle: "Fix bug", CommitTo: "abc123def456", Ref: "main"},
			}})
		case strings.HasPrefix(r.URL.Path, "/api/v4/projects/1/repository/commits"):
			_ = json.NewEncoder(w).Encode([]commitResp{{
				ID:            "fullsha1",
				ShortID:       "fullsha1",
				Title:         "Commit title",
				Message:       "msg",
				AuthorName:    "Alice",
				AuthorEmail:   "alice@company.com",
				AuthoredDate:  tsIn.Format(time.RFC3339),
				CommittedDate: tsIn.Format(time.RFC3339),
				WebURL:        "http://example.com/g/p/-/commit/fullsha1",
			}})
		case strings.HasPrefix(r.URL.Path, "/api/v4/projects/1/merge_requests"):
			_ = json.NewEncoder(w).Encode([]mrResp{})
		case strings.HasPrefix(r.URL.Path, "/api/v4/projects/1/issues"):
			_ = json.NewEncoder(w).Encode([]issueResp{})
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(srv.Close)

	cfg := source.Config{
		Provider: source.IDGitLab,
		Token:    "tok",
		GitLab: source.GitLabConfig{
			BaseURL:              srv.URL,
			Scope:                source.GitLabScopeUser,
			IncludeMergeRequests: true,
			IncludeIssues:        true,
		},
	}
	q := source.ActivityQuery{
		RangeStart: time.Date(2026, 2, 1, 0, 0, 0, 0, time.UTC),
		RangeEnd:   time.Date(2026, 2, 28, 23, 59, 59, 0, time.UTC),
	}
	p := NewProviderWithLogger(nil, noopLogger{})
	res, err := p.FetchActivity(context.Background(), cfg, q)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Commits) == 0 {
		t.Fatal("expected commits matching user email")
	}
	if len(res.ExtraRaw) == 0 {
		t.Fatal("expected ExtraRaw from project events")
	}
	if res.GitLabOwnership == nil || res.GitLabOwnership.IncludedCommits != 1 {
		t.Fatalf("ownership diagnostics: %+v", res.GitLabOwnership)
	}
}

func TestFetchActivity_emptyEventsUsesCommitFallback(t *testing.T) {
	t.Parallel()
	tsIn := time.Date(2026, 3, 5, 10, 0, 0, 0, time.UTC)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/api/v4/user":
			_ = json.NewEncoder(w).Encode(map[string]any{"id": 1, "username": "alice", "email": "alice@example.com"})
		case r.URL.Path == "/api/v4/events":
			_ = json.NewEncoder(w).Encode([]gitlabEvent{})
		case r.URL.Path == "/api/v4/projects":
			_ = json.NewEncoder(w).Encode([]projectResp{{
				ID:                42,
				PathWithNamespace: "grp/proj",
				Path:              "proj",
				WebURL:            "http://example.com/grp/proj",
				DefaultBranch:     "main",
			}})
		case r.URL.Path == "/api/v4/projects/42/events":
			_ = json.NewEncoder(w).Encode([]gitlabEvent{})
		case strings.HasPrefix(r.URL.Path, "/api/v4/projects/42/repository/commits"):
			_ = json.NewEncoder(w).Encode([]commitResp{{
				ID:            "deadbeef",
				ShortID:       "deadbeef",
				Title:         "Fallback commit",
				Message:       "Fallback commit",
				AuthorName:    "Alice",
				AuthorEmail:   "alice@example.com",
				AuthoredDate:  tsIn.Format(time.RFC3339),
				CommittedDate: tsIn.Format(time.RFC3339),
				WebURL:        "http://example.com/grp/proj/-/commit/deadbeef",
			}})
		case strings.HasPrefix(r.URL.Path, "/api/v4/projects/42/merge_requests"):
			_ = json.NewEncoder(w).Encode([]mrResp{})
		case strings.HasPrefix(r.URL.Path, "/api/v4/projects/42/issues"):
			_ = json.NewEncoder(w).Encode([]issueResp{})
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(srv.Close)

	cfg := source.Config{
		Provider: source.IDGitLab,
		Token:    "tok",
		GitLab: source.GitLabConfig{
			BaseURL:              srv.URL,
			Scope:                source.GitLabScopeUser,
			IncludeMergeRequests: true,
			IncludeIssues:        true,
		},
	}
	q := source.ActivityQuery{
		RangeStart: time.Date(2026, 3, 1, 0, 0, 0, 0, time.UTC),
		RangeEnd:   time.Date(2026, 3, 31, 0, 0, 0, 0, time.UTC),
	}
	p := NewProviderWithLogger(nil, noopLogger{})
	res, err := p.FetchActivity(context.Background(), cfg, q)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Commits) == 0 {
		t.Fatal("expected fallback commits when events empty")
	}
}

func TestFetchActivity_filtersEventsByDateRange(t *testing.T) {
	t.Parallel()
	tsIn := time.Date(2026, 4, 10, 10, 0, 0, 0, time.UTC)
	tsOut := time.Date(2026, 1, 1, 10, 0, 0, 0, time.UTC)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/api/v4/user":
			_ = json.NewEncoder(w).Encode(map[string]any{"id": 1, "email": "alice@example.com"})
		case r.URL.Path == "/api/v4/events":
			_ = json.NewEncoder(w).Encode([]gitlabEvent{})
		case r.URL.Path == "/api/v4/projects":
			_ = json.NewEncoder(w).Encode([]projectResp{{
				ID:                7,
				PathWithNamespace: "a/b",
				Path:              "b",
				WebURL:            "http://example.com/a/b",
				DefaultBranch:     "main",
			}})
		case r.URL.Path == "/api/v4/projects/7/events":
			_ = json.NewEncoder(w).Encode([]gitlabEvent{
				{ID: 1, ProjectID: 7, ActionName: "opened", TargetType: "Issue", TargetIID: 1, TargetTitle: "In", CreatedAt: tsIn.Format(time.RFC3339), AuthorID: 1},
				{ID: 2, ProjectID: 7, ActionName: "closed", TargetType: "Issue", TargetIID: 2, TargetTitle: "Out", CreatedAt: tsOut.Format(time.RFC3339), AuthorID: 1},
			})
		case strings.HasPrefix(r.URL.Path, "/api/v4/projects/7/repository/commits"):
			if r.URL.Query().Get("since") != "" {
				_ = json.NewEncoder(w).Encode([]commitResp{})
				return
			}
			_ = json.NewEncoder(w).Encode([]commitResp{})
		case strings.HasPrefix(r.URL.Path, "/api/v4/projects/7/merge_requests"):
			_ = json.NewEncoder(w).Encode([]mrResp{})
		case strings.HasPrefix(r.URL.Path, "/api/v4/projects/7/issues"):
			_ = json.NewEncoder(w).Encode([]issueResp{})
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(srv.Close)

	cfg := source.Config{
		Provider: source.IDGitLab,
		Token:    "tok",
		GitLab: source.GitLabConfig{
			BaseURL:              srv.URL,
			Scope:                source.GitLabScopeUser,
			IncludeMergeRequests: true,
			IncludeIssues:        true,
		},
	}
	q := source.ActivityQuery{
		RangeStart: time.Date(2026, 4, 1, 0, 0, 0, 0, time.UTC),
		RangeEnd:   time.Date(2026, 4, 30, 0, 0, 0, 0, time.UTC),
	}
	p := NewProviderWithLogger(nil, noopLogger{})
	res, err := p.FetchActivity(context.Background(), cfg, q)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.ExtraRaw) != 1 {
		t.Fatalf("expected 1 event in range, got %d", len(res.ExtraRaw))
	}
}

func TestFetchActivity_projectsScopePartial404(t *testing.T) {
	t.Parallel()
	tsIn := time.Date(2026, 5, 1, 12, 0, 0, 0, time.UTC)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/api/v4/user":
			_ = json.NewEncoder(w).Encode(map[string]any{"id": 1, "email": "alice@example.com"})
		case projectPathSuffix(r) == "good%2Fproj" || projectPathSuffix(r) == "good/proj":
			_ = json.NewEncoder(w).Encode(projectResp{
				ID:                99,
				PathWithNamespace: "good/proj",
				Path:              "proj",
				WebURL:            "http://example.com/good/proj",
				DefaultBranch:     "main",
			})
		case projectPathSuffix(r) == "missing%2Fproj" || projectPathSuffix(r) == "missing/proj":
			w.WriteHeader(http.StatusNotFound)
			return
		case r.URL.Path == "/api/v4/projects/99/events":
			_ = json.NewEncoder(w).Encode([]gitlabEvent{{
				ID: 3, ProjectID: 99, ActionName: "opened", TargetType: "Issue", TargetIID: 5,
				TargetTitle: "Hi", CreatedAt: tsIn.Format(time.RFC3339), AuthorID: 1,
			}})
		case strings.HasPrefix(r.URL.Path, "/api/v4/projects/99/repository/commits"):
			_ = json.NewEncoder(w).Encode([]commitResp{})
		case strings.HasPrefix(r.URL.Path, "/api/v4/projects/99/merge_requests"):
			_ = json.NewEncoder(w).Encode([]mrResp{})
		case strings.HasPrefix(r.URL.Path, "/api/v4/projects/99/issues"):
			_ = json.NewEncoder(w).Encode([]issueResp{})
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(srv.Close)

	cfg := source.Config{
		Provider: source.IDGitLab,
		Token:    "tok",
		GitLab: source.GitLabConfig{
			BaseURL:              srv.URL,
			Scope:                source.GitLabScopeProjects,
			ProjectPaths:         []string{"good/proj", "missing/proj"},
			IncludeMergeRequests: true,
			IncludeIssues:        true,
		},
	}
	q := source.ActivityQuery{
		RangeStart: time.Date(2026, 4, 15, 0, 0, 0, 0, time.UTC),
		RangeEnd:   time.Date(2026, 5, 15, 0, 0, 0, 0, time.UTC),
	}
	p := NewProviderWithLogger(nil, noopLogger{})
	res, err := p.FetchActivity(context.Background(), cfg, q)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.PartialFailures) == 0 {
		t.Fatal("expected partial failure for missing project")
	}
	if len(res.ExtraRaw) == 0 {
		t.Fatal("expected activity from good project")
	}
}

func TestFetchActivity_ErrNoOwnedWhenCommitsNotMine(t *testing.T) {
	t.Parallel()
	tsIn := time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/api/v4/user":
			_ = json.NewEncoder(w).Encode(map[string]any{"id": 1, "email": "me@mine.com"})
		case r.URL.Path == "/api/v4/events":
			_ = json.NewEncoder(w).Encode([]gitlabEvent{})
		case r.URL.Path == "/api/v4/projects":
			_ = json.NewEncoder(w).Encode([]projectResp{{
				ID:                1,
				PathWithNamespace: "g/p",
				Path:              "p",
				WebURL:            "http://example.com/g/p",
				DefaultBranch:     "main",
			}})
		case r.URL.Path == "/api/v4/projects/1/events":
			_ = json.NewEncoder(w).Encode([]gitlabEvent{})
		case strings.HasPrefix(r.URL.Path, "/api/v4/projects/1/repository/commits"):
			_ = json.NewEncoder(w).Encode([]commitResp{{
				ID:            "sha1",
				ShortID:       "sha1",
				Title:         "Other",
				Message:       "Other",
				AuthorEmail:   "other@else.com",
				AuthoredDate:  tsIn.Format(time.RFC3339),
				CommittedDate: tsIn.Format(time.RFC3339),
				WebURL:        "http://example.com/g/p/-/commit/sha1",
			}})
		case strings.HasPrefix(r.URL.Path, "/api/v4/projects/1/merge_requests"):
			_ = json.NewEncoder(w).Encode([]mrResp{})
		case strings.HasPrefix(r.URL.Path, "/api/v4/projects/1/issues"):
			_ = json.NewEncoder(w).Encode([]issueResp{})
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(srv.Close)

	cfg := source.Config{
		Provider: source.IDGitLab,
		Token:    "tok",
		GitLab: source.GitLabConfig{
			BaseURL:              srv.URL,
			Scope:                source.GitLabScopeUser,
			IncludeMergeRequests: true,
			IncludeIssues:        true,
		},
	}
	q := source.ActivityQuery{
		RangeStart: time.Date(2026, 5, 15, 0, 0, 0, 0, time.UTC),
		RangeEnd:   time.Date(2026, 6, 15, 0, 0, 0, 0, time.UTC),
	}
	p := NewProviderWithLogger(nil, noopLogger{})
	res, err := p.FetchActivity(context.Background(), cfg, q)
	if res == nil {
		t.Fatal("expected result with diagnostics")
	}
	if !errors.Is(err, ErrNoOwnedGitLabActivity) {
		t.Fatalf("want ErrNoOwnedGitLabActivity, got %v", err)
	}
	if len(res.ToRawActivities()) != 0 {
		t.Fatalf("pipeline must not see excluded commits, got %d raw rows", len(res.ToRawActivities()))
	}
	if res.GitLabOwnership == nil || res.GitLabOwnership.FetchedCommits == 0 {
		t.Fatalf("expected fetched commit diagnostics %+v", res.GitLabOwnership)
	}
}

func TestFetchActivity_MRIssueAuthorshipFilter(t *testing.T) {
	t.Parallel()
	ts := time.Date(2026, 7, 10, 10, 0, 0, 0, time.UTC)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/api/v4/user":
			_ = json.NewEncoder(w).Encode(map[string]any{"id": 10, "email": "a@a.com"})
		case r.URL.Path == "/api/v4/events":
			_ = json.NewEncoder(w).Encode([]gitlabEvent{})
		case r.URL.Path == "/api/v4/projects":
			_ = json.NewEncoder(w).Encode([]projectResp{{
				ID:                3,
				PathWithNamespace: "grp/x",
				Path:              "x",
				WebURL:            "http://example.com/grp/x",
				DefaultBranch:     "main",
			}})
		case r.URL.Path == "/api/v4/projects/3/events":
			_ = json.NewEncoder(w).Encode([]gitlabEvent{})
		case strings.HasPrefix(r.URL.Path, "/api/v4/projects/3/repository/commits"):
			_ = json.NewEncoder(w).Encode([]commitResp{{
				ID: "c1", ShortID: "c1", Title: "mine", Message: "m",
				AuthorEmail: "a@a.com", AuthoredDate: ts.Format(time.RFC3339),
				CommittedDate: ts.Format(time.RFC3339), WebURL: "http://example.com/grp/x/-/commit/c1",
			}})
		case strings.HasPrefix(r.URL.Path, "/api/v4/projects/3/merge_requests"):
			_ = json.NewEncoder(w).Encode([]mrResp{
				{IID: 1, Title: "Mine", State: "opened", CreatedAt: ts.Format(time.RFC3339), UpdatedAt: ts.Format(time.RFC3339), WebURL: "http://example.com/grp/x/-/merge_requests/1", Author: authorRef{ID: 10}},
				{IID: 2, Title: "Theirs", State: "opened", CreatedAt: ts.Format(time.RFC3339), UpdatedAt: ts.Format(time.RFC3339), WebURL: "http://example.com/grp/x/-/merge_requests/2", Author: authorRef{ID: 99}},
			})
		case strings.HasPrefix(r.URL.Path, "/api/v4/projects/3/issues"):
			_ = json.NewEncoder(w).Encode([]issueResp{
				{IID: 1, Title: "My issue", State: "opened", CreatedAt: ts.Format(time.RFC3339), UpdatedAt: ts.Format(time.RFC3339), WebURL: "http://example.com/grp/x/-/issues/1", Author: authorRef{ID: 10}},
				{IID: 2, Title: "Their issue", State: "opened", CreatedAt: ts.Format(time.RFC3339), UpdatedAt: ts.Format(time.RFC3339), WebURL: "http://example.com/grp/x/-/issues/2", Author: authorRef{ID: 88}},
			})
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(srv.Close)

	cfg := source.Config{
		Provider: source.IDGitLab,
		Token:    "tok",
		GitLab: source.GitLabConfig{
			BaseURL:              srv.URL,
			Scope:                source.GitLabScopeUser,
			IncludeMergeRequests: true,
			IncludeIssues:        true,
		},
	}
	q := source.ActivityQuery{
		RangeStart: time.Date(2026, 7, 1, 0, 0, 0, 0, time.UTC),
		RangeEnd:   time.Date(2026, 7, 31, 0, 0, 0, 0, time.UTC),
	}
	p := NewProviderWithLogger(nil, noopLogger{})
	res, err := p.FetchActivity(context.Background(), cfg, q)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.PullRequests) != 1 || res.PullRequests[0].Number != 1 {
		t.Fatalf("MRs: %+v", res.PullRequests)
	}
	if len(res.Issues) != 1 || res.Issues[0].Number != 1 {
		t.Fatalf("issues: %+v", res.Issues)
	}
	if res.GitLabOwnership == nil || res.GitLabOwnership.IncludedMRs != 1 || res.GitLabOwnership.ExcludedMRsNotMine != 1 {
		t.Fatalf("MR ownership diag: %+v", res.GitLabOwnership)
	}
	if res.GitLabOwnership.IncludedIssues != 1 || res.GitLabOwnership.ExcludedIssuesNotMine != 1 {
		t.Fatalf("issue ownership diag: %+v", res.GitLabOwnership)
	}
	raw := res.ToRawActivities()
	if len(raw) != 3 {
		t.Fatalf("want 1 commit + 1 MR + 1 issue in raw pipeline, got %d", len(raw))
	}
	if len(res.Repositories) != 1 || res.Repositories[0].CommitCount != 1 || res.Repositories[0].PullRequestCount != 1 || res.Repositories[0].IssueCount != 1 {
		t.Fatalf("repo rollup should reflect only included activity: %+v", res.Repositories)
	}
}
