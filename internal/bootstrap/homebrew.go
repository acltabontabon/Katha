package bootstrap

import (
	"context"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

// PATH prepended for brew subprocesses so GUI-launched Katha finds Homebrew deps.
const brewSubprocessPATH = "/opt/homebrew/bin:/usr/local/bin:/usr/bin:/bin:/usr/sbin:/sbin"

type HomebrewDetectionReason string

const (
	HomebrewReasonPATH                HomebrewDetectionReason = "PATH"
	HomebrewReasonAppleSiliconDefault HomebrewDetectionReason = "APPLE_SILICON_DEFAULT"
	HomebrewReasonIntelDefault        HomebrewDetectionReason = "INTEL_DEFAULT"
	HomebrewReasonNotFound            HomebrewDetectionReason = "NOT_FOUND"
)

// HomebrewResolveResult is the outcome of locating the brew executable.
type HomebrewResolveResult struct {
	Found           bool                    `json:"found"`
	Path            string                  `json:"path"`
	DetectionReason HomebrewDetectionReason `json:"detectionReason"`
}

type brewFallback struct {
	path   string
	reason HomebrewDetectionReason
}

var defaultBrewFallbacks = []brewFallback{
	{"/opt/homebrew/bin/brew", HomebrewReasonAppleSiliconDefault},
	{"/usr/local/bin/brew", HomebrewReasonIntelDefault},
}

// ResolveHomebrew locates brew: PATH first, then Apple Silicon and Intel default paths.
func ResolveHomebrew() HomebrewResolveResult {
	return resolveHomebrew(os.Getenv("PATH"), defaultBrewFallbacks)
}

func resolveHomebrew(pathEnv string, fallbacks []brewFallback) HomebrewResolveResult {
	if p, ok := lookBrewInPATH(pathEnv); ok {
		return HomebrewResolveResult{Found: true, Path: p, DetectionReason: HomebrewReasonPATH}
	}
	for _, fb := range fallbacks {
		if isExecutableFile(fb.path) {
			return HomebrewResolveResult{Found: true, Path: fb.path, DetectionReason: fb.reason}
		}
	}
	return HomebrewResolveResult{Found: false, Path: "", DetectionReason: HomebrewReasonNotFound}
}

func lookBrewInPATH(pathEnv string) (string, bool) {
	for _, dir := range filepath.SplitList(pathEnv) {
		if dir == "" {
			dir = "."
		}
		p := filepath.Join(dir, "brew")
		if !isExecutableFile(p) {
			continue
		}
		abs, err := filepath.Abs(p)
		if err != nil {
			log.Printf("katha bootstrap: brew in PATH abs error: %v", err)
			continue
		}
		return abs, true
	}
	return "", false
}

func isExecutableFile(path string) bool {
	info, err := os.Stat(path)
	if err != nil || info.IsDir() {
		return false
	}
	if runtime.GOOS == "windows" {
		return strings.EqualFold(filepath.Ext(path), ".exe")
	}
	return info.Mode().Perm()&0111 != 0
}

// brewSubprocessEnv returns a copy of the current environment with PATH set for brew children.
func brewSubprocessEnv() []string {
	const prefix = "PATH="
	env := os.Environ()
	out := make([]string, 0, len(env)+1)
	replaced := false
	for _, e := range env {
		if strings.HasPrefix(e, prefix) {
			out = append(out, prefix+brewSubprocessPATH)
			replaced = true
			continue
		}
		out = append(out, e)
	}
	if !replaced {
		out = append(out, prefix+brewSubprocessPATH)
	}
	return out
}

// newBrewInstallOllamaCommand builds exec.CommandContext(ctx, brewPath, "install", "ollama") with brewSubprocessEnv.
func newBrewInstallOllamaCommand(ctx context.Context, brewPath string) *exec.Cmd {
	cmd := exec.CommandContext(ctx, brewPath, "install", "ollama")
	cmd.Env = brewSubprocessEnv()
	return cmd
}
