package appdata

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestResolveAppDataPath(t *testing.T) {
	tmp := t.TempDir()
	t.Setenv("HOME", tmp)

	switch runtime.GOOS {
	case "linux":
		t.Setenv("XDG_DATA_HOME", filepath.Join(tmp, "xdg-data"))
		p, err := ResolveAppDataPath("katha.db")
		if err != nil {
			t.Fatal(err)
		}
		wantSuffix := filepath.Join("xdg-data", "katha", "katha.db")
		if !strings.HasSuffix(p, filepath.Clean(wantSuffix)) {
			t.Fatalf("got %q, want suffix %q", p, wantSuffix)
		}
	case "darwin":
		// UserConfigDir uses HOME/Library/Application Support on darwin.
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
	case "windows":
		t.Setenv("AppData", filepath.Join(tmp, "AppData", "Roaming"))
		p, err := ResolveAppDataPath("katha.db")
		if err != nil {
			t.Fatal(err)
		}
		if !strings.HasSuffix(p, filepath.Join("Katha", "katha.db")) {
			t.Fatalf("unexpected windows path: %s", p)
		}
	default:
		p, err := ResolveAppDataPath("katha.db")
		if err != nil {
			t.Fatal(err)
		}
		if !strings.HasSuffix(p, filepath.Join("Katha", "katha.db")) {
			t.Fatalf("unexpected path: %s", p)
		}
	}
}
