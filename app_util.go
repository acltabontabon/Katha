package main

import (
	"os"
	"path/filepath"
)

func maxInt(a int, b int) int {
	if a > b {
		return a
	}
	return b
}

func defaultSettingsPath() string {
	configDir, err := os.UserConfigDir()
	if err != nil || configDir == "" {
		return filepath.Join(".", ".katha-settings.json")
	}
	return filepath.Join(configDir, "Katha", "settings.json")
}
