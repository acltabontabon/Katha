package ollama

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/acltabontabon/katha/internal/homebrew"
)

type apiTagsResult struct {
	OK      bool
	Status  int
	Models  []string
	ErrText string
}

func displayOllamaAddr(base string) string {
	base = strings.TrimSuffix(strings.TrimSpace(base), "/")
	if strings.HasPrefix(base, "http://") {
		return strings.TrimPrefix(base, "http://")
	}
	if strings.HasPrefix(base, "https://") {
		return strings.TrimPrefix(base, "https://")
	}
	return base
}

func (b *DefaultOllamaBootstrapper) fetchAPITags(ctx context.Context, base string) apiTagsResult {
	u := strings.TrimSuffix(base, "/") + "/api/tags"
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return apiTagsResult{ErrText: err.Error()}
	}
	res, err := b.httpClient.Do(req)
	if err != nil {
		return apiTagsResult{ErrText: err.Error()}
	}
	defer res.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(res.Body, 2<<20))
	if res.StatusCode < 200 || res.StatusCode > 299 {
		msg := strings.TrimSpace(string(body))
		if msg == "" {
			msg = http.StatusText(res.StatusCode)
		}
		return apiTagsResult{Status: res.StatusCode, ErrText: msg}
	}
	models, err := parseTagsModelsJSON(body)
	if err != nil {
		return apiTagsResult{Status: res.StatusCode, ErrText: err.Error()}
	}
	return apiTagsResult{OK: true, Status: res.StatusCode, Models: models}
}

// parseTagsModelsJSON extracts model names from GET /api/tags JSON.
func parseTagsModelsJSON(body []byte) ([]string, error) {
	var parsed struct {
		Models []struct {
			Name string `json:"name"`
		} `json:"models"`
	}
	if err := json.Unmarshal(body, &parsed); err != nil {
		return nil, err
	}
	out := make([]string, 0, len(parsed.Models))
	for _, m := range parsed.Models {
		if n := strings.TrimSpace(m.Name); n != "" {
			out = append(out, n)
		}
	}
	return out, nil
}

func modelInstalledInList(want string, names []string) bool {
	want = strings.TrimSpace(want)
	for _, n := range names {
		if strings.EqualFold(strings.TrimSpace(n), want) {
			return true
		}
	}
	return false
}

func (b *DefaultOllamaBootstrapper) lookupOllamaCLI(ctx context.Context) (path string, ok bool) {
	_ = ctx
	if p, err := exec.LookPath("ollama"); err == nil && p != "" {
		return p, true
	}
	// macOS GUI apps (including release builds opened from Finder) often get a minimal PATH
	// without Homebrew. Brew still installs ollama next to brew; resolve the same way as install.
	if runtime.GOOS == "darwin" {
		res := homebrew.ResolveHomebrew()
		if res.Found && res.Path != "" {
			candidate := filepath.Join(filepath.Dir(res.Path), "ollama")
			if homebrew.IsExecutableFile(candidate) {
				return candidate, true
			}
		}
		for _, candidate := range []string{"/opt/homebrew/bin/ollama", "/usr/local/bin/ollama"} {
			if homebrew.IsExecutableFile(candidate) {
				return candidate, true
			}
		}
	}
	return "", false
}

func ollamaDesktopAppPath() string {
	return "/Applications/Ollama.app"
}

func detectDesktopApp() (string, bool) {
	appPath := ollamaDesktopAppPath()
	if st, err := os.Stat(appPath); err == nil && st.IsDir() {
		return appPath, true
	}
	return appPath, false
}

func detectRunningOllamaProcesses(ctx context.Context) []OllamaProcess {
	cmd := exec.CommandContext(ctx, "ps", "-axo", "pid=,command=")
	out, err := cmd.Output()
	if err != nil {
		return nil
	}
	lines := strings.Split(string(out), "\n")
	outProcs := make([]OllamaProcess, 0, 2)
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) < 2 {
			continue
		}
		pidText := strings.TrimSpace(fields[0])
		command := strings.TrimSpace(strings.TrimPrefix(line, pidText))
		lower := strings.ToLower(command)
		if !strings.Contains(lower, "ollama") {
			continue
		}
		pid := 0
		_, _ = fmt.Sscanf(pidText, "%d", &pid)
		if pid <= 0 {
			continue
		}
		outProcs = append(outProcs, OllamaProcess{
			PID:     pid,
			Command: command,
		})
	}
	return outProcs
}

func isCustomEndpoint(base string) bool {
	left := strings.TrimSuffix(strings.TrimSpace(base), "/")
	right := strings.TrimSuffix(strings.TrimSpace(DefaultEndpoint), "/")
	return !strings.EqualFold(left, right)
}
