package gitlab

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestClientUsesAPIv4Path(t *testing.T) {
	var gotPath string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		_, _ = w.Write([]byte(`{}`))
	}))
	t.Cleanup(srv.Close)

	apiBase := APIBase(srv.URL)
	c := NewClient()
	_, err := c.GetJSON(context.Background(), apiBase, "/user", "tok", nil, &map[string]interface{}{})
	if err != nil {
		t.Fatal(err)
	}
	if gotPath != "/api/v4/user" {
		t.Fatalf("path=%q", gotPath)
	}
}

func TestEncodeProjectPathEscapesSlashes(t *testing.T) {
	got := EncodeProjectPath("group/sub/project")
	if got != "group%2Fsub%2Fproject" {
		t.Fatalf("got %q", got)
	}
}

func TestGetJSON429ReturnsRateLimited(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusTooManyRequests)
		_, _ = w.Write([]byte(`{}`))
	}))
	t.Cleanup(srv.Close)

	apiBase := APIBase(srv.URL)
	c := NewClient()
	_, err := c.GetJSON(context.Background(), apiBase, "/projects", "tok", nil, nil)
	if err == nil {
		t.Fatal("expected error")
	}
	if !errors.Is(err, ErrRateLimited) {
		t.Fatalf("got %v", err)
	}
}
