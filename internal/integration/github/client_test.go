package github

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/acltabontabon/katha/internal/domain"
)

func TestFetchActivityAggregatesFromMultipleSources(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/user":
			_, _ = w.Write([]byte(`{"login":"alice","avatar_url":"https://example.com/a.png"}`))
		case r.URL.Path == "/users/alice/events":
			_, _ = w.Write([]byte(`[{"id":"evt-1","type":"PushEvent","created_at":"2026-04-28T10:00:00Z","repo":{"name":"acme/repo-a"},"payload":{"size":2}}]`))
		case r.URL.Path == "/search/issues" && strings.Contains(r.URL.Query().Get("q"), "is:pr"):
			_, _ = w.Write([]byte(`{"items":[{"id":11,"title":"Add reporting page","html_url":"https://github.com/acme/repo-a/pull/11","updated_at":"2026-04-29T10:00:00Z","repository_url":"https://api.github.com/repos/acme/repo-a","pull_request":{"url":"x"}}]}`))
		case r.URL.Path == "/search/issues" && strings.Contains(r.URL.Query().Get("q"), "is:issue"):
			_, _ = w.Write([]byte(`{"items":[{"id":21,"title":"Fix crash","html_url":"https://github.com/acme/repo-a/issues/21","updated_at":"2026-04-30T10:00:00Z","repository_url":"https://api.github.com/repos/acme/repo-a"}]}`))
		case r.URL.Path == "/user/repos":
			_, _ = w.Write([]byte(`[{"full_name":"acme/repo-a","name":"repo-a","private":false},{"full_name":"acme/repo-b","name":"repo-b","private":true}]`))
		case r.URL.Path == "/repos/acme/repo-a/commits":
			_, _ = w.Write([]byte(`[{"sha":"abc","html_url":"https://github.com/acme/repo-a/commit/abc","author":{"login":"alice"},"commit":{"message":"feat: add report","author":{"name":"Alice","email":"alice@example.com","date":"2026-04-30T08:00:00Z"}}}]`))
		case r.URL.Path == "/repos/acme/repo-b/commits":
			w.WriteHeader(http.StatusForbidden)
			_, _ = w.Write([]byte(`{"message":"forbidden"}`))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer server.Close()

	originalBaseURL := baseURL
	baseURL = server.URL
	defer func() { baseURL = originalBaseURL }()

	client := NewClient()
	tr := domain.TimeRange{
		Preset: domain.RangeWeekly,
		From:   time.Date(2026, time.April, 24, 0, 0, 0, 0, time.UTC),
		To:     time.Date(2026, time.May, 1, 0, 0, 0, 0, time.UTC),
	}

	result, err := client.FetchActivity(context.Background(), "token", tr)
	if err != nil {
		t.Fatalf("FetchActivity returned unexpected error: %v", err)
	}
	if len(result.Activities) != 4 {
		t.Fatalf("expected 4 activities, got %d", len(result.Activities))
	}
	if result.Summary.CommitCount != 2 {
		t.Fatalf("expected 2 commits, got %d", result.Summary.CommitCount)
	}
	if result.Summary.PullRequestCount != 1 {
		t.Fatalf("expected 1 pull request, got %d", result.Summary.PullRequestCount)
	}
	if result.Summary.IssueCount != 1 {
		t.Fatalf("expected 1 issue, got %d", result.Summary.IssueCount)
	}
	if result.Summary.RepositoryCount != 2 {
		t.Fatalf("expected repository count 2, got %d", result.Summary.RepositoryCount)
	}
	if result.Summary.SkippedRepoCount != 1 {
		t.Fatalf("expected skipped repositories 1, got %d", result.Summary.SkippedRepoCount)
	}
	if result.Summary.PartialFailureCount != 1 {
		t.Fatalf("expected partial failure count 1, got %d", result.Summary.PartialFailureCount)
	}
}

func TestFetchActivityNoResultsReturnsErrNoActivity(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/user":
			_, _ = w.Write([]byte(`{"login":"alice","avatar_url":"https://example.com/a.png"}`))
		case "/users/alice/events", "/search/issues", "/repos/acme/repo-a/commits":
			if r.URL.Path == "/search/issues" {
				_, _ = w.Write([]byte(`{"items":[]}`))
				return
			}
			_, _ = w.Write([]byte(`[]`))
		case "/user/repos":
			_, _ = w.Write([]byte(`[{"full_name":"acme/repo-a","name":"repo-a","private":false}]`))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer server.Close()

	originalBaseURL := baseURL
	baseURL = server.URL
	defer func() { baseURL = originalBaseURL }()

	client := NewClient()
	tr := domain.TimeRange{
		Preset: domain.RangeWeekly,
		From:   time.Date(2026, time.April, 24, 0, 0, 0, 0, time.UTC),
		To:     time.Date(2026, time.May, 1, 0, 0, 0, 0, time.UTC),
	}

	_, err := client.FetchActivity(context.Background(), "token", tr)
	var ghErr *Error
	if !errorsAs(err, &ghErr) {
		t.Fatalf("expected github error, got %v", err)
	}
	if ghErr.Code != ErrNoActivity {
		t.Fatalf("expected ErrNoActivity, got %s", ghErr.Code)
	}
}

func TestFetchActivityInvalidToken(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/user" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		w.WriteHeader(http.StatusNotFound)
	}))
	defer server.Close()

	originalBaseURL := baseURL
	baseURL = server.URL
	defer func() { baseURL = originalBaseURL }()

	client := NewClient()
	tr := domain.TimeRange{From: time.Now().AddDate(0, 0, -7), To: time.Now(), Preset: domain.RangeWeekly}
	_, err := client.FetchActivity(context.Background(), "bad-token", tr)
	var ghErr *Error
	if !errorsAs(err, &ghErr) {
		t.Fatalf("expected github error, got %v", err)
	}
	if ghErr.Code != ErrBadCredentials {
		t.Fatalf("expected ErrBadCredentials, got %s", ghErr.Code)
	}
}

func TestFetchActivityRateLimit(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/user":
			_, _ = w.Write([]byte(`{"login":"alice","avatar_url":"https://example.com/a.png"}`))
		case "/user/repos":
			w.WriteHeader(http.StatusForbidden)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer server.Close()

	originalBaseURL := baseURL
	baseURL = server.URL
	defer func() { baseURL = originalBaseURL }()

	client := NewClient()
	tr := domain.TimeRange{From: time.Now().AddDate(0, 0, -7), To: time.Now(), Preset: domain.RangeWeekly}
	_, err := client.FetchActivity(context.Background(), "token", tr)
	var ghErr *Error
	if !errorsAs(err, &ghErr) {
		t.Fatalf("expected github error, got %v", err)
	}
	if ghErr.Code != ErrRateLimited {
		t.Fatalf("expected ErrRateLimited, got %s", ghErr.Code)
	}
}

func errorsAs(err error, target **Error) bool {
	if err == nil {
		return false
	}
	typed, ok := err.(*Error)
	if !ok {
		return false
	}
	*target = typed
	return true
}
