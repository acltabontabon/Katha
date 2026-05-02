package app

import (
	"context"

	"github.com/acltabontabon/katha/internal/credentials"
	"github.com/acltabontabon/katha/internal/domain"
	intgithub "github.com/acltabontabon/katha/internal/integration/github"
	"github.com/acltabontabon/katha/internal/ollama"
	srcgithub "github.com/acltabontabon/katha/internal/source/github"
	srcgitlab "github.com/acltabontabon/katha/internal/source/gitlab"
	"github.com/acltabontabon/katha/internal/store"

	wailsruntime "github.com/wailsapp/wails/v2/pkg/runtime"
)

const (
	defaultWindowWidth  = 1280
	defaultWindowHeight = 920
	minWindowWidth      = 1100
	minWindowHeight     = 800
)

// wailsGitLabLogger forwards GitLab provider diagnostics to Wails (messages must stay token-free).
type wailsGitLabLogger struct{ ctx context.Context }

func (w wailsGitLabLogger) Debugf(format string, args ...any) {
	wailsruntime.LogInfof(w.ctx, format, args...)
}

type App struct {
	ctx            context.Context
	provider       domain.ActivityProvider
	mockProvider   domain.ActivityProvider
	githubProvider domain.ActivityProvider
	normalizer     domain.ActivityNormalizer
	aggregator     domain.ActivityAggregator
	generator      domain.JournalGenerator
	// Single chapter store: NewApp uses an in-memory placeholder until startup replaces it
	// with SQLite (or a fresh in-memory repo on DB failure). Nothing is merged across both.
	chapterRepo      domain.ChapterRepository
	bootstrapper     ollama.OllamaBootstrapper
	settingsStore    store.SettingsStore
	credentialStore  credentials.Store
	githubClient     intgithub.Client
	sourceGitHub     *srcgithub.Provider
	sourceGitLab     *srcgitlab.Provider
	settings         store.AppSettings
	setupCompleted   bool
	defaultModelName string
	appVersion       string
}

type TimeRangeDTO struct {
	Preset string `json:"preset"`
	From   string `json:"from"`
	To     string `json:"to"`
}

type GenerationDTO struct {
	Provider    string                   `json:"provider"`
	ModelName   string                   `json:"modelName"`
	Tone        string                   `json:"tone,omitempty"`
	Diagnostics GenerationDiagnosticsDTO `json:"diagnostics"`
}

type GenerationDiagnosticsDTO struct {
	Provider                      string                          `json:"provider"`
	ModelName                     string                          `json:"modelName"`
	Endpoint                      string                          `json:"endpoint"`
	StartedAt                     string                          `json:"startedAt"`
	DurationMs                    int64                           `json:"durationMs"`
	ActivityCount                 int                             `json:"activityCount"`
	RepoCount                     int                             `json:"repoCount"`
	SelectedCommits               int                             `json:"selectedCommits"`
	PromptChars                   int                             `json:"promptChars"`
	ResponseStatus                int                             `json:"responseStatus"`
	ErrorType                     string                          `json:"errorType"`
	RawError                      string                          `json:"rawError"`
	ParseError                    string                          `json:"parseError"`
	Retried                       bool                            `json:"retried"`
	RetryCount                    int                             `json:"retryCount"`
	FinalResult                   string                          `json:"finalResult"`
	FailedStage                   string                          `json:"failedStage"`
	Stages                        []GenerationStageDiagnosticsDTO `json:"stages"`
	ValidationResult              string                          `json:"validationResult"`
	ValidationReasons             []string                        `json:"validationReasons,omitempty"`
	UnloadAttempted               bool                            `json:"unloadAttempted"`
	UnloadResult                  string                          `json:"unloadResult"`
	UnloadError                   string                          `json:"unloadError,omitempty"`
	PhraseHopsUsed                int                             `json:"phraseHopsUsed,omitempty"`
	FieldRepairsApplied           int                             `json:"fieldRepairsApplied,omitempty"`
	CompressedThemeCount          int                             `json:"compressedThemeCount,omitempty"`
	FinalPromptMaterialCount      int                             `json:"finalPromptMaterialCount,omitempty"`
	RepairAttempted               bool                            `json:"repairAttempted,omitempty"`
	RepairSucceeded               bool                            `json:"repairSucceeded,omitempty"`
	ContentRepairAttempted        bool                            `json:"contentRepairAttempted,omitempty"`
	ContentRepairFields           []string                        `json:"contentRepairFields,omitempty"`
	ValidationReasonsBeforeRepair []string                        `json:"validationReasonsBeforeRepair,omitempty"`
	ValidationReasonsAfterRepair  []string                        `json:"validationReasonsAfterRepair,omitempty"`
	OptionalFieldsDropped         []string                        `json:"optionalFieldsDropped,omitempty"`
	DeterministicFieldsAdjusted   []string                        `json:"deterministicFieldsAdjusted,omitempty"`
	ValidationWarnings            []string                        `json:"validationWarnings,omitempty"`
	ContentRepairSucceeded        string                          `json:"contentRepairSucceeded,omitempty"`
	SimilarityIgnoredDueToOverlap bool                            `json:"similarityIgnoredDueToOverlap,omitempty"`
	RangeOverlapMax               float64                         `json:"rangeOverlapMax,omitempty"`
	MaterialOverlapMax            float64                         `json:"materialOverlapMax,omitempty"`
	SimilarityWarnings            []string                        `json:"similarityWarnings,omitempty"`
	Stage1                        *GenerationStageDiagnosticsDTO `json:"stage1,omitempty"`
	JSONRepair                    *GenerationStageDiagnosticsDTO `json:"jsonRepair,omitempty"`
}

type GenerationStageDiagnosticsDTO struct {
	Stage                 string `json:"stage"`
	StartedAt             string `json:"startedAt"`
	DurationMs            int64  `json:"durationMs"`
	PromptChars           int    `json:"promptChars"`
	ResponseStatus        int    `json:"responseStatus"`
	ErrorType             string `json:"errorType"`
	RawError              string `json:"rawError"`
	ParseError            string `json:"parseError"`
	Retried               bool   `json:"retried"`
	RetryCount            int    `json:"retryCount"`
	FinalResult           string `json:"finalResult"`
	TimeoutMs             int64  `json:"timeoutMs,omitempty"`
	RepoCount             int    `json:"repoCount,omitempty"`
	RawModelOutputPreview string `json:"rawModelOutputPreview,omitempty"`
	ExtractedJSONPreview  string `json:"extractedJsonPreview,omitempty"`
	DetectedThinkingBlock string `json:"detectedThinkingBlock,omitempty"`
	DetectedMarkdownFence string `json:"detectedMarkdownFence,omitempty"`
	DetectedJSONCandidate string `json:"detectedJsonCandidate,omitempty"`
}

// ChapterRangePayloadDTO matches the public chapter JSON range block.
type ChapterRangePayloadDTO struct {
	Start  string `json:"start"`
	End    string `json:"end"`
	Label  string `json:"label"`
	Preset string `json:"preset,omitempty"`
}

// ChapterSourceDTO mirrors domain.ChapterSourceTouched for Wails JSON.
type ChapterSourceDTO struct {
	Provider       string `json:"provider"`
	MainSources    int    `json:"mainSources"`
	SmallerTouches int    `json:"smallerTouches"`
	ScannedSources int    `json:"scannedSources"`
}

// ChapterEvidenceGroupDTO mirrors legacy domain.ChapterEvidenceGroup.
type ChapterEvidenceGroupDTO struct {
	Label string   `json:"label"`
	Items []string `json:"items"`
}

// ChapterCarryForwardDTO mirrors domain.ChapterCarryForward (v2 work memory or legacy v1).
type ChapterCarryForwardDTO struct {
	Version int `json:"version,omitempty"`

	Summary       string                    `json:"summary,omitempty"`
	TalkingPoints []string                  `json:"talkingPoints,omitempty"`
	Evidence      []ChapterEvidenceGroupDTO `json:"evidence,omitempty"`
	Takeaway      string                    `json:"takeaway,omitempty"`
	NextThread    string                    `json:"nextThread,omitempty"`

	KeepGoingWith []string `json:"keepGoingWith,omitempty"`

	WhatMovedForward string `json:"whatMovedForward,omitempty"`
	WhyItMattered    string `json:"whyItMattered,omitempty"`
	WhatToContinue   string `json:"whatToContinue,omitempty"`

	OneSentence           string   `json:"oneSentence,omitempty"`
	WhatMovedForwardLines []string `json:"whatMovedForwardLines,omitempty"`
	WhatThisSays          string   `json:"whatThisSays,omitempty"`
}

// ChapterNarrativeDTO mirrors domain.ChapterNarrative.
type ChapterNarrativeDTO struct {
	Number       int                     `json:"number"`
	Title        string                  `json:"title"`
	OpeningLine  string                  `json:"openingLine"`
	Body         []string                `json:"body"`
	ClosingLine  *string                 `json:"closingLine"`
	Tags         []string                `json:"tags"`
	CarryForward *ChapterCarryForwardDTO `json:"carryForward,omitempty"`
}

// MaterialFragmentDTO mirrors domain.MaterialFragment.
type MaterialFragmentDTO struct {
	Source  string   `json:"source"`
	Label   string   `json:"label"`
	Details []string `json:"details"`
}

// MaterialThreadDTO mirrors domain.MaterialThread.
type MaterialThreadDTO struct {
	Label   string `json:"label"`
	Summary string `json:"summary"`
}

// ChapterMaterialDTO mirrors domain.ChapterMaterial.
type ChapterMaterialDTO struct {
	Fragments []MaterialFragmentDTO `json:"fragments"`
	Thread    MaterialThreadDTO     `json:"thread"`
}

// KathaDTO is one chapter document for the UI (journal v2 schema).
type KathaDTO struct {
	ID             string                 `json:"id"`
	CreatedAt      string                 `json:"createdAt"`
	Range          ChapterRangePayloadDTO `json:"range"`
	Source         ChapterSourceDTO       `json:"source"`
	Chapter        ChapterNarrativeDTO    `json:"chapter"`
	Material       ChapterMaterialDTO     `json:"material"`
	Generation     GenerationDTO          `json:"generation"`
	SourceMetadata SourceMetadataDTO      `json:"sourceMetadata,omitempty"`
}

// SourceMetadataDTO is persisted chapter provenance (non-secret).
type SourceMetadataDTO struct {
	Provider string `json:"provider"`
	Host     string `json:"host"`
	Scope    string `json:"scope,omitempty"`
}

type ActivitySummaryDTO struct {
	CommitCount        int      `json:"commitCount"`
	PullRequestCount   int      `json:"pullRequestCount"`
	IssueCount         int      `json:"issueCount"`
	RepositoryCount    int      `json:"repositoryCount"`
	SkippedRepoCount   int      `json:"skippedRepoCount"`
	SkippedRepoDetails []string `json:"skippedRepoDetails"`
	HasPartialFailures bool     `json:"hasPartialFailures"`
	UserMessage        string   `json:"userMessage"`
	Details            string   `json:"details"`
}

type SetupStatusDTO struct {
	Installed            bool     `json:"installed"`
	Running              bool     `json:"running"`
	ModelAvailable       bool     `json:"modelAvailable"`
	TestPassed           bool     `json:"testPassed"`
	TestPreview          string   `json:"testPreview"`
	CurrentStep          string   `json:"currentStep"`
	ErrorMessage         string   `json:"errorMessage"`
	ActionableMessage    string   `json:"actionableMessage"`
	Details              string   `json:"details"`
	ErrorCode            string   `json:"errorCode"`
	ProgressMessage      string   `json:"progressMessage"`
	SuggestedActions     []string `json:"suggestedActions"`
	CanOpenOllama        bool     `json:"canOpenOllama"`
	SetupCompleted       bool     `json:"setupCompleted"`
	ModelName            string   `json:"modelName"`
	NeedsOnboarding      bool     `json:"needsOnboarding"`
	IsAutoStart          bool     `json:"isAutoStart"`
	LocalAIReady         bool     `json:"localAIReady"`
	GitHubConnected      bool     `json:"githubConnected"`
	GitLabConnected      bool     `json:"gitlabConnected"`
	SelectedDefaultRange string   `json:"selectedDefaultRange"`
	GitHubUsername       string   `json:"githubUsername"`
	GitHubAvatarURL      string   `json:"githubAvatarUrl"`
	GitLabUsername       string   `json:"gitlabUsername,omitempty"`
	GitLabAvatarURL      string   `json:"gitlabAvatarUrl,omitempty"`
	SampleActivityCount  int      `json:"sampleActivityCount"`
	AccessibleReposCount int      `json:"accessibleReposCount"`
	DownloadCompleted    int64    `json:"downloadCompleted"`
	DownloadTotal        int64    `json:"downloadTotal"`
	DownloadLastStatus   string   `json:"downloadLastStatus"`
}

type GitHubVerificationDTO struct {
	Connected            bool   `json:"connected"`
	Username             string `json:"username"`
	AvatarURL            string `json:"avatarUrl"`
	SampleActivityCount  int    `json:"sampleActivityCount"`
	AccessibleReposCount int    `json:"accessibleReposCount"`
	ErrorMessage         string `json:"errorMessage"`
	Details              string `json:"details"`
}

// GitLabVerificationDTO is returned after verifying a GitLab PAT (setup).
type GitLabVerificationDTO struct {
	Connected               bool   `json:"connected"`
	Host                    string `json:"host"`
	Username                string `json:"username"`
	AvatarURL               string `json:"avatarUrl"`
	SampleActivityCount     int    `json:"sampleActivityCount"`
	AccessibleProjectsCount int    `json:"accessibleProjectsCount"`
	ErrorMessage            string `json:"errorMessage"`
	Details                 string `json:"details"`
}

// SourceProviderStateDTO exposes configured sources and the active provider for the UI.
type SourceProviderStateDTO struct {
	Active                   string   `json:"active"`
	Configured               []string `json:"configured"`
	GitHubConnected          bool     `json:"githubConnected"`
	GitLabConnected          bool     `json:"gitlabConnected"`
	GitLabHost               string   `json:"gitlabHost,omitempty"`
	GitLabScope              string   `json:"gitlabScope,omitempty"`
	GitLabGroupPath          string   `json:"gitlabGroupPath,omitempty"`
	GitLabProjectPaths       []string `json:"gitlabProjectPaths,omitempty"`
	GitLabSkipMRs            bool     `json:"gitlabSkipMergeRequests"`
	GitLabSkipIssues         bool     `json:"gitlabSkipIssues"`
	GitLabIncludeArchived    bool     `json:"gitlabIncludeArchived"`
	GitLabCommitEmailAliases string   `json:"gitlabCommitEmailAliases,omitempty"`
}

type StartupContextDTO struct {
	SetupCompleted        bool   `json:"setupCompleted"`
	GitHubConnected       bool   `json:"githubConnected"`
	GitLabConnected       bool   `json:"gitlabConnected"`
	ActiveSourceProvider  string `json:"activeSourceProvider,omitempty"`
	GitHubUsername        string `json:"githubUsername"`
	GitHubAvatarURL       string `json:"githubAvatarUrl"`
	GitLabUsername        string `json:"gitlabUsername,omitempty"`
	GitLabAvatarURL       string `json:"gitlabAvatarUrl,omitempty"`
	GitLabHost            string `json:"gitlabHost,omitempty"`
	SelectedDefaultRange  string `json:"selectedDefaultRange"`
	ModelName             string `json:"modelName"`
	OllamaEndpoint        string `json:"ollamaEndpoint"`
	OllamaHost            string `json:"ollamaHost,omitempty"`
	LastKnownLocalAIReady bool   `json:"lastKnownLocalAIReady"`
	LastLocalAIReadyAt    string `json:"lastLocalAIReadyAt"`
	HasSavedChapters      bool   `json:"hasSavedChapters"`
}

// LocalAIDiagnosticsDTO mirrors bootstrap.LocalAIDiagnostics for the Wails API.
type LocalAIDiagnosticsDTO struct {
	APIReachable     bool                   `json:"apiReachable"`
	APIServerStatus  string                 `json:"apiServerStatus"`
	APIEndpoint      string                 `json:"apiEndpoint"`
	APIError         string                 `json:"apiError"`
	DesktopAppFound  bool                   `json:"desktopAppFound"`
	DesktopAppPath   string                 `json:"desktopAppPath"`
	CLIFound         bool                   `json:"cliFound"`
	CLIPath          string                 `json:"cliPath"`
	CLIStatus        string                 `json:"cliStatus"`
	RunningProcesses []ollama.OllamaProcess `json:"runningProcesses"`
	ExpectedModel    string                 `json:"expectedModel"`
	InstalledModels  []string               `json:"installedModels"`
	ModelAvailable   bool                   `json:"modelAvailable"`
	ModelStatus      string                 `json:"modelStatus"`
	Readiness        string                 `json:"readiness"`
	CanGenerate      bool                   `json:"canGenerate"`
	CanInstall       bool                   `json:"canInstall"`
	CanStart         bool                   `json:"canStart"`
	CanPullModel     bool                   `json:"canPullModel"`
	LastCheckAt      string                 `json:"lastCheckAt"`
	Platform         string                 `json:"platform"`
	AppDataPath      string                 `json:"appDataPath"`
}

type LocalWriterStatusDTO struct {
	Provider           string                 `json:"provider"`
	Status             string                 `json:"status"`
	Endpoint           string                 `json:"endpoint"`
	APIServerReachable bool                   `json:"apiServerReachable"`
	APIServerStatus    string                 `json:"apiServerStatus"`
	APIServerError     string                 `json:"apiServerError"`
	Installed          bool                   `json:"installed"`
	Running            bool                   `json:"running"`
	CLIFound           bool                   `json:"cliFound"`
	CLIPath            string                 `json:"cliPath"`
	CLIStatus          string                 `json:"cliStatus"`
	DesktopAppFound    bool                   `json:"desktopAppFound"`
	DesktopAppPath     string                 `json:"desktopAppPath"`
	RunningProcesses   []ollama.OllamaProcess `json:"runningProcesses"`
	ModelPresent       bool                   `json:"modelPresent"`
	ModelAvailable     bool                   `json:"modelAvailable"`
	ModelStatus        string                 `json:"modelStatus"`
	ModelName          string                 `json:"modelName"`
	InstalledModels    []string               `json:"installedModels"`
	CanGenerate        bool                   `json:"canGenerate"`
	CanInstall         bool                   `json:"canInstall"`
	CanStart           bool                   `json:"canStart"`
	CanPullModel       bool                   `json:"canPullModel"`
	ErrorMessage       string                 `json:"errorMessage"`
	CheckedAt          string                 `json:"checkedAt"`
	Diagnostics        LocalAIDiagnosticsDTO  `json:"diagnostics"`
}

// ChapterSummaryDTO is a lightweight row for the recent-chapters list.
type ChapterSummaryDTO struct {
	ID         string `json:"id"`
	Title      string `json:"title"`
	RangeType  string `json:"rangeType"`
	RangeStart string `json:"rangeStart"`
	RangeEnd   string `json:"rangeEnd"`
	CreatedAt  string `json:"createdAt"`
}
