package gitlab

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"Katha/internal/source"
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
			_ = json.NewEncoder(w).Encode(map[string]any{"id": 1, "username": "alice", "email": "alice@company.com"})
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
				AuthorName:    "Bob",
				AuthorEmail:   "bob@users.noreply.example.com",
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
		t.Fatal("expected commits despite noreply author email mismatch with /user")
	}
	if len(res.ExtraRaw) == 0 {
		t.Fatal("expected ExtraRaw from project events")
	}
}

func TestFetchActivity_emptyEventsUsesCommitFallback(t *testing.T) {
	t.Parallel()
	tsIn := time.Date(2026, 3, 5, 10, 0, 0, 0, time.UTC)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/api/v4/user":
			_ = json.NewEncoder(w).Encode(map[string]any{"id": 1, "username": "alice"})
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
			_ = json.NewEncoder(w).Encode(map[string]any{"id": 1})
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
				{ID: 1, ProjectID: 7, ActionName: "opened", TargetType: "Issue", TargetIID: 1, TargetTitle: "In", CreatedAt: tsIn.Format(time.RFC3339)},
				{ID: 2, ProjectID: 7, ActionName: "closed", TargetType: "Issue", TargetIID: 2, TargetTitle: "Out", CreatedAt: tsOut.Format(time.RFC3339)},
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
			_ = json.NewEncoder(w).Encode(map[string]any{"id": 1})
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
				TargetTitle: "Hi", CreatedAt: tsIn.Format(time.RFC3339),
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
