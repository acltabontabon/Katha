package main

import (
	"context"
	"encoding/json"

	"Katha/internal/bootstrap"
	"Katha/internal/credentials"
	"Katha/internal/domain"
	intgithub "Katha/internal/integration/github"
	srcgithub "Katha/internal/source/github"
	srcgitlab "Katha/internal/source/gitlab"
	"Katha/internal/store"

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
	bootstrapper     bootstrap.OllamaBootstrapper
	settingsStore    store.SettingsStore
	credentialStore  credentials.Store
	githubClient     intgithub.Client
	sourceGitHub     *srcgithub.Provider
	sourceGitLab     *srcgitlab.Provider
	settings         store.AppSettings
	setupCompleted   bool
	defaultModelName string
}

type TimeRangeDTO struct {
	Preset string `json:"preset"`
	From   string `json:"from"`
	To     string `json:"to"`
}

type TimelineDTO struct {
	Label string `json:"label"`
	At    string `json:"at"`
	Kind  string `json:"kind"`
}

type TopProjectDTO struct {
	Repo            string   `json:"repo"`
	Summary         string   `json:"summary"`
	WhatHappened    string   `json:"whatHappened,omitempty"`
	WhyItMattered   string   `json:"whyItMattered,omitempty"`
	EvidenceCommits []string `json:"evidenceCommits,omitempty"`
	ActivityCount   int      `json:"activityCount"`
	Themes          []string `json:"themes"`
}

// OtherRepositoriesSummaryDTO mirrors domain.OtherRepositoriesSummary for Wails JSON.
type OtherRepositoriesSummaryDTO struct {
	Count        int      `json:"count"`
	Repositories []string `json:"repositories,omitempty"`
	Summary      string   `json:"summary,omitempty"`
}

// Stage3ValidationDebugDTO mirrors domain.Stage3ValidationDebug.
type Stage3ValidationDebugDTO struct {
	AllowedRepositories            []string `json:"allowedRepositories,omitempty"`
	TopProjectsReturned            []string `json:"topProjectsReturned,omitempty"`
	InvalidTopProjects             []string `json:"invalidTopProjects,omitempty"`
	SyntheticRollupsDetected       []string `json:"syntheticRollupsDetected,omitempty"`
	MovedSyntheticRollupsToSummary bool     `json:"movedSyntheticRollupsToSummary,omitempty"`
	TopProjectsCount               int      `json:"topProjectsCount,omitempty"`
	OtherRepositoriesSummaryCount  int      `json:"otherRepositoriesSummaryCount,omitempty"`
	OptionalWarnings               []string `json:"optionalWarnings,omitempty"`
	FatalErrors                    []string `json:"fatalErrors,omitempty"`
}

type EvidenceDTO struct {
	Label string `json:"label"`
	Repo  string `json:"repo"`
	Type  string `json:"type"`
	URL   string `json:"url"`
}

type GenerationDTO struct {
	Provider    string                   `json:"provider"`
	ModelName   string                   `json:"modelName"`
	Tone        string                   `json:"tone,omitempty"`
	Diagnostics GenerationDiagnosticsDTO `json:"diagnostics"`
}

type GenerationDiagnosticsDTO struct {
	Provider                        string                            `json:"provider"`
	ModelName                       string                            `json:"modelName"`
	Endpoint                        string                            `json:"endpoint"`
	StartedAt                       string                            `json:"startedAt"`
	DurationMs                      int64                             `json:"durationMs"`
	ActivityCount                   int                               `json:"activityCount"`
	RepoCount                       int                               `json:"repoCount"`
	SelectedCommits                 int                               `json:"selectedCommits"`
	PromptChars                     int                               `json:"promptChars"`
	ResponseStatus                  int                               `json:"responseStatus"`
	ErrorType                       string                            `json:"errorType"`
	RawError                        string                            `json:"rawError"`
	ParseError                      string                            `json:"parseError"`
	Retried                         bool                              `json:"retried"`
	RetryCount                      int                               `json:"retryCount"`
	FinalResult                     string                            `json:"finalResult"`
	FailedStage                     string                            `json:"failedStage"`
	Stages                          []GenerationStageDiagnosticsDTO   `json:"stages"`
	DebugSummary                    string                            `json:"debugSummary,omitempty"`
	ValidationResult                string                            `json:"validationResult"`
	ValidationReasons               []string                          `json:"validationReasons,omitempty"`
	UnloadAttempted                 bool                              `json:"unloadAttempted"`
	UnloadResult                    string                            `json:"unloadResult"`
	UnloadError                     string                            `json:"unloadError,omitempty"`
	NarrativeTrace                  json.RawMessage                   `json:"narrativeTrace,omitempty"`
	StoryCanonical                  *domain.StoryCanonicalDiagnostics `json:"storyCanonical,omitempty"`
	FatalErrors                     []string                          `json:"fatalErrors,omitempty"`
	RepairableIssues                []string                          `json:"repairableIssues,omitempty"`
	Warnings                        []string                          `json:"warnings,omitempty"`
	OptionalBackfillApplied         bool                              `json:"optionalBackfillApplied,omitempty"`
	HiddenOptionalSections          []string                          `json:"hiddenOptionalSections,omitempty"`
	FinalRenderedSections           []string                          `json:"finalRenderedSections,omitempty"`
	MissingOptionalSections         []string                          `json:"missingOptionalSections,omitempty"`
	CoreStoryValid                  bool                              `json:"coreStoryValid,omitempty"`
	GenerationSucceededWithWarnings bool                              `json:"generationSucceededWithWarnings,omitempty"`
}

type GenerationStageDiagnosticsDTO struct {
	Stage                           string                                   `json:"stage"`
	StartedAt                       string                                   `json:"startedAt"`
	DurationMs                      int64                                    `json:"durationMs"`
	PromptChars                     int                                      `json:"promptChars"`
	ResponseStatus                  int                                      `json:"responseStatus"`
	ErrorType                       string                                   `json:"errorType"`
	RawError                        string                                   `json:"rawError"`
	ParseError                      string                                   `json:"parseError"`
	Retried                         bool                                     `json:"retried"`
	RetryCount                      int                                      `json:"retryCount"`
	FinalResult                     string                                   `json:"finalResult"`
	TimeoutMs                       int64                                    `json:"timeoutMs,omitempty"`
	RepoCount                       int                                      `json:"repoCount,omitempty"`
	EvidenceCount                   int                                      `json:"evidenceCount,omitempty"`
	PromptCharsBeforeCompact        int                                      `json:"promptCharsBeforeCompact,omitempty"`
	PromptCharsAfterCompact         int                                      `json:"promptCharsAfterCompact,omitempty"`
	SchemaRecovery                  string                                   `json:"schemaRecovery,omitempty"`
	RawModelOutputPreview           string                                   `json:"rawModelOutputPreview,omitempty"`
	ExtractedJSONPreview            string                                   `json:"extractedJsonPreview,omitempty"`
	DetectedThinkingBlock           string                                   `json:"detectedThinkingBlock,omitempty"`
	DetectedMarkdownFence           string                                   `json:"detectedMarkdownFence,omitempty"`
	DetectedJSONCandidate           string                                   `json:"detectedJsonCandidate,omitempty"`
	Normalization                   *domain.NormalizationDiagnostics         `json:"normalization,omitempty"`
	Stage2InputChars                int                                      `json:"stage2InputChars,omitempty"`
	Stage2OutputChars               int                                      `json:"stage2OutputChars,omitempty"`
	Stage2TimedOut                  bool                                     `json:"stage2TimedOut,omitempty"`
	Stage2RetryUsed                 bool                                     `json:"stage2RetryUsed,omitempty"`
	Stage2CompactedRetryUsed        bool                                     `json:"stage2CompactedRetryUsed,omitempty"`
	Stage2PlanFallbackUsed          bool                                     `json:"stage2PlanFallbackUsed,omitempty"`
	RawGeneratedTitle               string                                   `json:"rawGeneratedTitle,omitempty"`
	FinalTitle                      string                                   `json:"finalTitle,omitempty"`
	TitleRepairApplied              bool                                     `json:"titleRepairApplied,omitempty"`
	TitleRepairReason               string                                   `json:"titleRepairReason,omitempty"`
	RecentTitlesCompared            int                                      `json:"recentTitlesCompared,omitempty"`
	TitleLength                     int                                      `json:"titleLength,omitempty"`
	TitleWordCount                  int                                      `json:"titleWordCount,omitempty"`
	TitleRejectedPatterns           []string                                 `json:"titleRejectedPatterns,omitempty"`
	StoryIncompleteContract         *domain.Stage3StoryIncompleteDiagnostics `json:"storyIncompleteContract,omitempty"`
	FatalErrors                     []string                                 `json:"fatalErrors,omitempty"`
	RepairableIssues                []string                                 `json:"repairableIssues,omitempty"`
	Warnings                        []string                                 `json:"warnings,omitempty"`
	OptionalBackfillApplied         bool                                     `json:"optionalBackfillApplied,omitempty"`
	HiddenOptionalSections          []string                                 `json:"hiddenOptionalSections,omitempty"`
	FinalRenderedSections           []string                                 `json:"finalRenderedSections,omitempty"`
	MissingOptionalSections         []string                                 `json:"missingOptionalSections,omitempty"`
	CoreStoryValid                  bool                                     `json:"coreStoryValid,omitempty"`
	GenerationSucceededWithWarnings bool                                     `json:"generationSucceededWithWarnings,omitempty"`
	Stage3ValidationDebug           *Stage3ValidationDebugDTO                `json:"stage3ValidationDebug,omitempty"`
}

type KathaDTO struct {
	ID                       string                       `json:"id"`
	CreatedAt                string                       `json:"createdAt"`
	Range                    TimeRangeDTO                 `json:"range"`
	Title                    string                       `json:"title"`
	StoryParagraphs          []string                     `json:"storyParagraphs,omitempty"`
	StoryType                string                       `json:"storyType,omitempty"`
	Summary                  string                       `json:"summary"`
	NarrativeSummary         string                       `json:"narrativeSummary,omitempty"`
	StoryHook                string                       `json:"storyHook,omitempty"`
	StoryExecution           string                       `json:"storyExecution,omitempty"`
	StoryReflection          string                       `json:"storyReflection,omitempty"`
	StoryMeaning             string                       `json:"storyMeaning,omitempty"`
	Opening                  string                       `json:"opening"`
	OpeningEvidence          []string                     `json:"openingEvidence,omitempty"`
	Workstreams              []string                     `json:"workstreams"`
	TopProjects              []TopProjectDTO              `json:"topProjects"`
	OtherRepositoriesSummary *OtherRepositoriesSummaryDTO `json:"otherRepositoriesSummary,omitempty"`
	KeyMoments               []string                     `json:"keyMoments"`
	KeyMomentsEvidence       [][]string                   `json:"keyMomentsEvidence,omitempty"`
	ProblemsSolved           []string                     `json:"problemsSolved"`
	ProblemsSolvedEvidence   [][]string                   `json:"problemsSolvedEvidence,omitempty"`
	FrictionPoints           []string                     `json:"frictionPoints"`
	FrictionEvidence         [][]string                   `json:"frictionEvidence,omitempty"`
	Learnings                []string                     `json:"learnings"`
	LearningsEvidence        [][]string                   `json:"learningsEvidence,omitempty"`
	Evidence                 []EvidenceDTO                `json:"evidence"`
	PerformanceReviewNotes   []string                     `json:"performanceReviewNotes"`
	PerformanceEvidence      [][]string                   `json:"performanceEvidence,omitempty"`
	NextChapter              []string                     `json:"nextChapter"`
	Themes                   []string                     `json:"themes"`
	Narrative                string                       `json:"narrative"`
	Raw                      []string                     `json:"raw"`
	Timeline                 []TimelineDTO                `json:"timeline"`
	Generation               GenerationDTO                `json:"generation"`
	ActivitySummary          ActivitySummaryDTO           `json:"activitySummary"`
	SourceMetadata           SourceMetadataDTO            `json:"sourceMetadata,omitempty"`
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
	APIReachable     bool                      `json:"apiReachable"`
	APIServerStatus  string                    `json:"apiServerStatus"`
	APIEndpoint      string                    `json:"apiEndpoint"`
	APIError         string                    `json:"apiError"`
	DesktopAppFound  bool                      `json:"desktopAppFound"`
	DesktopAppPath   string                    `json:"desktopAppPath"`
	CLIFound         bool                      `json:"cliFound"`
	CLIPath          string                    `json:"cliPath"`
	CLIStatus        string                    `json:"cliStatus"`
	RunningProcesses []bootstrap.OllamaProcess `json:"runningProcesses"`
	ExpectedModel    string                    `json:"expectedModel"`
	InstalledModels  []string                  `json:"installedModels"`
	ModelAvailable   bool                      `json:"modelAvailable"`
	ModelStatus      string                    `json:"modelStatus"`
	Readiness        string                    `json:"readiness"`
	CanGenerate      bool                      `json:"canGenerate"`
	CanInstall       bool                      `json:"canInstall"`
	CanStart         bool                      `json:"canStart"`
	CanPullModel     bool                      `json:"canPullModel"`
	LastCheckAt      string                    `json:"lastCheckAt"`
	Platform         string                    `json:"platform"`
	AppDataPath      string                    `json:"appDataPath"`
}

type LocalWriterStatusDTO struct {
	Provider           string                    `json:"provider"`
	Status             string                    `json:"status"`
	Readiness          string                    `json:"readiness"`
	Endpoint           string                    `json:"endpoint"`
	APIServerReachable bool                      `json:"apiServerReachable"`
	APIServerStatus    string                    `json:"apiServerStatus"`
	APIServerError     string                    `json:"apiServerError"`
	Installed          bool                      `json:"installed"`
	Running            bool                      `json:"running"`
	CLIFound           bool                      `json:"cliFound"`
	CLIPath            string                    `json:"cliPath"`
	CLIStatus          string                    `json:"cliStatus"`
	DesktopAppFound    bool                      `json:"desktopAppFound"`
	DesktopAppPath     string                    `json:"desktopAppPath"`
	RunningProcesses   []bootstrap.OllamaProcess `json:"runningProcesses"`
	ModelPresent       bool                      `json:"modelPresent"`
	ModelAvailable     bool                      `json:"modelAvailable"`
	ModelStatus        string                    `json:"modelStatus"`
	ModelName          string                    `json:"modelName"`
	SelectedModel      string                    `json:"selectedModel"`
	InstalledModels    []string                  `json:"installedModels"`
	CanGenerate        bool                      `json:"canGenerate"`
	CanInstall         bool                      `json:"canInstall"`
	CanStart           bool                      `json:"canStart"`
	CanPullModel       bool                      `json:"canPullModel"`
	ErrorMessage       string                    `json:"errorMessage"`
	CheckedAt          string                    `json:"checkedAt"`
	Diagnostics        LocalAIDiagnosticsDTO     `json:"diagnostics"`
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
