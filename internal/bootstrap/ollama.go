package bootstrap

import (
	"context"
	"net/http"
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
