package ollama

import "testing"

func TestNormalizeBaseURL(t *testing.T) {
	t.Parallel()
	if got := NormalizeBaseURL(""); got != DefaultBaseURL {
		t.Fatalf("empty: %q", got)
	}
	if got := NormalizeBaseURL("127.0.0.1:11434"); got != "http://127.0.0.1:11434" {
		t.Fatalf("host:port: %q", got)
	}
	if got := NormalizeBaseURL("http://localhost:11434/"); got != "http://localhost:11434" {
		t.Fatalf("trim slash: %q", got)
	}
}
