package appdata

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestResolveAppDataPath(t *testing.T) {
	if runtime.GOOS != "darwin" {
		t.Skip("Katha ships for macOS; layout assertion runs on darwin CI and local Mac dev")
	}
	tmp := t.TempDir()
	t.Setenv("HOME", tmp)
	cfg := filepath.Join(tmp, "Library", "Application Support")
	if err := os.MkdirAll(cfg, 0o755); err != nil {
		t.Fatal(err)
	}
	p, err := ResolveAppDataPath("katha.db")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(p, "Application Support") || !strings.HasSuffix(p, filepath.Join("Katha", "katha.db")) {
		t.Fatalf("unexpected darwin path: %s", p)
	}
}
