// Package appdata resolves application data paths for Katha (macOS product: Application Support layout).
package appdata

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// ResolveAppDataPath returns the full path to filename inside the Katha app data directory.
//
// Uses os.UserConfigDir()/Katha (on macOS: ~/Library/Application Support/Katha/<filename>).
// The parent directory is created if missing.
func ResolveAppDataPath(filename string) (string, error) {
	if strings.TrimSpace(filename) == "" {
		return "", fmt.Errorf("appdata: empty filename")
	}

	root, err := appDataRoot()
	if err != nil {
		return "", err
	}

	if err := os.MkdirAll(root, 0o755); err != nil {
		return "", fmt.Errorf("appdata: mkdir %q: %w", root, err)
	}

	return filepath.Join(root, filename), nil
}

func appDataRoot() (string, error) {
	cfg, err := os.UserConfigDir()
	if err != nil || cfg == "" {
		return fallbackRoot()
	}
	return filepath.Join(cfg, "Katha"), nil
}

func fallbackRoot() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		return "", fmt.Errorf("appdata: no config dir and no home: %w", err)
	}
	return filepath.Join(home, ".local", "share", "katha"), nil
}
