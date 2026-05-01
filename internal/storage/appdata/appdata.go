// Package appdata resolves OS-approved application data paths for Katha.
package appdata

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

// ResolveAppDataPath returns the full path to filename inside the Katha app data directory.
//
// Layout:
//   - macOS: ~/Library/Application Support/Katha/<filename>
//   - Windows: %APPDATA%\Katha\<filename>
//   - Linux: $XDG_DATA_HOME/katha/<filename> or ~/.local/share/katha/<filename>
//
// The parent directory is created if missing.
func ResolveAppDataPath(filename string) (string, error) {
	if strings.TrimSpace(filename) == "" {
		return "", fmt.Errorf("appdata: empty filename")
	}

	root, err := appDataRoot()
	if err != nil {
		return "", err
	}

	dirPerms := os.FileMode(0o755)
	if runtime.GOOS == "linux" {
		dirPerms = 0o700
	}

	if err := os.MkdirAll(root, dirPerms); err != nil {
		return "", fmt.Errorf("appdata: mkdir %q: %w", root, err)
	}

	return filepath.Join(root, filename), nil
}

func appDataRoot() (string, error) {
	switch runtime.GOOS {
	case "linux":
		return linuxDataRoot()
	case "darwin", "windows":
		cfg, err := os.UserConfigDir()
		if err != nil || cfg == "" {
			return fallbackRoot()
		}
		return filepath.Join(cfg, "Katha"), nil
	default:
		cfg, err := os.UserConfigDir()
		if err != nil || cfg == "" {
			return fallbackRoot()
		}
		return filepath.Join(cfg, "Katha"), nil
	}
}

func linuxDataRoot() (string, error) {
	xdg := strings.TrimSpace(os.Getenv("XDG_DATA_HOME"))
	if xdg != "" {
		return filepath.Join(xdg, "katha"), nil
	}
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		return "", fmt.Errorf("appdata: user home: %w", err)
	}
	return filepath.Join(home, ".local", "share", "katha"), nil
}

func fallbackRoot() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		return "", fmt.Errorf("appdata: no config dir and no home: %w", err)
	}
	return filepath.Join(home, ".local", "share", "katha"), nil
}
