package ollama

import (
	"os"
	"strings"
	"sync"
)

// DefaultBaseURL is the default Ollama HTTP API base (no trailing slash).
const DefaultBaseURL = "http://127.0.0.1:11434"

var mu sync.RWMutex
var appHostOverride string

// SetAppHostOverride sets the Ollama base URL from persisted app settings.
// Pass an empty string to rely only on OLLAMA_HOST or the default.
func SetAppHostOverride(host string) {
	mu.Lock()
	appHostOverride = strings.TrimSpace(host)
	mu.Unlock()
}

// ResetAppHostOverrideForTest clears the app override (for tests).
func ResetAppHostOverrideForTest() {
	mu.Lock()
	appHostOverride = ""
	mu.Unlock()
}

// ResolveBaseURL returns the Ollama HTTP API base URL without a trailing slash.
// Precedence: app settings override, OLLAMA_HOST environment variable, default.
func ResolveBaseURL() string {
	mu.RLock()
	h := appHostOverride
	mu.RUnlock()
	if h != "" {
		return NormalizeBaseURL(h)
	}
	if e := strings.TrimSpace(os.Getenv("OLLAMA_HOST")); e != "" {
		return NormalizeBaseURL(e)
	}
	return DefaultBaseURL
}

// NormalizeBaseURL ensures a full http(s) URL with no trailing slash.
func NormalizeBaseURL(s string) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return DefaultBaseURL
	}
	if !strings.HasPrefix(s, "http://") && !strings.HasPrefix(s, "https://") {
		s = "http://" + s
	}
	return strings.TrimSuffix(s, "/")
}

// APIURL joins a path such as "/api/tags" onto the resolved base URL.
func APIURL(path string) string {
	base := ResolveBaseURL()
	if path == "" {
		return base
	}
	if path[0] != '/' {
		path = "/" + path
	}
	return base + path
}
