package bootstrap

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"Katha/internal/ollama"
)

func TestParseTagsModelsJSON_detectsQwen38b(t *testing.T) {
	body := `{"models":[{"name":"qwen3:8b","model":"qwen3:8b","size":1}]}`
	names, err := parseTagsModelsJSON([]byte(body))
	if err != nil {
		t.Fatal(err)
	}
	if len(names) != 1 || names[0] != "qwen3:8b" {
		t.Fatalf("got %#v", names)
	}
	if !modelInstalledInList("qwen3:8b", names) {
		t.Fatal("expected model match")
	}
	if modelInstalledInList("llama3:latest", names) {
		t.Fatal("unexpected match")
	}
}

func TestProbe_APIReachable_CLIMissing_readyWhenModelPresent(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/tags" {
			http.NotFound(w, r)
			return
		}
		_, _ = w.Write([]byte(`{"models":[{"name":"qwen3:8b"}]}`))
	}))
	defer srv.Close()
	ollama.SetAppHostOverride(srv.URL)
	t.Cleanup(ollama.ResetAppHostOverrideForTest)

	t.Setenv("PATH", t.TempDir())

	b := NewOllamaBootstrapper()
	_, cliOnDisk := b.lookupOllamaCLI(context.Background())
	p := b.Probe(context.Background(), "qwen3:8b")
	if cliOnDisk {
		// Release-style empty PATH still resolves Homebrew’s ollama binary → treat as full ready.
		if p.Readiness != ProbeStatusReady {
			t.Fatalf("status=%q msg=%q (cli on disk)", p.Readiness, p.ErrorMessage)
		}
		if !p.Running || !p.Installed || !p.ModelPresent || !p.CanGenerate || !p.CLIFound {
			t.Fatalf("running=%v installed=%v model=%v cli=%v", p.Running, p.Installed, p.ModelPresent, p.CLIFound)
		}
		return
	}
	if p.Readiness != ProbeStatusServerRunningCLIMissing {
		t.Fatalf("status=%q msg=%q", p.Readiness, p.ErrorMessage)
	}
	if !p.Running || !p.Installed || !p.ModelPresent || !p.CanGenerate {
		t.Fatalf("running=%v installed=%v model=%v", p.Running, p.Installed, p.ModelPresent)
	}
	if !p.APIServerReachable || p.CLIFound {
		t.Fatalf("diag api=%v cli=%v", p.APIServerReachable, p.CLIFound)
	}
}

func TestProbe_APIReachable_modelMissing(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"models":[{"name":"llama3:latest"}]}`))
	}))
	defer srv.Close()
	ollama.SetAppHostOverride(srv.URL)
	t.Cleanup(ollama.ResetAppHostOverrideForTest)
	t.Setenv("PATH", t.TempDir())

	b := NewOllamaBootstrapper()
	p := b.Probe(context.Background(), "qwen3:8b")
	if p.Readiness != ProbeStatusModelMissing {
		t.Fatalf("status=%q", p.Readiness)
	}
	if p.Running != true || p.ModelPresent || !p.CanPullModel {
		t.Fatalf("running=%v modelPresent=%v", p.Running, p.ModelPresent)
	}
}

func TestProbe_APIUnreachable_installNeeded(t *testing.T) {
	ollama.SetAppHostOverride(ollama.DefaultBaseURL)
	t.Cleanup(ollama.ResetAppHostOverrideForTest)
	t.Setenv("PATH", t.TempDir())

	b := NewOllamaBootstrapper()
	if b.fetchAPITags(context.Background(), b.baseURL()).OK {
		t.Skip("default Ollama endpoint is reachable on this machine; cannot assert not_installed")
	}
	p := b.Probe(context.Background(), "qwen3:8b")
	_, cliOnDisk := b.lookupOllamaCLI(context.Background())
	if cliOnDisk {
		if p.Readiness != ProbeStatusNotRunning {
			t.Fatalf("status=%q (ollama binary present off minimal PATH)", p.Readiness)
		}
		if !p.CLIFound || p.APIServerReachable || !p.CanStart {
			t.Fatalf("cli=%v api=%v canStart=%v", p.CLIFound, p.APIServerReachable, p.CanStart)
		}
		return
	}
	if p.Readiness != ProbeStatusNotInstalled {
		t.Fatalf("status=%q", p.Readiness)
	}
	if p.CLIFound || p.APIServerReachable {
		t.Fatal("expected no cli and no api")
	}
	if !p.CanInstall {
		t.Fatal("expected canInstall")
	}
}

func TestProbe_APIUnreachable_notRunningWhenCLIFound(t *testing.T) {
	ollama.SetAppHostOverride(ollama.DefaultBaseURL)
	t.Cleanup(ollama.ResetAppHostOverrideForTest)

	dir := t.TempDir()
	fake := filepath.Join(dir, "ollama")
	if err := os.WriteFile(fake, []byte("#!/bin/sh\nexit 0\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", strings.Join([]string{dir, os.Getenv("PATH")}, string(os.PathListSeparator)))

	b := NewOllamaBootstrapper()
	if b.fetchAPITags(context.Background(), b.baseURL()).OK {
		t.Skip("default Ollama endpoint is reachable on this machine; cannot assert not_running")
	}
	p := b.Probe(context.Background(), "qwen3:8b")
	if p.Readiness != ProbeStatusNotRunning {
		t.Fatalf("status=%q", p.Readiness)
	}
	if !p.CLIFound || p.APIServerReachable {
		t.Fatal("expected cli without api")
	}
	if !p.CanStart {
		t.Fatal("expected canStart")
	}
}

func TestProbe_APIUnreachable_customEndpoint(t *testing.T) {
	ollama.SetAppHostOverride("http://127.0.0.1:15555")
	t.Cleanup(ollama.ResetAppHostOverrideForTest)
	t.Setenv("PATH", t.TempDir())

	b := NewOllamaBootstrapper()
	p := b.Probe(context.Background(), "qwen3:8b")
	if p.Readiness != ProbeStatusEndpointUnreachable {
		t.Fatalf("status=%q", p.Readiness)
	}
}

func TestPullModelStream_postsToHTTPAPI(t *testing.T) {
	ch := make(chan string, 1)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/api/pull" {
			http.NotFound(w, r)
			return
		}
		ch <- r.URL.Path
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"status":"success"}` + "\n"))
	}))
	defer srv.Close()
	ollama.SetAppHostOverride(srv.URL)
	t.Cleanup(ollama.ResetAppHostOverrideForTest)

	b := NewOllamaBootstrapper()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := b.pullModelStream(ctx, "qwen3:8b", nil); err != nil {
		t.Fatal(err)
	}
	select {
	case p := <-ch:
		if p != "/api/pull" {
			t.Fatalf("path %q", p)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("no request")
	}
}

func TestProbe_diagnosticsSeparateAPIAndCLI(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"models":[]}`))
	}))
	defer srv.Close()
	ollama.SetAppHostOverride(srv.URL)
	t.Cleanup(ollama.ResetAppHostOverrideForTest)
	t.Setenv("PATH", t.TempDir())

	b := NewOllamaBootstrapper()
	p := b.Probe(context.Background(), "qwen3:8b")
	if p.Details.APIEndpoint == "" {
		t.Fatal("expected endpoint")
	}
	if !p.Details.APIReachable {
		t.Fatal("api should be reachable")
	}
	if p.Details.APIError != "" {
		t.Fatalf("unexpected api error %q", p.Details.APIError)
	}
}
