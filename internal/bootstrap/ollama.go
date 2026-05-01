package bootstrap

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"Katha/internal/ollama"
)

const (
	DefaultModel         = "qwen3:8b"
	DefaultEndpoint      = ollama.DefaultBaseURL
	manualInstallURLMac  = "https://ollama.com/download/mac"
	testPrompt           = "Write one short, grounded sentence about a productive coding day. Plain English. No filler."
	defaultHTTPTimeout   = 25 * time.Second
	defaultStartupWait   = 20 * time.Second
	startupGracePeriod   = 3 * time.Second
	defaultPollingTicker = 750 * time.Millisecond
	testRetryAttempts    = 3
	testRetryDelay       = 1500 * time.Millisecond
)

type SetupStep string

const (
	StepCheckingOllama SetupStep = "Checking Ollama"
	StepInstalling     SetupStep = "Installing Ollama"
	StepStarting       SetupStep = "Starting Ollama"
	StepDownloading    SetupStep = "Downloading model"
	StepLoadingModel   SetupStep = "Loading model"
	StepRunningTest    SetupStep = "Running test"
	StepCompleted      SetupStep = "Completed"
	StepReady          SetupStep = "Ready to write your Katha"
)

type SetupStatus struct {
	Installed          bool     `json:"installed"`
	Running            bool     `json:"running"`
	ModelAvailable     bool     `json:"modelAvailable"`
	TestPassed         bool     `json:"testPassed"`
	TestPreview        string   `json:"testPreview"`
	CurrentStep        string   `json:"currentStep"`
	ErrorMessage       string   `json:"errorMessage"`
	ActionableMessage  string   `json:"actionableMessage"`
	Details            string   `json:"details"`
	ErrorCode          string   `json:"errorCode"`
	ProgressMessage    string   `json:"progressMessage"`
	SuggestedActions   []string `json:"suggestedActions"`
	CanOpenOllama      bool     `json:"canOpenOllama"`
	DownloadCompleted  int64    `json:"downloadCompleted"`
	DownloadTotal      int64    `json:"downloadTotal"`
	DownloadLastStatus string   `json:"downloadLastStatus"`
}

type OllamaBootstrapper interface {
	CheckStatus(ctx context.Context, modelName string) SetupStatus
	// CheckStatusSkipGenerate checks reachability and model presence without calling TestModel or /api/generate.
	CheckStatusSkipGenerate(ctx context.Context, modelName string) SetupStatus
	Bootstrap(ctx context.Context, modelName string, onProgress func(SetupStatus)) SetupStatus
	RunModelTest(ctx context.Context, modelName string) SetupStatus
	Probe(ctx context.Context, modelName string) ReadinessProbe
	IsInstalled(ctx context.Context) bool
	IsRunning(ctx context.Context) bool
	Start(ctx context.Context) error
	// TryAutoStart starts Ollama when the API is unreachable: prefers `ollama serve`
	// if the CLI is on PATH; on macOS opens Ollama.app when the CLI is missing.
	// No-op if the server is already reachable at the configured base URL.
	TryAutoStart(ctx context.Context) error
	EnsureModel(ctx context.Context, modelName string) error
	TestModel(ctx context.Context, modelName string) error
}

// LocalAIDiagnostics captures API vs CLI state for the Local AI setup panel.
type LocalAIDiagnostics struct {
	APIReachable     bool            `json:"apiReachable"`
	APIServerStatus  string          `json:"apiServerStatus"`
	APIEndpoint      string          `json:"apiEndpoint"`
	APIError         string          `json:"apiError"`
	DesktopAppFound  bool            `json:"desktopAppFound"`
	DesktopAppPath   string          `json:"desktopAppPath"`
	CLIFound         bool            `json:"cliFound"`
	CLIPath          string          `json:"cliPath"`
	CLIStatus        string          `json:"cliStatus"`
	RunningProcesses []OllamaProcess `json:"runningProcesses"`
	ExpectedModel    string          `json:"expectedModel"`
	InstalledModels  []string        `json:"installedModels"`
	ModelAvailable   bool            `json:"modelAvailable"`
	ModelStatus      string          `json:"modelStatus"`
	Readiness        string          `json:"readiness"`
	CanGenerate      bool            `json:"canGenerate"`
	CanInstall       bool            `json:"canInstall"`
	CanStart         bool            `json:"canStart"`
	CanPullModel     bool            `json:"canPullModel"`
	LastCheckAt      string          `json:"lastCheckAt"`
	Platform         string          `json:"platform"`
	AppDataPath      string          `json:"appDataPath"`
}

type OllamaProcess struct {
	PID     int    `json:"pid"`
	Command string `json:"command"`
}

// ReadinessProbe is a lightweight, non-generating snapshot of local-AI health.
// Readiness is one of:
// "ready", "server_running_cli_missing", "model_missing", "not_running",
// "not_installed", "endpoint_unreachable", "checking", "error".
type ReadinessProbe struct {
	Provider           string             `json:"provider"`
	Endpoint           string             `json:"endpoint"`
	APIServerReachable bool               `json:"apiServerReachable"`
	APIServerStatus    string             `json:"apiServerStatus"`
	APIServerError     string             `json:"apiServerError"`
	CLIFound           bool               `json:"cliFound"`
	CLIPath            string             `json:"cliPath"`
	CLIStatus          string             `json:"cliStatus"`
	DesktopAppFound    bool               `json:"desktopAppFound"`
	DesktopAppPath     string             `json:"desktopAppPath"`
	RunningProcesses   []OllamaProcess    `json:"runningProcesses"`
	SelectedModel      string             `json:"selectedModel"`
	InstalledModels    []string           `json:"installedModels"`
	ModelAvailable     bool               `json:"modelAvailable"`
	ModelStatus        string             `json:"modelStatus"`
	Readiness          string             `json:"readiness"`
	CanGenerate        bool               `json:"canGenerate"`
	CanInstall         bool               `json:"canInstall"`
	CanStart           bool               `json:"canStart"`
	CanPullModel       bool               `json:"canPullModel"`
	LastCheckedAt      string             `json:"lastCheckedAt"`
	ErrorMessage       string             `json:"errorMessage"`
	Diagnostics        map[string]any     `json:"diagnostics"`
	Details            LocalAIDiagnostics `json:"details"`
	Status             string             `json:"status"` // deprecated alias for readiness
	Installed          bool               `json:"installed"`
	Running            bool               `json:"running"`
	ModelPresent       bool               `json:"modelPresent"`
	ModelName          string             `json:"modelName"` // deprecated alias for selectedModel
}

const (
	ProbeStatusReady                   = "ready"
	ProbeStatusServerRunningCLIMissing = "server_running_cli_missing"
	ProbeStatusModelMissing            = "model_missing"
	ProbeStatusNotRunning              = "not_running"
	ProbeStatusNotInstalled            = "not_installed"
	ProbeStatusEndpointUnreachable     = "endpoint_unreachable"
	ProbeStatusChecking                = "checking"
	ProbeStatusError                   = "error"
)

type DefaultOllamaBootstrapper struct {
	httpClient *http.Client
}

func NewOllamaBootstrapper() *DefaultOllamaBootstrapper {
	return &DefaultOllamaBootstrapper{
		httpClient: &http.Client{Timeout: defaultHTTPTimeout},
	}
}

func (b *DefaultOllamaBootstrapper) baseURL() string {
	return ollama.ResolveBaseURL()
}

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
		res := ResolveHomebrew()
		if res.Found && res.Path != "" {
			candidate := filepath.Join(filepath.Dir(res.Path), "ollama")
			if isExecutableFile(candidate) {
				return candidate, true
			}
		}
		for _, candidate := range []string{"/opt/homebrew/bin/ollama", "/usr/local/bin/ollama"} {
			if isExecutableFile(candidate) {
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

func (b *DefaultOllamaBootstrapper) CheckStatus(ctx context.Context, modelName string) SetupStatus {
	return b.checkStatusCore(ctx, modelName, true)
}

func (b *DefaultOllamaBootstrapper) CheckStatusSkipGenerate(ctx context.Context, modelName string) SetupStatus {
	return b.checkStatusCore(ctx, modelName, false)
}

func (b *DefaultOllamaBootstrapper) checkStatusCore(ctx context.Context, modelName string, runGenerate bool) SetupStatus {
	model := resolveModel(modelName)
	base := b.baseURL()
	status := SetupStatus{
		CurrentStep:     string(StepCheckingOllama),
		ProgressMessage: "Checking your local writer…",
		CanOpenOllama:   runtime.GOOS == "darwin",
	}
	tags := b.fetchAPITags(ctx, base)
	cliPath, cliFound := b.lookupOllamaCLI(ctx)
	_ = cliPath

	if tags.OK {
		status.Installed = true
		status.Running = true
		if !cliFound {
			status.ProgressMessage = "Local writer is running. The Ollama CLI was not found, but Katha can still use the local server."
		} else {
			status.ProgressMessage = "Checking whether your local writer is responding…"
		}
		if !modelInstalledInList(model, tags.Models) {
			status.ErrorCode = string(ErrCodeModelNotFound)
			status.ActionableMessage = fmt.Sprintf("Local writer is running, but %s is not installed yet.", model)
			status.SuggestedActions = []string{
				"Click Set up local AI to download the model.",
				"Keep this app open while the download finishes.",
				fmt.Sprintf("Or run: ollama pull %s", model),
			}
			return status
		}
		status.ProgressMessage = "Checking for the storytelling model…"
		status.ModelAvailable = true
		if !runGenerate {
			status.CurrentStep = string(StepCompleted)
			status.ProgressMessage = "Local writer is reachable and the model is installed."
			return status
		}
		if err := b.TestModel(ctx, model); err != nil {
			friendly, action, code, suggestions := friendlyError(err)
			status.ErrorMessage = friendly
			status.ActionableMessage = action
			status.Details = err.Error()
			status.ErrorCode = string(code)
			status.SuggestedActions = suggestions
			return status
		}
		status.TestPassed = true
		preview, _ := b.testModelPreview(ctx, model)
		status.TestPreview = preview
		status.CurrentStep = string(StepCompleted)
		status.ProgressMessage = "Local writer is ready."
		return status
	}

	status.Running = false
	status.Installed = cliFound
	reachErr := fmt.Sprintf("Katha could not reach Ollama at %s.", displayOllamaAddr(base))
	if cliFound {
		status.ErrorCode = string(ErrCodeNotRunning)
		status.ActionableMessage = reachErr
		status.SuggestedActions = []string{
			"Open the Ollama app or run `ollama serve`, then click Check Again.",
			"Confirm nothing else is blocking the API port.",
		}
		return status
	}
	status.ActionableMessage = reachErr + " Ollama may not be installed on this Mac."
	status.SuggestedActions = []string{
		"Click Set up local AI to install it automatically.",
		"If install does not start, install Ollama manually from " + manualInstallURLMac + ".",
	}
	return status
}

// Probe runs a lightweight local-AI readiness check that does not generate.
func (b *DefaultOllamaBootstrapper) Probe(ctx context.Context, modelName string) ReadinessProbe {
	model := resolveModel(modelName)
	base := b.baseURL()
	checkedAt := time.Now().UTC().Format(time.RFC3339)
	cliPath, cliFound := b.lookupOllamaCLI(ctx)
	desktopPath, desktopFound := detectDesktopApp()
	processes := detectRunningOllamaProcesses(ctx)
	tags := b.fetchAPITags(ctx, base)
	probe := ReadinessProbe{
		Provider:           "ollama",
		Endpoint:           base,
		APIServerReachable: tags.OK,
		APIServerStatus:    "unreachable",
		APIServerError:     strings.TrimSpace(tags.ErrText),
		CLIFound:           cliFound,
		CLIPath:            cliPath,
		CLIStatus:          "missing",
		DesktopAppFound:    desktopFound,
		DesktopAppPath:     desktopPath,
		RunningProcesses:   append([]OllamaProcess(nil), processes...),
		SelectedModel:      model,
		InstalledModels:    append([]string(nil), tags.Models...),
		ModelStatus:        "checking",
		Readiness:          ProbeStatusChecking,
		LastCheckedAt:      checkedAt,
		Status:             ProbeStatusChecking,
		ModelName:          model,
	}
	if cliFound {
		probe.CLIStatus = "found"
	}
	if tags.OK {
		probe.APIServerStatus = "reachable"
		probe.APIServerError = ""
	}
	if tags.OK {
		probe.Running = true
		probe.Installed = true
		probe.ModelAvailable = modelInstalledInList(model, tags.Models)
		probe.ModelPresent = probe.ModelAvailable
		if probe.ModelAvailable {
			probe.ModelStatus = "found"
		} else {
			probe.ModelStatus = "missing"
		}
		if !probe.ModelAvailable {
			probe.Readiness = ProbeStatusModelMissing
			probe.Status = probe.Readiness
			probe.ErrorMessage = fmt.Sprintf("Local writer is running, but %s is not installed yet.", model)
			probe.CanPullModel = true
			probe.CanGenerate = false
			probe.CanInstall = false
			probe.CanStart = false
			probe.Diagnostics = map[string]any{
				"note": "Server reachable but selected model missing.",
			}
			probe.Details = LocalAIDiagnostics{
				APIReachable:     true,
				APIServerStatus:  "reachable",
				APIEndpoint:      base,
				CLIFound:         cliFound,
				CLIPath:          cliPath,
				CLIStatus:        probe.CLIStatus,
				DesktopAppFound:  desktopFound,
				DesktopAppPath:   desktopPath,
				RunningProcesses: append([]OllamaProcess(nil), processes...),
				ExpectedModel:    model,
				InstalledModels:  append([]string(nil), tags.Models...),
				ModelAvailable:   false,
				ModelStatus:      "missing",
				Readiness:        probe.Readiness,
				CanGenerate:      false,
				CanInstall:       false,
				CanStart:         false,
				CanPullModel:     true,
				LastCheckAt:      checkedAt,
				Platform:         runtime.GOOS,
			}
			return probe
		}
		if !cliFound {
			probe.Readiness = ProbeStatusServerRunningCLIMissing
			probe.ErrorMessage = "Local writer ready. Ollama server is running, but the CLI is not installed or not in PATH."
			probe.Diagnostics = map[string]any{
				"note": "Ollama CLI was not found, but the Ollama server is already running. Katha can still use it.",
			}
		} else {
			probe.Readiness = ProbeStatusReady
		}
		probe.Status = probe.Readiness
		probe.CanGenerate = true
		probe.CanInstall = false
		probe.CanStart = false
		probe.CanPullModel = false
		probe.Details = LocalAIDiagnostics{
			APIReachable:     true,
			APIServerStatus:  "reachable",
			APIEndpoint:      base,
			CLIFound:         cliFound,
			CLIPath:          cliPath,
			CLIStatus:        probe.CLIStatus,
			DesktopAppFound:  desktopFound,
			DesktopAppPath:   desktopPath,
			RunningProcesses: append([]OllamaProcess(nil), processes...),
			ExpectedModel:    model,
			InstalledModels:  append([]string(nil), tags.Models...),
			ModelAvailable:   true,
			ModelStatus:      "found",
			Readiness:        probe.Readiness,
			CanGenerate:      true,
			CanInstall:       false,
			CanStart:         false,
			CanPullModel:     false,
			LastCheckAt:      checkedAt,
			Platform:         runtime.GOOS,
		}
		return probe
	}

	probe.Running = false
	probe.Installed = cliFound || desktopFound || len(processes) > 0
	probe.ModelPresent = false
	probe.ModelAvailable = false
	probe.ModelStatus = "checking"
	if probe.APIServerStatus == "" {
		probe.APIServerStatus = "unreachable"
	}
	if probe.APIServerError == "" {
		probe.APIServerError = fmt.Sprintf("Katha could not reach Ollama at %s.", displayOllamaAddr(base))
	}
	if isCustomEndpoint(base) {
		probe.Readiness = ProbeStatusEndpointUnreachable
		probe.ErrorMessage = fmt.Sprintf("Katha could not reach Ollama at %s.", base)
	} else if probe.Installed {
		probe.Readiness = ProbeStatusNotRunning
		probe.ErrorMessage = "Ollama appears to be installed, but the local server is not running."
	} else {
		probe.Readiness = ProbeStatusNotInstalled
		probe.ErrorMessage = "Ollama is not installed."
	}
	probe.Status = probe.Readiness
	probe.CanGenerate = false
	probe.CanPullModel = false
	probe.CanStart = probe.Readiness == ProbeStatusNotRunning
	probe.CanInstall = probe.Readiness == ProbeStatusNotInstalled
	probe.Diagnostics = map[string]any{
		"apiReachable":      false,
		"apiError":          probe.APIServerError,
		"customEndpoint":    isCustomEndpoint(base),
		"runningProcessCnt": len(processes),
	}
	probe.Details = LocalAIDiagnostics{
		APIReachable:     false,
		APIServerStatus:  "unreachable",
		APIEndpoint:      base,
		APIError:         probe.APIServerError,
		CLIFound:         cliFound,
		CLIPath:          cliPath,
		CLIStatus:        probe.CLIStatus,
		DesktopAppFound:  desktopFound,
		DesktopAppPath:   desktopPath,
		RunningProcesses: append([]OllamaProcess(nil), processes...),
		ExpectedModel:    model,
		InstalledModels:  append([]string(nil), tags.Models...),
		ModelAvailable:   false,
		ModelStatus:      probe.ModelStatus,
		Readiness:        probe.Readiness,
		CanGenerate:      false,
		CanInstall:       probe.CanInstall,
		CanStart:         probe.CanStart,
		CanPullModel:     false,
		LastCheckAt:      checkedAt,
		Platform:         runtime.GOOS,
	}
	return probe
}

func (b *DefaultOllamaBootstrapper) Bootstrap(ctx context.Context, modelName string, onProgress func(SetupStatus)) SetupStatus {
	model := resolveModel(modelName)
	status := SetupStatus{
		CurrentStep:     string(StepCheckingOllama),
		ProgressMessage: "Checking your local writer…",
		CanOpenOllama:   runtime.GOOS == "darwin",
	}
	emit := func() {
		if onProgress != nil {
			onProgress(status)
		}
	}
	base := b.baseURL()
	tags := b.fetchAPITags(ctx, base)
	readyForModel := false
	if tags.OK {
		status.Installed = true
		status.Running = true
		status.ProgressMessage = "Local writer is already running."
		emit()
		readyForModel = true
	}

	if !readyForModel {
		_, cliFound := b.lookupOllamaCLI(ctx)
		status.Installed = cliFound
		emit()

		if !cliFound {
			if runtime.GOOS != "darwin" {
				return withError(status, newBootstrapError(ErrCodeInstallUnsupported, errors.New("automatic installation is currently available on macOS only")))
			}
			status.CurrentStep = string(StepInstalling)
			status.ProgressMessage = "Installing Ollama via Homebrew…"
			emit()
			if err := b.installOllama(ctx, func(msg string) {
				status.ProgressMessage = msg
				emit()
			}); err != nil {
				return withError(status, err)
			}
			tags = b.fetchAPITags(ctx, base)
			if tags.OK {
				status.Installed = true
				status.Running = true
				readyForModel = true
			} else {
				_, cliAfter := b.lookupOllamaCLI(ctx)
				if !cliAfter {
					return withError(status, newBootstrapError(ErrCodeNotReachable, fmt.Errorf(
						"after install, Katha could not find the ollama command and could not reach the server at %s (GUI apps often have a minimal PATH; try opening Ollama.app, then Retry)",
						displayOllamaAddr(base),
					)))
				}
				status.Installed = true
			}
		}

		if !readyForModel {
			status.CurrentStep = string(StepStarting)
			status.ProgressMessage = "Starting Ollama in the background…"
			emit()
			if !b.fetchAPITags(ctx, base).OK {
				if err := b.Start(ctx); err != nil {
					return withError(status, err)
				}
				time.Sleep(startupGracePeriod)
				status.ProgressMessage = "Waiting for Ollama to accept connections…"
				emit()
				if err := waitForRunning(ctx, b, defaultStartupWait); err != nil {
					return withError(status, newBootstrapError(ErrCodeTimeout, fmt.Errorf("ollama server fails to start: %w", err)))
				}
			}
			tags = b.fetchAPITags(ctx, base)
			if !tags.OK {
				return withError(status, newBootstrapError(ErrCodeNotReachable, fmt.Errorf("Katha could not reach Ollama at %s", displayOllamaAddr(base))))
			}
			status.Installed = true
			status.Running = true
			emit()
		}
	}

	status.CurrentStep = string(StepDownloading)
	status.DownloadCompleted = 0
	status.DownloadTotal = 0
	status.ProgressMessage = fmt.Sprintf("Downloading model (%s)…", model)
	emit()
	if err := b.ensureModelWithProgress(ctx, model, func(done, total int64, line string) {
		status.DownloadCompleted = done
		status.DownloadTotal = total
		status.DownloadLastStatus = line
		if total > 0 {
			pct := float64(done) * 100 / float64(total)
			status.ProgressMessage = fmt.Sprintf("Downloading model (%s) — %.0f%%", model, pct)
		} else if strings.TrimSpace(line) != "" {
			status.ProgressMessage = fmt.Sprintf("Downloading model (%s) — %s", model, line)
		} else {
			status.ProgressMessage = fmt.Sprintf("Downloading model (%s)…", model)
		}
		emit()
	}); err != nil {
		return withError(status, err)
	}
	status.ModelAvailable = true
	status.DownloadCompleted = 0
	status.DownloadTotal = 0

	status.CurrentStep = string(StepLoadingModel)
	status.ProgressMessage = "Preparing the local model in memory…"
	emit()

	status.CurrentStep = string(StepRunningTest)
	status.ProgressMessage = "Verifying the model can generate a Katha…"
	emit()
	if err := b.TestModel(ctx, model); err != nil {
		return withError(status, err)
	}
	status.TestPassed = true
	preview, _ := b.testModelPreview(ctx, model)
	status.TestPreview = preview
	status.CurrentStep = string(StepCompleted)
	status.ActionableMessage = "Your local writer is ready. Your work will be processed privately on this Mac."
	status.ProgressMessage = "Local writer is ready."
	emit()
	return status
}

func (b *DefaultOllamaBootstrapper) RunModelTest(ctx context.Context, modelName string) SetupStatus {
	model := resolveModel(modelName)
	status := SetupStatus{
		CurrentStep:     string(StepRunningTest),
		ProgressMessage: "Verifying the model can generate a Katha…",
		CanOpenOllama:   runtime.GOOS == "darwin",
	}
	base := b.baseURL()
	tags := b.fetchAPITags(ctx, base)
	if !tags.OK {
		_, cliFound := b.lookupOllamaCLI(ctx)
		status.Installed = cliFound
		status.Running = false
		status.ErrorCode = string(ErrCodeNotRunning)
		status.ActionableMessage = fmt.Sprintf("Katha could not reach Ollama at %s.", displayOllamaAddr(base))
		if cliFound {
			status.SuggestedActions = []string{
				"Open Ollama manually, then click Test again.",
			}
		} else {
			status.SuggestedActions = []string{
				"Run full setup to install Ollama.",
			}
		}
		return status
	}
	status.Installed = true
	status.Running = true
	if !modelInstalledInList(model, tags.Models) {
		status.ErrorCode = string(ErrCodeModelNotFound)
		status.ActionableMessage = fmt.Sprintf("Local writer is running, but %s is not installed yet.", model)
		status.SuggestedActions = []string{
			"Run full setup to download the model.",
			fmt.Sprintf("Or run: ollama pull %s", model),
		}
		return status
	}
	status.ModelAvailable = true
	preview, err := b.testModelPreview(ctx, model)
	if err != nil {
		return withError(status, err)
	}
	status.TestPassed = true
	status.TestPreview = preview
	status.CurrentStep = string(StepCompleted)
	status.ProgressMessage = "Local writer is ready."
	status.ActionableMessage = "Your local writer is ready. Your work will be processed privately on this Mac."
	return status
}

func (b *DefaultOllamaBootstrapper) IsInstalled(ctx context.Context) bool {
	_, ok := b.lookupOllamaCLI(ctx)
	return ok
}

func (b *DefaultOllamaBootstrapper) IsRunning(ctx context.Context) bool {
	return b.fetchAPITags(ctx, b.baseURL()).OK
}

func (b *DefaultOllamaBootstrapper) Start(ctx context.Context) error {
	cli, ok := b.lookupOllamaCLI(ctx)
	if !ok {
		return newBootstrapError(ErrCodeStartFailed, errors.New("ollama CLI not found (check PATH or Homebrew install location)"))
	}
	cmd := exec.CommandContext(ctx, cli, "serve")
	if err := cmd.Start(); err != nil {
		return newBootstrapError(ErrCodeStartFailed, fmt.Errorf("unable to start Ollama: %w", err))
	}
	if err := waitForRunning(ctx, b, defaultStartupWait); err != nil {
		return newBootstrapError(ErrCodeTimeout, fmt.Errorf("ollama server fails to start: %w", err))
	}
	return nil
}

func (b *DefaultOllamaBootstrapper) TryAutoStart(ctx context.Context) error {
	base := b.baseURL()
	if b.fetchAPITags(ctx, base).OK {
		return nil
	}
	_, cliFound := b.lookupOllamaCLI(ctx)
	if cliFound {
		return b.Start(ctx)
	}
	if runtime.GOOS == "darwin" {
		if _, ok := detectDesktopApp(); ok {
			cmd := exec.CommandContext(ctx, "open", "-a", "Ollama")
			if err := cmd.Run(); err != nil {
				return newBootstrapError(ErrCodeStartFailed, fmt.Errorf("unable to open Ollama app: %w", err))
			}
			time.Sleep(startupGracePeriod)
			if err := waitForRunning(ctx, b, defaultStartupWait); err != nil {
				return err
			}
			return nil
		}
	}
	return newBootstrapError(ErrCodeStartFailed, errors.New("Ollama CLI not found and Ollama.app is not installed"))
}

func (b *DefaultOllamaBootstrapper) EnsureModel(ctx context.Context, modelName string) error {
	return b.ensureModelWithProgress(ctx, modelName, nil)
}

func (b *DefaultOllamaBootstrapper) ensureModelWithProgress(ctx context.Context, modelName string, onLine func(done, total int64, status string)) error {
	model := resolveModel(modelName)
	if b.isModelAvailable(ctx, model) {
		return nil
	}
	streamErr := b.pullModelStream(ctx, model, onLine)
	if streamErr != nil || !b.isModelAvailable(ctx, model) {
		cli, ok := b.lookupOllamaCLI(ctx)
		if !ok {
			if streamErr != nil {
				return newBootstrapError(ErrCodeModelPullFailed, fmt.Errorf("pull failed and ollama CLI not found: %w", streamErr))
			}
			return newBootstrapError(ErrCodeModelPullFailed, errors.New("ollama CLI not found for model pull"))
		}
		cmd := exec.CommandContext(ctx, cli, "pull", model)
		output, err2 := cmd.CombinedOutput()
		if err2 != nil {
			if streamErr != nil {
				return newBootstrapError(ErrCodeModelPullFailed, fmt.Errorf("failed to pull model %s: stream err %v; cli: %w (%s)", model, streamErr, err2, strings.TrimSpace(string(output))))
			}
			return newBootstrapError(ErrCodeModelPullFailed, fmt.Errorf("failed to pull model %s: %w (%s)", model, err2, strings.TrimSpace(string(output))))
		}
	}
	return nil
}

func (b *DefaultOllamaBootstrapper) pullModelStream(ctx context.Context, model string, onLine func(done, total int64, status string)) error {
	payload := map[string]any{"name": model, "stream": true}
	body, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	u := strings.TrimSuffix(b.baseURL(), "/") + "/api/pull"
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, u, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	pullClient := &http.Client{Timeout: 2 * time.Hour}
	res, err := pullClient.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode < 200 || res.StatusCode > 299 {
		bb, _ := io.ReadAll(io.LimitReader(res.Body, 2048))
		return fmt.Errorf("pull API status %d: %s", res.StatusCode, strings.TrimSpace(string(bb)))
	}
	scanner := bufio.NewScanner(res.Body)
	maxLine := 8 * 1024 * 1024
	buf := make([]byte, 0, 64*1024)
	scanner.Buffer(buf, maxLine)
	lastEmit := time.Time{}
	for scanner.Scan() {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}
		line := scanner.Bytes()
		if len(line) == 0 {
			continue
		}
		var ev struct {
			Status    string `json:"status"`
			Completed int64  `json:"completed"`
			Total     int64  `json:"total"`
		}
		if err := json.Unmarshal(line, &ev); err != nil {
			continue
		}
		if onLine != nil {
			should := time.Since(lastEmit) > 180*time.Millisecond
			if ev.Total > 0 && ev.Completed >= ev.Total {
				should = true
			}
			if should || ev.Status == "success" {
				lastEmit = time.Now()
				onLine(ev.Completed, ev.Total, ev.Status)
			}
		}
	}
	if err := scanner.Err(); err != nil {
		return err
	}
	return nil
}

func (b *DefaultOllamaBootstrapper) TestModel(ctx context.Context, modelName string) error {
	var lastErr error
	for attempt := 1; attempt <= testRetryAttempts; attempt++ {
		if attempt > 1 {
			select {
			case <-ctx.Done():
				return newBootstrapError(ErrCodeTimeout, ctx.Err())
			case <-time.After(testRetryDelay):
			}
		}
		err := b.testModelOnce(ctx, modelName)
		if err == nil {
			return nil
		}
		lastErr = err
		if !isRetryableTestError(err) {
			return err
		}
	}
	if lastErr != nil {
		return newBootstrapError(ErrCodeTestRetriesExhausted, fmt.Errorf("model test failed after retries: %w", lastErr))
	}
	return newBootstrapError(ErrCodeUnknown, errors.New("model test failed"))
}

func (b *DefaultOllamaBootstrapper) testModelOnce(ctx context.Context, modelName string) error {
	_, err := b.testModelPreview(ctx, modelName)
	return err
}

func (b *DefaultOllamaBootstrapper) testModelPreview(ctx context.Context, modelName string) (string, error) {
	payload := map[string]any{
		"model":  resolveModel(modelName),
		"stream": false,
		"prompt": testPrompt,
	}
	body, _ := json.Marshal(payload)
	u := strings.TrimSuffix(b.baseURL(), "/") + "/api/generate"
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, u, bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	res, err := b.httpClient.Do(req)
	if err != nil {
		return "", classifyHTTPErr(err)
	}
	defer res.Body.Close()
	if res.StatusCode < 200 || res.StatusCode > 299 {
		responseBody, _ := io.ReadAll(io.LimitReader(res.Body, 2048))
		bodyText := strings.TrimSpace(string(responseBody))
		if strings.Contains(strings.ToLower(bodyText), "model") && strings.Contains(strings.ToLower(bodyText), "not found") {
			return "", newBootstrapError(ErrCodeModelNotFound, fmt.Errorf("test generation failed with status %d: %s", res.StatusCode, bodyText))
		}
		if res.StatusCode == http.StatusServiceUnavailable || res.StatusCode == http.StatusBadGateway || res.StatusCode == http.StatusGatewayTimeout {
			return "", newBootstrapError(ErrCodeTimeout, fmt.Errorf("test generation failed with status %d: %s", res.StatusCode, bodyText))
		}
		return "", newBootstrapError(ErrCodeTestFailed, fmt.Errorf("test generation failed with status %d: %s", res.StatusCode, bodyText))
	}
	var parsed struct {
		Response string `json:"response"`
	}
	if err := json.NewDecoder(res.Body).Decode(&parsed); err != nil {
		return "", newBootstrapError(ErrCodeTestFailed, fmt.Errorf("invalid generation response: %w", err))
	}
	response := strings.TrimSpace(parsed.Response)
	if response == "" {
		// Empty body still means the model responded; UI treats this as a "weak" success.
		return "", nil
	}
	return response, nil
}

func (b *DefaultOllamaBootstrapper) isModelAvailable(ctx context.Context, modelName string) bool {
	tags := b.fetchAPITags(ctx, b.baseURL())
	if !tags.OK {
		return false
	}
	return modelInstalledInList(modelName, tags.Models)
}

func (b *DefaultOllamaBootstrapper) installOllama(ctx context.Context, onFoundOffPATH func(msg string)) error {
	if runtime.GOOS != "darwin" {
		return newBootstrapError(ErrCodeInstallUnsupported, errors.New("automatic installation is currently available on macOS only"))
	}
	pathSeen := os.Getenv("PATH")
	log.Printf("katha bootstrap: local AI setup PATH seen by app: %q", pathSeen)

	res := ResolveHomebrew()
	log.Printf("katha bootstrap: brew resolution found=%v path=%q detectionReason=%s", res.Found, res.Path, res.DetectionReason)

	if !res.Found {
		log.Printf("katha bootstrap: brew not found after PATH and default install location checks")
		return newBootstrapError(ErrCodeHomebrewMissing, errors.New("homebrew not found after resolver checks"))
	}

	if res.DetectionReason != HomebrewReasonPATH && onFoundOffPATH != nil {
		onFoundOffPATH("Homebrew is installed, but Katha could not access it through the app environment. I found it at " + res.Path + " and will use that directly.")
	}

	cmd := newBrewInstallOllamaCommand(ctx, res.Path)
	output, runErr := cmd.CombinedOutput()
	exitCode := -1
	var exitErr *exec.ExitError
	if errors.As(runErr, &exitErr) {
		exitCode = exitErr.ExitCode()
	}
	if runErr != nil {
		log.Printf("katha bootstrap: brew install failed brewPath=%q exitCode=%d err=%v stdout_stderr=%q", res.Path, exitCode, runErr, strings.TrimSpace(string(output)))
		return newBootstrapError(ErrCodeInstallFailed, fmt.Errorf("homebrew install failed (exit %d): %w (%s)", exitCode, runErr, strings.TrimSpace(string(output))))
	}
	log.Printf("katha bootstrap: brew install succeeded brewPath=%q exitCode=0 stdout_stderr=%q", res.Path, strings.TrimSpace(string(output)))
	return nil
}

func resolveModel(modelName string) string {
	if strings.TrimSpace(modelName) == "" {
		return DefaultModel
	}
	return modelName
}

func waitForRunning(ctx context.Context, b *DefaultOllamaBootstrapper, timeout time.Duration) error {
	pollCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	ticker := time.NewTicker(defaultPollingTicker)
	defer ticker.Stop()

	for {
		if b.IsRunning(pollCtx) {
			return nil
		}
		select {
		case <-pollCtx.Done():
			return pollCtx.Err()
		case <-ticker.C:
		}
	}
}

type BootstrapErrorCode string

const (
	ErrCodeTimeout              BootstrapErrorCode = "timeout"
	ErrCodeConnectionRefused    BootstrapErrorCode = "connection_refused"
	ErrCodeNotReachable         BootstrapErrorCode = "not_reachable"
	ErrCodeNotRunning           BootstrapErrorCode = "not_running"
	ErrCodeStartFailed          BootstrapErrorCode = "start_failed"
	ErrCodeModelNotFound        BootstrapErrorCode = "model_not_found"
	ErrCodeModelPullFailed      BootstrapErrorCode = "model_pull_failed"
	ErrCodeTestFailed           BootstrapErrorCode = "test_failed"
	ErrCodeTestRetriesExhausted BootstrapErrorCode = "test_retries_exhausted"
	ErrCodeHomebrewMissing      BootstrapErrorCode = "homebrew_missing"
	ErrCodeInstallUnsupported   BootstrapErrorCode = "install_unsupported"
	ErrCodeInstallFailed        BootstrapErrorCode = "install_failed"
	ErrCodeUnknown              BootstrapErrorCode = "unknown"
)

type BootstrapError struct {
	Code BootstrapErrorCode
	Err  error
}

func (e *BootstrapError) Error() string {
	return e.Err.Error()
}

func (e *BootstrapError) Unwrap() error {
	return e.Err
}

func newBootstrapError(code BootstrapErrorCode, err error) error {
	return &BootstrapError{Code: code, Err: err}
}

func friendlyError(err error) (string, string, BootstrapErrorCode, []string) {
	code := classifyErrorCode(err)
	switch code {
	case ErrCodeHomebrewMissing:
		return "I couldn't find Homebrew.", "Install Ollama manually, or install Homebrew and retry setup.", code, []string{
			"Install Ollama from " + manualInstallURLMac + ".",
			"Or install Homebrew, then retry local AI setup.",
		}
	case ErrCodeTimeout:
		return "I couldn't reach your local AI yet. It may still be starting.", "Please wait a moment and click Retry.", code, []string{
			"Click Retry to run setup again.",
			"Open Ollama manually if it is not already open.",
			"Restart the app if needed.",
		}
	case ErrCodeConnectionRefused, ErrCodeNotRunning, ErrCodeNotReachable, ErrCodeStartFailed:
		return "I couldn't start your local writer yet.", "Ollama isn't running yet. Let's try starting it again.", code, []string{
			"Try opening Ollama manually.",
			"Click Retry after it starts.",
			"Restart the app if needed.",
		}
	case ErrCodeModelNotFound:
		return "The storytelling model isn't ready yet.", "I'll download it now when you retry setup.", code, []string{
			"Click Retry to download the model.",
			"Keep your internet connection active during download.",
		}
	case ErrCodeModelPullFailed:
		return "The model download did not finish.", fmt.Sprintf("Katha could not download %s. Check your connection or try running `ollama pull %s`.", DefaultModel, DefaultModel), code, []string{
			"Retry the setup.",
			"Verify your network connection.",
		}
	default:
		return "I couldn't finish local AI setup yet.", "Please retry setup. If this keeps happening, open details and share the error.", code, []string{
			"Click Retry to re-run all setup checks.",
			"Open details if you need technical diagnostics.",
		}
	}
}

func withError(status SetupStatus, err error) SetupStatus {
	friendly, actionable, code, suggestions := friendlyError(err)
	status.ErrorMessage = friendly
	status.ActionableMessage = actionable
	status.Details = err.Error()
	status.ErrorCode = string(code)
	status.SuggestedActions = suggestions
	return status
}

func isNetErr(err error) bool {
	var netErr net.Error
	return errors.As(err, &netErr)
}

func classifyErrorCode(err error) BootstrapErrorCode {
	var bootstrapErr *BootstrapError
	if errors.As(err, &bootstrapErr) {
		return bootstrapErr.Code
	}
	msg := strings.ToLower(err.Error())
	switch {
	case strings.Contains(msg, "context deadline exceeded"), strings.Contains(msg, "timeout"):
		return ErrCodeTimeout
	case strings.Contains(msg, "connection refused"):
		return ErrCodeConnectionRefused
	case strings.Contains(msg, "model") && strings.Contains(msg, "not found"):
		return ErrCodeModelNotFound
	default:
		return ErrCodeUnknown
	}
}

func classifyHTTPErr(err error) error {
	if errors.Is(err, context.DeadlineExceeded) || strings.Contains(strings.ToLower(err.Error()), "client.timeout exceeded") {
		return newBootstrapError(ErrCodeTimeout, err)
	}
	msg := strings.ToLower(err.Error())
	if strings.Contains(msg, "connection refused") {
		return newBootstrapError(ErrCodeConnectionRefused, err)
	}
	if isNetErr(err) {
		return newBootstrapError(ErrCodeNotReachable, err)
	}
	return newBootstrapError(ErrCodeUnknown, err)
}

func isRetryableTestError(err error) bool {
	code := classifyErrorCode(err)
	return code == ErrCodeTimeout || code == ErrCodeConnectionRefused || code == ErrCodeNotReachable || code == ErrCodeNotRunning
}
