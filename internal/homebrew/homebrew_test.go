package homebrew

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestResolveHomebrew_foundInPATH(t *testing.T) {
	if runtime.GOOS != "darwin" && runtime.GOOS != "linux" {
		t.Skip("Homebrew integration targets macOS; Unix executable-bit tests run on darwin/linux")
	}
	dir := t.TempDir()
	brew := filepath.Join(dir, "brew")
	if err := os.WriteFile(brew, []byte("#!/bin/sh\necho\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	pathEnv := dir + string(filepath.ListSeparator) + "/usr/bin"
	res := resolveHomebrew(pathEnv, nil)
	if !res.Found {
		t.Fatalf("want found, got %+v", res)
	}
	if res.DetectionReason != HomebrewReasonPATH {
		t.Fatalf("want PATH reason, got %s", res.DetectionReason)
	}
	if !filepath.IsAbs(res.Path) {
		t.Fatalf("want absolute path, got %q", res.Path)
	}
	if got, want := filepath.Clean(res.Path), filepath.Clean(brew); got != want {
		t.Fatalf("path: got %q want %q", got, want)
	}
}

func TestResolveHomebrew_appleSiliconDefault(t *testing.T) {
	if runtime.GOOS != "darwin" && runtime.GOOS != "linux" {
		t.Skip("Homebrew integration targets macOS; Unix executable-bit tests run on darwin/linux")
	}
	dir := t.TempDir()
	p := filepath.Join(dir, "brew")
	if err := os.WriteFile(p, []byte("#!/bin/sh\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	fallbacks := []brewFallback{{p, HomebrewReasonAppleSiliconDefault}}
	res := resolveHomebrew("", fallbacks)
	if !res.Found || res.Path != p || res.DetectionReason != HomebrewReasonAppleSiliconDefault {
		t.Fatalf("got %+v", res)
	}
}

func TestResolveHomebrew_intelDefault(t *testing.T) {
	if runtime.GOOS != "darwin" && runtime.GOOS != "linux" {
		t.Skip("Homebrew integration targets macOS; Unix executable-bit tests run on darwin/linux")
	}
	dir := t.TempDir()
	missing := filepath.Join(dir, "missing-brew")
	p := filepath.Join(dir, "brew")
	if err := os.WriteFile(p, []byte("#!/bin/sh\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	fallbacks := []brewFallback{
		{missing, HomebrewReasonAppleSiliconDefault},
		{p, HomebrewReasonIntelDefault},
	}
	res := resolveHomebrew("", fallbacks)
	if !res.Found || res.Path != p || res.DetectionReason != HomebrewReasonIntelDefault {
		t.Fatalf("got %+v", res)
	}
}

func TestResolveHomebrew_notFound(t *testing.T) {
	res := resolveHomebrew("", []brewFallback{{filepath.Join(t.TempDir(), "nope"), HomebrewReasonAppleSiliconDefault}})
	if res.Found || res.DetectionReason != HomebrewReasonNotFound || res.Path != "" {
		t.Fatalf("got %+v", res)
	}
}

func TestResolveHomebrew_PATHBeatsFallback(t *testing.T) {
	if runtime.GOOS != "darwin" && runtime.GOOS != "linux" {
		t.Skip("Homebrew integration targets macOS; Unix executable-bit tests run on darwin/linux")
	}
	dirPATH := t.TempDir()
	brewPATH := filepath.Join(dirPATH, "brew")
	if err := os.WriteFile(brewPATH, []byte("#!/bin/sh\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	dirFB := t.TempDir()
	brewFB := filepath.Join(dirFB, "brew")
	if err := os.WriteFile(brewFB, []byte("#!/bin/sh\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	pathEnv := dirPATH + string(filepath.ListSeparator) + "/usr/bin"
	fallbacks := []brewFallback{{brewFB, HomebrewReasonAppleSiliconDefault}}
	res := resolveHomebrew(pathEnv, fallbacks)
	if !res.Found || res.DetectionReason != HomebrewReasonPATH {
		t.Fatalf("got %+v", res)
	}
	if filepath.Clean(res.Path) != filepath.Clean(brewPATH) {
		t.Fatalf("want PATH brew %q got %q", brewPATH, res.Path)
	}
}

func TestNewBrewInstallOllamaCommand_usesAbsoluteBrewPath(t *testing.T) {
	ctx := context.Background()
	want := "/opt/homebrew/bin/brew"
	cmd := NewBrewInstallOllamaCommand(ctx, want)
	if len(cmd.Args) < 1 || cmd.Args[0] != want {
		t.Fatalf("Args[0]=%q full Args=%v", cmd.Args[0], cmd.Args)
	}
	if cmd.Args[0] == "brew" {
		t.Fatal("install must not invoke bare brew name as argv0")
	}
}

func TestBrewSubprocessEnv_setsPATH(t *testing.T) {
	t.Setenv("PATH", "/only/nope")
	env := brewSubprocessEnv()
	var pathVal string
	for _, e := range env {
		if strings.HasPrefix(e, "PATH=") {
			pathVal = strings.TrimPrefix(e, "PATH=")
			break
		}
	}
	if pathVal != brewSubprocessPATH {
		t.Fatalf("PATH=%q want %q", pathVal, brewSubprocessPATH)
	}
}
