package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	stdruntime "runtime"
	"strings"
	"time"

	activitygithub "Katha/internal/activity/github"
	"Katha/internal/bootstrap"
	"Katha/internal/credentials"
	"Katha/internal/domain"
	intgithub "Katha/internal/integration/github"
	"Katha/internal/ollama"
	"Katha/internal/pipeline"
	"Katha/internal/source"
	srcgithub "Katha/internal/source/github"
	srcgitlab "Katha/internal/source/gitlab"
	"Katha/internal/storage/appdata"
	storagesqlite "Katha/internal/storage/sqlite"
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

func NewApp() *App {
	settingsPath := defaultSettingsPath()
	configDir, _ := os.UserConfigDir()
	credentialStore := credentials.NewGitHubTokenStore(configDir)
	githubClient := intgithub.NewClient()
	mockProvider := pipeline.MockActivityProvider{}
	githubProvider := activitygithub.NewProvider(githubClient, credentialStore)
	srcGH := srcgithub.NewProvider(githubClient)
	srcGL := srcgitlab.NewProvider(nil)
	return &App{
		provider:         mockProvider,
		mockProvider:     mockProvider,
		githubProvider:   githubProvider,
		sourceGitHub:     srcGH,
		sourceGitLab:     srcGL,
		normalizer:       pipeline.SimpleNormalizer{},
		aggregator:       pipeline.SimpleAggregator{},
		generator:        pipeline.NewOllamaJournalGenerator(),
		chapterRepo:      store.NewMemoryChapterRepository(),
		bootstrapper:     bootstrap.NewOllamaBootstrapper(),
		settingsStore:    store.NewFileSettingsStore(settingsPath),
		credentialStore:  credentialStore,
		githubClient:     githubClient,
		defaultModelName: bootstrap.DefaultModel,
	}
}

func (a *App) initChapterPersistence(ctx context.Context) {
	dbPath, err := appdata.ResolveAppDataPath("katha.db")
	if err != nil {
		wailsruntime.LogWarningf(ctx, "Could not resolve app data path: %v", err)
		a.chapterRepo = store.NewMemoryChapterRepository()
		return
	}
	db, err := storagesqlite.OpenKathaDB(dbPath)
	if err != nil {
		wailsruntime.LogWarningf(ctx, "Could not open SQLite at %s: %v", dbPath, err)
		a.chapterRepo = store.NewMemoryChapterRepository()
		return
	}
	if err := storagesqlite.RunMigrations(ctx, db.Conn()); err != nil {
		_ = db.Close()
		wailsruntime.LogWarningf(ctx, "SQLite migrations failed: %v", err)
		a.chapterRepo = store.NewMemoryChapterRepository()
		return
	}
	a.chapterRepo = storagesqlite.NewRepository(db)
	wailsruntime.LogInfof(ctx, "Local chapter database: %s", dbPath)
}

func sourceCountsForPersist(k domain.Katha, s ActivitySummaryDTO) domain.SourceActivityCounts {
	act := int(k.Generation.Diagnostics.ActivityCount)
	if act == 0 {
		act = s.CommitCount + s.PullRequestCount + s.IssueCount
	}
	return domain.SourceActivityCounts{
		Activity: act,
		Commits:  s.CommitCount,
		PRs:      s.PullRequestCount,
		Issues:   s.IssueCount,
		Repos:    s.RepositoryCount,
	}
}

func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
	a.sourceGitLab.SetLogger(wailsGitLabLogger{ctx: ctx})
	a.initChapterPersistence(ctx)
	ollama.SetAppHostOverride("")
	settings, err := a.settingsStore.Load(ctx)
	if err == nil {
		a.settings = settings
		ollama.SetAppHostOverride(strings.TrimSpace(settings.OllamaHost))
		a.setupCompleted = settings.SetupCompleted || settings.LocalAIReady
		a.defaultModelName = bootstrap.DefaultModel
		needsModelPersist := false
		if settings.ModelName == "" || settings.ModelName == "llama3.2:3b" || settings.ModelName == "qwen2.5:7b" || settings.ModelName != bootstrap.DefaultModel {
			a.settings.ModelName = bootstrap.DefaultModel
			needsModelPersist = true
		}
		if settings.SelectedDefaultRange == "" {
			a.settings.SelectedDefaultRange = string(domain.RangeWeekly)
		}
		activeBefore := strings.TrimSpace(settings.ActiveSourceProvider)
		a.ensureActiveProviderDefaults()
		needsActivePersist := activeBefore == "" && strings.TrimSpace(a.settings.ActiveSourceProvider) != ""
		if a.settings.GitHubConnected {
			a.provider = a.githubProvider
		} else {
			a.provider = a.mockProvider
		}
		if needsModelPersist || needsActivePersist {
			_ = a.settingsStore.Save(ctx, a.settings)
		}
	}
}

func (a *App) ensureActiveProviderDefaults() {
	if strings.TrimSpace(a.settings.ActiveSourceProvider) != "" {
		return
	}
	if a.settings.GitLabConnected {
		a.settings.ActiveSourceProvider = source.IDGitLab
		return
	}
	if a.settings.GitHubConnected {
		a.settings.ActiveSourceProvider = source.IDGitHub
	}
}

func (a *App) domReady(ctx context.Context) {
	width := maxInt(a.settings.Window.Width, defaultWindowWidth)
	height := maxInt(a.settings.Window.Height, defaultWindowHeight)
	width = maxInt(width, minWindowWidth)
	height = maxInt(height, minWindowHeight)

	wailsruntime.WindowSetMinSize(ctx, minWindowWidth, minWindowHeight)
	wailsruntime.WindowSetSize(ctx, width, height)
	wailsruntime.WindowCenter(ctx)
}

func (a *App) shutdown(ctx context.Context) {
	if a.chapterRepo != nil {
		_ = a.chapterRepo.Close()
	}
	width, height := wailsruntime.WindowGetSize(ctx)
	x, y := wailsruntime.WindowGetPosition(ctx)

	a.settings.Window = store.Window{
		Width:  maxInt(width, minWindowWidth),
		Height: maxInt(height, minWindowHeight),
		X:      x,
		Y:      y,
	}
	if err := a.settingsStore.Save(ctx, a.settings); err != nil {
		wailsruntime.LogWarningf(ctx, "Could not persist window settings: %v", err)
	}
}

func (a *App) WriteKatha(preset string, fromISO string, toISO string, mockTheme string) (KathaDTO, error) {
	_ = mockTheme
	tr, err := parseTimeRange(preset, fromISO, toISO)
	if err != nil {
		return KathaDTO{}, err
	}
	if !a.anySourceConnected() {
		if !devMocksEnabled() {
			return KathaDTO{}, errors.New("SOURCE_ONBOARDING_REQUIRED: Connect a source (GitHub or GitLab) to generate your Katha.")
		}
		a.emitGenerationProgress(domain.GenerationProgress{
			Stage:    "fetching_source",
			Label:    generationProgressLabel("fetching_source"),
			Progress: 6,
			Detail:   "Loading mock activity",
		})
		raw, fetchErr := a.mockProvider.Fetch(a.ctx, tr, domain.FetchOptions{})
		if fetchErr != nil {
			a.emitGenerationFailed(6, fetchErr.Error())
			return KathaDTO{}, fetchErr
		}
		a.emitGenerationProgress(domain.GenerationProgress{
			Stage:    "fetching_source",
			Label:    generationProgressLabel("fetching_source"),
			Progress: 15,
			Detail:   fmt.Sprintf("Loaded %d activities (dev mock)", len(raw)),
		})
		return a.generateFromRaw(tr, raw, ActivitySummaryDTO{UserMessage: "Development mode mock activity generated."}, nil, domain.SourceMetadata{})
	}

	providerID := a.resolveActiveSourceProvider()
	if providerID == source.IDGitHub && !a.settings.GitHubConnected {
		return KathaDTO{}, errors.New("SOURCE_ONBOARDING_REQUIRED: Connect a source (GitHub or GitLab) to generate your Katha.")
	}
	if providerID == source.IDGitLab && !a.settings.GitLabConnected {
		return KathaDTO{}, errors.New("SOURCE_ONBOARDING_REQUIRED: Connect a source (GitHub or GitLab) to generate your Katha.")
	}
	if providerID == "" {
		return KathaDTO{}, errors.New("SOURCE_ONBOARDING_REQUIRED: Connect a source (GitHub or GitLab) to generate your Katha.")
	}

	cfg, cfgErr := a.buildSourceConfig(providerID)
	if cfgErr != nil {
		return KathaDTO{}, cfgErr
	}

	srcLabel := "GitHub"
	if providerID == source.IDGitLab {
		srcLabel = "GitLab"
	}
	a.emitGenerationProgress(domain.GenerationProgress{
		Stage:    "fetching_source",
		Label:    generationProgressLabel("fetching_source"),
		Progress: 4,
		Detail:   fmt.Sprintf("Connecting to %s for this date range", srcLabel),
	})

	q := source.ActivityQuery{RangeStart: tr.From, RangeEnd: tr.To}
	var norm *source.NormalizedActivityResult
	var fetchErr error
	switch providerID {
	case source.IDGitHub:
		norm, fetchErr = a.sourceGitHub.FetchActivity(a.ctx, cfg, q)
	case source.IDGitLab:
		norm, fetchErr = a.sourceGitLab.FetchActivity(a.ctx, cfg, q)
	default:
		return KathaDTO{}, fmt.Errorf("unsupported active source provider %q", providerID)
	}
	if fetchErr != nil {
		failDetail := fetchErr.Error()
		if providerID == source.IDGitLab && norm != nil && errors.Is(fetchErr, srcgitlab.ErrNoOwnedGitLabActivity) {
			failDetail = "GitLab had activity in this range, but none matched your identity for journaling."
		}
		a.emitGenerationFailed(8, failDetail)
		if mapped := a.mapFetchActivityError(providerID, fetchErr); mapped != nil {
			return KathaDTO{}, mapped
		}
		return KathaDTO{}, fetchErr
	}

	raw := norm.ToRawActivities()
	summary := activitySummaryFromNormalized(norm)
	hints := hintsFromNormalized(norm)
	meta := a.chapterSourceMetadata(providerID, norm)

	a.emitGenerationProgress(domain.GenerationProgress{
		Stage:    "fetching_source",
		Label:    generationProgressLabel("fetching_source"),
		Progress: 15,
		Detail:   fmt.Sprintf("Loaded %d activities", len(raw)),
	})

	return a.generateFromRaw(tr, raw, summary, hints, meta)
}

func (a *App) generateFromRaw(tr domain.TimeRange, raw []domain.RawActivity, activitySummary ActivitySummaryDTO, repoHints []domain.RepoInventoryHint, sourceMeta domain.SourceMetadata) (KathaDTO, error) {
	// raw is already source-filtered (GitLab ownership is applied in FetchActivity before ToRawActivities).
	modelName := resolveModelName("", a.defaultModelName)

	a.emitGenerationProgress(domain.GenerationProgress{
		Stage:    "curating_evidence",
		Label:    generationProgressLabel("curating_evidence"),
		Progress: 18,
		Detail:   "Organizing commits and changes into a clear timeline",
	})
	normalized, err := a.normalizer.Normalize(a.ctx, raw)
	if err != nil {
		a.emitGenerationFailed(18, err.Error())
		return KathaDTO{}, err
	}
	a.emitGenerationProgress(domain.GenerationProgress{
		Stage:    "curating_evidence",
		Label:    generationProgressLabel("curating_evidence"),
		Progress: 22,
		Detail:   "Building a timeline you can trust",
	})
	rangeActivity, weekly, err := a.aggregator.Aggregate(a.ctx, tr, normalized)
	if err != nil {
		a.emitGenerationFailed(22, err.Error())
		return KathaDTO{}, err
	}
	a.emitGenerationProgress(domain.GenerationProgress{
		Stage:    "curating_evidence",
		Label:    generationProgressLabel("curating_evidence"),
		Progress: 24,
		Detail:   "Ready for the writer",
	})

	recentTitles, _ := a.chapterRepo.RecentChapterTitles(a.ctx, 5)
	req := domain.GenerationRequest{
		PreferOllama:       true,
		ModelName:          modelName,
		Debug:              generationDebugEnabled(),
		RecentTitles:       recentTitles,
		RepoInventoryHints: repoHints,
		OnGenerationProgress: func(p domain.GenerationProgress) {
			a.emitGenerationProgress(p)
		},
	}
	katha, err := a.generator.Generate(a.ctx, rangeActivity, weekly, raw, req)
	if err != nil {
		lastProgress := 75
		detail := err.Error()
		var genErr *pipeline.GenerationError
		if errors.As(err, &genErr) {
			switch genErr.Diagnostics.FailedStage {
			case "stage1":
				lastProgress = 40
			case "stage2":
				lastProgress = 62
			case "stage3":
				lastProgress = 82
			}
			detail = fmt.Sprintf("Failed stage: %s (%s). %s", genErr.Diagnostics.FailedStage, genErr.Code, genErr.FriendlyMessage())
			d := genErr.Diagnostics
			att, res, ues := a.unloadOllamaJournalModel(modelName)
			d.UnloadAttempted = att
			d.UnloadResult = res
			d.UnloadError = ues
			a.emitGenerationFailed(lastProgress, detail)
			srcName := a.generationSourceDisplayName()
			detailsPayload := map[string]any{
				"title":   "Local AI could not finish this Katha.",
				"message": fmt.Sprintf("Katha found your %s activity, but the local model could not produce a valid journal entry.", strings.ToLower(srcName)),
				"reason":  genErr.FriendlyMessage(),
				"code":    genErr.Code,
				"details": toGenerationDiagnosticsDTO(d),
			}
			if sa := ollamaGenerationSuggestedAction(genErr.Code); sa != "" {
				detailsPayload["suggestedAction"] = sa
			}
			payload, marshalErr := json.Marshal(detailsPayload)
			if marshalErr == nil {
				return KathaDTO{}, fmt.Errorf("OLLAMA_GENERATION_FAILED:%s", string(payload))
			}
		} else {
			a.unloadOllamaJournalModel(modelName)
			a.emitGenerationFailed(lastProgress, detail)
		}
		return KathaDTO{}, err
	}
	a.logGeneration(katha, tr, len(raw))

	if strings.TrimSpace(sourceMeta.Provider) != "" || strings.TrimSpace(sourceMeta.Host) != "" {
		katha.SourceMetadata = sourceMeta
	}

	a.emitGenerationProgress(domain.GenerationProgress{
		Stage:    "saving",
		Label:    generationProgressLabel("saving"),
		Progress: 92,
		Detail:   "Saving your chapter",
	})
	counts := sourceCountsForPersist(katha, activitySummary)
	if err := a.chapterRepo.SaveChapter(a.ctx, &katha, counts); err != nil {
		wailsruntime.LogWarningf(a.ctx, "Could not save chapter locally: %v", err)
		a.emitGenerationProgress(domain.GenerationProgress{
			Stage:    "save_failed",
			Label:    generationProgressLabel("save_failed"),
			Progress: 92,
			Detail:   "",
		})
	}

	a.emitGenerationProgress(domain.GenerationProgress{
		Stage:    "unloading",
		Label:    generationProgressLabel("unloading"),
		Progress: 97,
		Detail:   "",
	})
	att, res, ues := a.unloadOllamaJournalModel(modelName)
	katha.Generation.Diagnostics.UnloadAttempted = att
	katha.Generation.Diagnostics.UnloadResult = res
	katha.Generation.Diagnostics.UnloadError = ues

	a.emitGenerationProgress(domain.GenerationProgress{
		Stage:    "complete",
		Label:    generationProgressLabel("complete"),
		Progress: 100,
		Detail:   "",
	})

	result := toDTO(katha)
	result.ActivitySummary = activitySummary
	return result, nil
}

func (a *App) History() ([]KathaDTO, error) {
	summaries, err := a.chapterRepo.ListRecentChapters(a.ctx, 50)
	if err != nil {
		return nil, err
	}
	result := make([]KathaDTO, 0, len(summaries))
	for _, sum := range summaries {
		story, err := a.chapterRepo.GetChapter(a.ctx, sum.ID)
		if err != nil {
			continue
		}
		result = append(result, toDTO(story))
	}
	return result, nil
}

// RecentChapters returns lightweight chapter rows (newest first).
func (a *App) RecentChapters(limit int) ([]ChapterSummaryDTO, error) {
	summaries, err := a.chapterRepo.ListRecentChapters(a.ctx, limit)
	if err != nil {
		return nil, err
	}
	out := make([]ChapterSummaryDTO, 0, len(summaries))
	for _, s := range summaries {
		out = append(out, ChapterSummaryDTO{
			ID:         s.ID,
			Title:      s.Title,
			RangeType:  s.RangeType,
			RangeStart: s.RangeStart,
			RangeEnd:   s.RangeEnd,
			CreatedAt:  s.CreatedAt.UTC().Format(time.RFC3339),
		})
	}
	return out, nil
}

// GetChapter loads a full chapter by id from local storage.
func (a *App) GetChapter(id string) (KathaDTO, error) {
	k, err := a.chapterRepo.GetChapter(a.ctx, id)
	if err != nil {
		return KathaDTO{}, err
	}
	return toDTO(k), nil
}

// GetAppVersion returns the SemVer from the VERSION file at the repository root (build-time embed).
func (a *App) GetAppVersion() string {
	return strings.TrimSpace(string(appVersionEmbedded))
}

// GetLocalDataPath returns the filesystem path of the SQLite chapter database.
func (a *App) GetLocalDataPath() string {
	if a.chapterRepo == nil {
		return ""
	}
	return a.chapterRepo.Path()
}

// trustPersistedLocalAITest returns true when settings record a successful model test for the
// same model we are checking, so GetSetupStatus can avoid re-running /api/generate after source-only updates.
func (a *App) trustPersistedLocalAITest(modelName string) bool {
	if !a.settings.LocalAIReady {
		return false
	}
	if m := strings.TrimSpace(a.settings.LastLocalAIReadyModel); m != "" {
		return strings.EqualFold(m, modelName)
	}
	if m := strings.TrimSpace(a.settings.ModelName); m != "" {
		return strings.EqualFold(m, modelName)
	}
	return true
}

func (a *App) GetSetupStatus() (SetupStatusDTO, error) {
	modelName := a.defaultModelName
	status := a.bootstrapper.CheckStatusSkipGenerate(a.ctx, modelName)
	dto := toSetupDTO(status, modelName, a.setupCompleted, false)
	if dto.Installed && !dto.Running && a.setupCompleted {
		if err := a.bootstrapper.Start(a.ctx); err == nil {
			status = a.bootstrapper.CheckStatusSkipGenerate(a.ctx, modelName)
			dto = toSetupDTO(status, modelName, a.setupCompleted, true)
		}
	}
	if a.trustPersistedLocalAITest(modelName) && dto.Installed && dto.Running && dto.ModelAvailable && !dto.TestPassed {
		dto.TestPassed = true
	}
	dto.LocalAIReady = dto.Installed && dto.Running && dto.ModelAvailable && dto.TestPassed
	dto.GitHubConnected = a.settings.GitHubConnected
	dto.SelectedDefaultRange = a.selectedRange()
	dto.GitHubUsername = a.settings.GitHubUsername
	dto.GitHubAvatarURL = a.settings.GitHubAvatarURL
	dto.GitLabConnected = a.settings.GitLabConnected
	dto.GitLabUsername = a.settings.GitLabUsername
	dto.GitLabAvatarURL = a.settings.GitLabAvatarURL
	dto.NeedsOnboarding = a.computeNeedsOnboarding(dto.LocalAIReady)
	return dto, nil
}

// GetStartupContext returns a fast snapshot used by the frontend on launch.
// It does not run any model test or attempt to start Ollama, so the UI can
// paint immediately while a background readiness probe runs separately.
func (a *App) GetStartupContext() (StartupContextDTO, error) {
	hasChapters := false
	if a.chapterRepo != nil {
		if summaries, err := a.chapterRepo.ListRecentChapters(a.ctx, 1); err == nil && len(summaries) > 0 {
			hasChapters = true
		}
	}
	return StartupContextDTO{
		SetupCompleted:        a.setupCompleted,
		GitHubConnected:       a.settings.GitHubConnected,
		GitLabConnected:       a.settings.GitLabConnected,
		ActiveSourceProvider:  strings.TrimSpace(a.settings.ActiveSourceProvider),
		GitHubUsername:        a.settings.GitHubUsername,
		GitHubAvatarURL:       a.settings.GitHubAvatarURL,
		GitLabUsername:        a.settings.GitLabUsername,
		GitLabAvatarURL:       a.settings.GitLabAvatarURL,
		GitLabHost:            a.settings.GitLabHost,
		SelectedDefaultRange:  a.selectedRange(),
		ModelName:             a.defaultModelName,
		OllamaEndpoint:        ollama.ResolveBaseURL(),
		OllamaHost:            strings.TrimSpace(a.settings.OllamaHost),
		LastKnownLocalAIReady: a.settings.LastLocalAIReadyAt != "" && a.settings.LastLocalAIReadyModel == a.defaultModelName,
		LastLocalAIReadyAt:    a.settings.LastLocalAIReadyAt,
		HasSavedChapters:      hasChapters,
	}, nil
}

// CheckLocalWriter runs the lightweight readiness probe (no generation) and
// updates the persisted "last known ready" timestamp when the writer is ready.
func (a *App) CheckLocalWriter() (LocalWriterStatusDTO, error) {
	modelName := a.defaultModelName
	probe := a.bootstrapper.Probe(a.ctx, modelName)
	if probe.Readiness == bootstrap.ProbeStatusNotRunning && probe.CanStart {
		if err := a.bootstrapper.TryAutoStart(a.ctx); err == nil {
			probe = a.bootstrapper.Probe(a.ctx, modelName)
		}
	}
	now := time.Now().UTC().Format(time.RFC3339)
	appData := ""
	if a.chapterRepo != nil {
		appData = a.chapterRepo.Path()
	}
	details := probe.Details
	details.LastCheckAt = now
	details.AppDataPath = appData
	dto := LocalWriterStatusDTO{
		Provider:           probe.Provider,
		Status:             probe.Readiness,
		Readiness:          probe.Readiness,
		Endpoint:           probe.Endpoint,
		APIServerReachable: probe.APIServerReachable,
		APIServerStatus:    probe.APIServerStatus,
		APIServerError:     probe.APIServerError,
		Installed:          probe.Installed,
		Running:            probe.Running,
		CLIFound:           probe.CLIFound,
		CLIPath:            probe.CLIPath,
		CLIStatus:          probe.CLIStatus,
		DesktopAppFound:    probe.DesktopAppFound,
		DesktopAppPath:     probe.DesktopAppPath,
		RunningProcesses:   append([]bootstrap.OllamaProcess(nil), probe.RunningProcesses...),
		ModelPresent:       probe.ModelPresent,
		ModelAvailable:     probe.ModelAvailable,
		ModelStatus:        probe.ModelStatus,
		ModelName:          probe.SelectedModel,
		SelectedModel:      probe.SelectedModel,
		InstalledModels:    append([]string(nil), probe.InstalledModels...),
		CanGenerate:        probe.CanGenerate,
		CanInstall:         probe.CanInstall,
		CanStart:           probe.CanStart,
		CanPullModel:       probe.CanPullModel,
		ErrorMessage:       probe.ErrorMessage,
		CheckedAt:          now,
		Diagnostics: LocalAIDiagnosticsDTO{
			APIReachable:     details.APIReachable,
			APIServerStatus:  details.APIServerStatus,
			APIEndpoint:      details.APIEndpoint,
			APIError:         details.APIError,
			DesktopAppFound:  details.DesktopAppFound,
			DesktopAppPath:   details.DesktopAppPath,
			CLIFound:         details.CLIFound,
			CLIPath:          details.CLIPath,
			CLIStatus:        details.CLIStatus,
			RunningProcesses: append([]bootstrap.OllamaProcess(nil), details.RunningProcesses...),
			ExpectedModel:    details.ExpectedModel,
			InstalledModels:  append([]string(nil), details.InstalledModels...),
			ModelAvailable:   details.ModelAvailable,
			ModelStatus:      details.ModelStatus,
			Readiness:        details.Readiness,
			CanGenerate:      details.CanGenerate,
			CanInstall:       details.CanInstall,
			CanStart:         details.CanStart,
			CanPullModel:     details.CanPullModel,
			LastCheckAt:      details.LastCheckAt,
			Platform:         details.Platform,
			AppDataPath:      details.AppDataPath,
		},
	}
	if probe.Readiness == bootstrap.ProbeStatusReady || probe.Readiness == bootstrap.ProbeStatusServerRunningCLIMissing {
		a.settings.LastLocalAIReadyAt = now
		a.settings.LastLocalAIReadyModel = probe.SelectedModel
		_ = a.settingsStore.Save(a.ctx, a.settings)
	}
	return dto, nil
}

// SetOllamaHost persists an optional Ollama API base URL (e.g. http://127.0.0.1:11434).
// Pass an empty string to clear the override and use OLLAMA_HOST / the default.
func (a *App) SetOllamaHost(host string) error {
	a.settings.OllamaHost = strings.TrimSpace(host)
	ollama.SetAppHostOverride(a.settings.OllamaHost)
	return a.settingsStore.Save(a.ctx, a.settings)
}

// computeNeedsOnboarding decides whether the legacy SetupStatusDTO should
// flag onboarding. Without GitHub or GitLab, the app should stay in setup.
// After setup is marked complete, only a missing source forces onboarding;
// returning users whose Ollama is off still reach the main UI (local-writer messaging).
func (a *App) computeNeedsOnboarding(localAIReady bool) bool {
	if !a.anySourceConnected() {
		return true
	}
	if a.setupCompleted {
		return false
	}
	return !localAIReady
}

func (a *App) RunSetup(modelName string) (SetupStatusDTO, error) {
	resolvedModel := resolveModelName(modelName, a.defaultModelName)
	status := a.bootstrapper.Bootstrap(a.ctx, resolvedModel, func(s bootstrap.SetupStatus) {
		a.emitSetupProgress(s, resolvedModel)
	})
	dto := toSetupDTO(status, resolvedModel, a.setupCompleted, false)
	dto.LocalAIReady = dto.Installed && dto.Running && dto.ModelAvailable && dto.TestPassed
	dto.GitHubConnected = a.settings.GitHubConnected
	dto.SelectedDefaultRange = a.selectedRange()
	dto.GitHubUsername = a.settings.GitHubUsername
	dto.GitHubAvatarURL = a.settings.GitHubAvatarURL
	dto.GitLabConnected = a.settings.GitLabConnected
	dto.GitLabUsername = a.settings.GitLabUsername
	dto.GitLabAvatarURL = a.settings.GitLabAvatarURL
	dto.NeedsOnboarding = a.computeNeedsOnboarding(dto.LocalAIReady)
	if status.TestPassed {
		a.setupCompleted = true
		a.defaultModelName = resolvedModel
		a.settings.SetupCompleted = true
		a.settings.LocalAIReady = true
		a.settings.ModelName = resolvedModel
		a.settings.LastLocalAIReadyAt = time.Now().UTC().Format(time.RFC3339)
		a.settings.LastLocalAIReadyModel = resolvedModel
		if saveErr := a.settingsStore.Save(a.ctx, a.settings); saveErr != nil {
			dto.ErrorMessage = "Setup finished, but I couldn't save your preferences."
			dto.ActionableMessage = "You can continue, but this app may ask to re-check setup next launch."
			dto.Details = saveErr.Error()
		}
	}
	return dto, nil
}

func (a *App) RunModelTest() (SetupStatusDTO, error) {
	modelName := resolveModelName("", a.defaultModelName)
	status := a.bootstrapper.RunModelTest(a.ctx, modelName)
	dto := toSetupDTO(status, modelName, a.setupCompleted, false)
	dto.LocalAIReady = dto.Installed && dto.Running && dto.ModelAvailable && dto.TestPassed
	dto.GitHubConnected = a.settings.GitHubConnected
	dto.SelectedDefaultRange = a.selectedRange()
	dto.GitHubUsername = a.settings.GitHubUsername
	dto.GitHubAvatarURL = a.settings.GitHubAvatarURL
	dto.GitLabConnected = a.settings.GitLabConnected
	dto.GitLabUsername = a.settings.GitLabUsername
	dto.GitLabAvatarURL = a.settings.GitLabAvatarURL
	dto.NeedsOnboarding = a.computeNeedsOnboarding(dto.LocalAIReady)
	if status.TestPassed {
		a.settings.LastLocalAIReadyAt = time.Now().UTC().Format(time.RFC3339)
		a.settings.LastLocalAIReadyModel = modelName
		_ = a.settingsStore.Save(a.ctx, a.settings)
	}
	return dto, nil
}

func (a *App) VerifyGitHubToken(token string) (GitHubVerificationDTO, error) {
	profile, err := a.githubClient.VerifyToken(a.ctx, token)
	if err != nil {
		return verificationError(err), nil
	}
	now := time.Now()
	tr := domain.TimeRange{Preset: domain.RangeWeekly, From: now.AddDate(0, 0, -7), To: now}
	activityResult, fetchErr := a.githubClient.FetchActivity(a.ctx, token, tr)
	if fetchErr != nil {
		if ghErr, ok := fetchErr.(*intgithub.Error); ok && ghErr.Code == intgithub.ErrNoActivity {
			if saveErr := a.credentialStore.SaveGitHubToken(a.ctx, token); saveErr != nil {
				return GitHubVerificationDTO{}, saveErr
			}
			a.settings.GitHubConnected = true
			a.settings.GitHubUsername = profile.Username
			a.settings.GitHubAvatarURL = profile.AvatarURL
			a.settings.ActiveSourceProvider = source.IDGitHub
			a.provider = a.githubProvider
			_ = a.settingsStore.Save(a.ctx, a.settings)
			return GitHubVerificationDTO{
				Connected:            true,
				Username:             profile.Username,
				AvatarURL:            profile.AvatarURL,
				ErrorMessage:         ghErr.Message,
				SampleActivityCount:  0,
				AccessibleReposCount: activityResult.Summary.RepositoryCount,
			}, nil
		}
		return verificationError(fetchErr), nil
	}
	if err := a.credentialStore.SaveGitHubToken(a.ctx, token); err != nil {
		return GitHubVerificationDTO{}, err
	}
	a.settings.GitHubConnected = true
	a.settings.GitHubUsername = profile.Username
	a.settings.GitHubAvatarURL = profile.AvatarURL
	a.settings.ActiveSourceProvider = source.IDGitHub
	a.provider = a.githubProvider
	if err := a.settingsStore.Save(a.ctx, a.settings); err != nil {
		return GitHubVerificationDTO{}, err
	}
	return GitHubVerificationDTO{
		Connected:            true,
		Username:             profile.Username,
		AvatarURL:            profile.AvatarURL,
		SampleActivityCount:  len(activityResult.Activities),
		AccessibleReposCount: activityResult.Summary.RepositoryCount,
	}, nil
}

func (a *App) SkipSourceForNow() (SetupStatusDTO, error) {
	a.settings.GitHubConnected = false
	a.provider = a.mockProvider
	if a.settings.SelectedDefaultRange == "" {
		a.settings.SelectedDefaultRange = string(domain.RangeWeekly)
	}
	if err := a.settingsStore.Save(a.ctx, a.settings); err != nil {
		return SetupStatusDTO{}, err
	}
	return a.GetSetupStatus()
}

// SkipGitHubForNow is a legacy alias for SkipSourceForNow.
func (a *App) SkipGitHubForNow() (SetupStatusDTO, error) {
	return a.SkipSourceForNow()
}

func (a *App) RemoveGitHubToken() error {
	_ = a.credentialStore.DeleteGitHubToken(a.ctx)
	a.settings.GitHubConnected = false
	a.settings.GitHubUsername = ""
	a.settings.GitHubAvatarURL = ""
	a.provider = a.mockProvider
	a.reconcileActiveProviderAfterDisconnect(source.IDGitHub)
	return a.settingsStore.Save(a.ctx, a.settings)
}

func (a *App) SetSelectedDefaultRange(rangePreset string) error {
	switch domain.RangePreset(rangePreset) {
	case domain.RangeWeekly, domain.RangeMonthly, domain.RangeYTD, domain.RangeCustom:
		a.settings.SelectedDefaultRange = rangePreset
	default:
		a.settings.SelectedDefaultRange = string(domain.RangeWeekly)
	}
	return a.settingsStore.Save(a.ctx, a.settings)
}

func (a *App) OpenGitHubTokenSettings() error {
	cmd := exec.CommandContext(a.ctx, "open", "https://github.com/settings/personal-access-tokens/new")
	return cmd.Run()
}

func (a *App) RerunSetup() (SetupStatusDTO, error) {
	return a.RunSetup(a.defaultModelName)
}

func (a *App) OpenOllama() error {
	if stdruntime.GOOS != "darwin" {
		return nil
	}
	cmd := exec.CommandContext(a.ctx, "open", "-a", "Ollama")
	return cmd.Run()
}

func (a *App) isSavedPositionLikelyVisible(ctx context.Context, width int, height int) bool {
	if a.settings.Window.X == 0 && a.settings.Window.Y == 0 {
		return false
	}
	screens, err := wailsruntime.ScreenGetAll(ctx)
	if err != nil || len(screens) == 0 {
		return true
	}
	current := screens[0]
	for _, screen := range screens {
		if screen.IsCurrent || screen.IsPrimary {
			current = screen
			break
		}
	}
	maxX := current.Size.Width - minInt(width, current.Size.Width)
	maxY := current.Size.Height - minInt(height, current.Size.Height)
	return a.settings.Window.X >= 0 &&
		a.settings.Window.Y >= 0 &&
		a.settings.Window.X <= maxX &&
		a.settings.Window.Y <= maxY
}

func resolveModelName(_ string, _ string) string {
	return bootstrap.DefaultModel
}

func toSetupDTO(status bootstrap.SetupStatus, modelName string, setupCompleted bool, isAutoStart bool) SetupStatusDTO {
	return SetupStatusDTO{
		Installed:          status.Installed,
		Running:            status.Running,
		ModelAvailable:     status.ModelAvailable,
		TestPassed:         status.TestPassed,
		TestPreview:        status.TestPreview,
		CurrentStep:        status.CurrentStep,
		ErrorMessage:       status.ErrorMessage,
		ActionableMessage:  status.ActionableMessage,
		Details:            status.Details,
		ErrorCode:          status.ErrorCode,
		ProgressMessage:    status.ProgressMessage,
		SuggestedActions:   status.SuggestedActions,
		CanOpenOllama:      status.CanOpenOllama,
		SetupCompleted:     setupCompleted,
		ModelName:          modelName,
		IsAutoStart:        isAutoStart,
		DownloadCompleted:  status.DownloadCompleted,
		DownloadTotal:      status.DownloadTotal,
		DownloadLastStatus: status.DownloadLastStatus,
	}
}

const generationProgressEvent = "katha:generation-progress"

func generationProgressLabel(stage string) string {
	switch stage {
	case "fetching_github", "fetching_source":
		return "Gathering your recent work..."
	case "curating_evidence":
		return "Choosing what belongs in the story..."
	case "repo_summary":
		return "Seeing how each thread connects..."
	case "synthesis":
		return "Finding the story in your recent work..."
	case "final_story":
		return "Letting the chapter find its shape..."
	case "saving":
		return "Placing this chapter in your journal..."
	case "unloading":
		return "Almost there…"
	case "complete":
		return "Your chapter is ready."
	case "save_failed":
		return "Saved in memory only"
	case "failed":
		return "Something paused the writing"
	default:
		return "Still writing…"
	}
}

func (a *App) emitGenerationProgress(p domain.GenerationProgress) {
	if strings.TrimSpace(p.Label) == "" {
		p.Label = generationProgressLabel(p.Stage)
	}
	wailsruntime.EventsEmit(a.ctx, generationProgressEvent, p)
}

func (a *App) emitGenerationFailed(lastProgress int, detail string) {
	wailsruntime.EventsEmit(a.ctx, generationProgressEvent, domain.GenerationProgress{
		Stage:    "failed",
		Label:    generationProgressLabel("failed"),
		Progress: lastProgress,
		Detail:   detail,
	})
}

func (a *App) unloadOllamaJournalModel(modelName string) (attempted bool, result string, unloadErr string) {
	og, ok := a.generator.(pipeline.OllamaJournalGenerator)
	if !ok {
		return false, "skipped", ""
	}
	att, res, err := og.UnloadJournalModel(a.ctx, modelName)
	if err != nil {
		return att, res, err.Error()
	}
	return att, res, ""
}

func (a *App) emitSetupProgress(status bootstrap.SetupStatus, modelName string) {
	dto := toSetupDTO(status, modelName, a.setupCompleted, false)
	dto.LocalAIReady = dto.Installed && dto.Running && dto.ModelAvailable && dto.TestPassed
	dto.GitHubConnected = a.settings.GitHubConnected
	dto.GitLabConnected = a.settings.GitLabConnected
	dto.GitLabUsername = a.settings.GitLabUsername
	dto.GitLabAvatarURL = a.settings.GitLabAvatarURL
	dto.SelectedDefaultRange = a.selectedRange()
	dto.GitHubUsername = a.settings.GitHubUsername
	dto.GitHubAvatarURL = a.settings.GitHubAvatarURL
	dto.NeedsOnboarding = a.computeNeedsOnboarding(dto.LocalAIReady)
	wailsruntime.EventsEmit(a.ctx, "katha:setup-progress", dto)
}

func (a *App) selectedRange() string {
	if a.settings.SelectedDefaultRange == "" {
		return string(domain.RangeWeekly)
	}
	return a.settings.SelectedDefaultRange
}

func verificationError(err error) GitHubVerificationDTO {
	dto := GitHubVerificationDTO{Connected: false}
	var ghErr *intgithub.Error
	if errors.As(err, &ghErr) {
		dto.ErrorMessage = ghErr.Message
		dto.Details = ghErr.Details
		return dto
	}
	dto.ErrorMessage = "I couldn't reach GitHub. Check your internet connection."
	dto.Details = err.Error()
	return dto
}

func mapActivitySummary(summary intgithub.ActivitySummary) ActivitySummaryDTO {
	return ActivitySummaryDTO{
		CommitCount:        summary.CommitCount,
		PullRequestCount:   summary.PullRequestCount,
		IssueCount:         summary.IssueCount,
		RepositoryCount:    summary.RepositoryCount,
		SkippedRepoCount:   summary.SkippedRepoCount,
		SkippedRepoDetails: summary.SkippedRepoDetails,
		HasPartialFailures: summary.PartialFailureCount > 0,
	}
}

func devMocksEnabled() bool {
	value := strings.TrimSpace(strings.ToLower(os.Getenv("KATHA_DEV_MOCKS")))
	return value == "1" || value == "true" || value == "yes"
}

func maxInt(a int, b int) int {
	if a > b {
		return a
	}
	return b
}

func minInt(a int, b int) int {
	if a < b {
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

func parseTimeRange(preset string, fromISO string, toISO string) (domain.TimeRange, error) {
	now := time.Now()
	to := now
	from := now.AddDate(0, 0, -7)
	rangePreset := domain.RangePreset(preset)

	switch rangePreset {
	case domain.RangeMonthly:
		from = now.AddDate(0, -1, 0)
	case domain.RangeYTD:
		from = time.Date(now.Year(), time.January, 1, 0, 0, 0, 0, now.Location())
	case domain.RangeCustom:
		parsedFrom, err := time.Parse(time.RFC3339, fromISO)
		if err != nil {
			return domain.TimeRange{}, err
		}
		parsedTo, err := time.Parse(time.RFC3339, toISO)
		if err != nil {
			return domain.TimeRange{}, err
		}
		from = parsedFrom
		to = parsedTo
	default:
		rangePreset = domain.RangeWeekly
	}

	return domain.TimeRange{
		Preset: rangePreset,
		From:   from,
		To:     to,
	}, nil
}

func otherRepositoriesSummaryDTO(s *domain.OtherRepositoriesSummary) *OtherRepositoriesSummaryDTO {
	if s == nil {
		return nil
	}
	return &OtherRepositoriesSummaryDTO{
		Count:        s.Count,
		Repositories: append([]string(nil), s.Repositories...),
		Summary:      s.Summary,
	}
}

func stage3ValidationDebugDTO(d *domain.Stage3ValidationDebug) *Stage3ValidationDebugDTO {
	if d == nil {
		return nil
	}
	return &Stage3ValidationDebugDTO{
		AllowedRepositories:            append([]string(nil), d.AllowedRepositories...),
		TopProjectsReturned:            append([]string(nil), d.TopProjectsReturned...),
		InvalidTopProjects:             append([]string(nil), d.InvalidTopProjects...),
		SyntheticRollupsDetected:       append([]string(nil), d.SyntheticRollupsDetected...),
		MovedSyntheticRollupsToSummary: d.MovedSyntheticRollupsToSummary,
		TopProjectsCount:               d.TopProjectsCount,
		OtherRepositoriesSummaryCount:  d.OtherRepositoriesSummaryCount,
		OptionalWarnings:               append([]string(nil), d.OptionalWarnings...),
		FatalErrors:                    append([]string(nil), d.FatalErrors...),
	}
}

func toDTO(story domain.Katha) KathaDTO {
	timeline := make([]TimelineDTO, 0, len(story.Timeline))
	for _, item := range story.Timeline {
		timeline = append(timeline, TimelineDTO{
			Label: item.Label,
			At:    item.At.Format(time.RFC3339),
			Kind:  item.Kind,
		})
	}

	evidence := make([]EvidenceDTO, 0, len(story.Evidence))
	for _, item := range story.Evidence {
		evidence = append(evidence, EvidenceDTO{
			Label: item.Label,
			Repo:  item.Repo,
			Type:  item.Type,
			URL:   item.URL,
		})
	}
	topProjects := make([]TopProjectDTO, 0, len(story.TopProjects))
	for _, item := range story.TopProjects {
		topProjects = append(topProjects, TopProjectDTO{
			Repo:            item.Repo,
			Summary:         item.Summary,
			WhatHappened:    item.WhatHappened,
			WhyItMattered:   item.WhyItMattered,
			EvidenceCommits: item.EvidenceCommits,
			ActivityCount:   item.ActivityCount,
			Themes:          item.Themes,
		})
	}

	return KathaDTO{
		ID:        story.ID,
		CreatedAt: story.CreatedAt.Format(time.RFC3339),
		Range: TimeRangeDTO{
			Preset: string(story.Range.Preset),
			From:   story.Range.From.Format(time.RFC3339),
			To:     story.Range.To.Format(time.RFC3339),
		},
		Title:                    story.Title,
		StoryParagraphs:          append([]string(nil), story.StoryParagraphs...),
		StoryType:                story.StoryType,
		Summary:                  story.Summary,
		NarrativeSummary:         story.NarrativeSummary,
		StoryHook:                story.StoryHook,
		StoryExecution:           story.StoryExecution,
		StoryReflection:          story.StoryReflection,
		StoryMeaning:             story.StoryMeaning,
		Opening:                  story.Opening,
		OpeningEvidence:          story.OpeningEvidence,
		Workstreams:              story.Workstreams,
		TopProjects:              topProjects,
		OtherRepositoriesSummary: otherRepositoriesSummaryDTO(story.OtherRepositoriesSummary),
		KeyMoments:               story.KeyMoments,
		KeyMomentsEvidence:       story.KeyMomentsEvidence,
		ProblemsSolved:           story.ProblemsSolved,
		ProblemsSolvedEvidence:   story.ProblemsSolvedEvidence,
		FrictionPoints:           story.FrictionPoints,
		FrictionEvidence:         story.FrictionEvidence,
		Learnings:                story.Learnings,
		LearningsEvidence:        story.LearningsEvidence,
		Evidence:                 evidence,
		PerformanceReviewNotes:   story.PerformanceReviewNotes,
		PerformanceEvidence:      story.PerformanceEvidence,
		NextChapter:              story.NextChapter,
		Themes:                   story.Themes,
		Narrative:                story.Narrative,
		Raw:                      story.Raw,
		Timeline:                 timeline,
		Generation: GenerationDTO{
			Provider:    story.Generation.Provider,
			ModelName:   story.Generation.ModelName,
			Tone:        story.Generation.Tone,
			Diagnostics: toGenerationDiagnosticsDTO(story.Generation.Diagnostics),
		},
		SourceMetadata: SourceMetadataDTO{
			Provider: story.SourceMetadata.Provider,
			Host:     story.SourceMetadata.Host,
			Scope:    story.SourceMetadata.Scope,
		},
	}
}

func toGenerationDiagnosticsDTO(in domain.GenerationDiagnostics) GenerationDiagnosticsDTO {
	stages := make([]GenerationStageDiagnosticsDTO, 0, len(in.Stages))
	for _, stage := range in.Stages {
		stages = append(stages, GenerationStageDiagnosticsDTO{
			Stage:                           stage.Stage,
			StartedAt:                       stage.StartedAt,
			DurationMs:                      stage.DurationMs,
			PromptChars:                     stage.PromptChars,
			ResponseStatus:                  stage.ResponseStatus,
			ErrorType:                       stage.ErrorType,
			RawError:                        stage.RawError,
			ParseError:                      stage.ParseError,
			Retried:                         stage.Retried,
			RetryCount:                      stage.RetryCount,
			FinalResult:                     stage.FinalResult,
			TimeoutMs:                       stage.TimeoutMs,
			RepoCount:                       stage.RepoCount,
			EvidenceCount:                   stage.EvidenceCount,
			PromptCharsBeforeCompact:        stage.PromptCharsBeforeCompact,
			PromptCharsAfterCompact:         stage.PromptCharsAfterCompact,
			SchemaRecovery:                  stage.SchemaRecovery,
			RawModelOutputPreview:           stage.RawModelOutputPreview,
			ExtractedJSONPreview:            stage.ExtractedJSONPreview,
			DetectedThinkingBlock:           stage.DetectedThinkingBlock,
			DetectedMarkdownFence:           stage.DetectedMarkdownFence,
			DetectedJSONCandidate:           stage.DetectedJSONCandidate,
			Normalization:                   stage.Normalization,
			Stage2InputChars:                stage.Stage2InputChars,
			Stage2OutputChars:               stage.Stage2OutputChars,
			Stage2TimedOut:                  stage.Stage2TimedOut,
			Stage2RetryUsed:                 stage.Stage2RetryUsed,
			Stage2CompactedRetryUsed:        stage.Stage2CompactedRetryUsed,
			Stage2PlanFallbackUsed:          stage.Stage2PlanFallbackUsed,
			RawGeneratedTitle:               stage.RawGeneratedTitle,
			FinalTitle:                      stage.FinalTitle,
			TitleRepairApplied:              stage.TitleRepairApplied,
			TitleRepairReason:               stage.TitleRepairReason,
			RecentTitlesCompared:            stage.RecentTitlesCompared,
			TitleLength:                     stage.TitleLength,
			TitleWordCount:                  stage.TitleWordCount,
			TitleRejectedPatterns:           append([]string(nil), stage.TitleRejectedPatterns...),
			StoryIncompleteContract:         cloneStoryIncompleteContract(stage.StoryIncompleteContract),
			FatalErrors:                     append([]string(nil), stage.FatalErrors...),
			RepairableIssues:                append([]string(nil), stage.RepairableIssues...),
			Warnings:                        append([]string(nil), stage.Warnings...),
			OptionalBackfillApplied:         stage.OptionalBackfillApplied,
			HiddenOptionalSections:          append([]string(nil), stage.HiddenOptionalSections...),
			FinalRenderedSections:           append([]string(nil), stage.FinalRenderedSections...),
			MissingOptionalSections:         append([]string(nil), stage.MissingOptionalSections...),
			CoreStoryValid:                  stage.CoreStoryValid,
			GenerationSucceededWithWarnings: stage.GenerationSucceededWithWarnings,
			Stage3ValidationDebug:           stage3ValidationDebugDTO(stage.Stage3ValidationDebug),
		})
	}
	return GenerationDiagnosticsDTO{
		Provider:                        in.Provider,
		ModelName:                       in.ModelName,
		Endpoint:                        in.Endpoint,
		StartedAt:                       in.StartedAt,
		DurationMs:                      in.DurationMs,
		ActivityCount:                   in.ActivityCount,
		RepoCount:                       in.RepoCount,
		SelectedCommits:                 in.SelectedCommits,
		PromptChars:                     in.PromptChars,
		ResponseStatus:                  in.ResponseStatus,
		ErrorType:                       in.ErrorType,
		RawError:                        in.RawError,
		ParseError:                      in.ParseError,
		Retried:                         in.Retried,
		RetryCount:                      in.RetryCount,
		FinalResult:                     in.FinalResult,
		FailedStage:                     in.FailedStage,
		Stages:                          stages,
		DebugSummary:                    in.DebugSummary,
		ValidationResult:                in.ValidationResult,
		ValidationReasons:               append([]string(nil), in.ValidationReasons...),
		UnloadAttempted:                 in.UnloadAttempted,
		UnloadResult:                    in.UnloadResult,
		UnloadError:                     in.UnloadError,
		NarrativeTrace:                  in.NarrativeTrace,
		StoryCanonical:                  cloneStoryCanonical(in.StoryCanonical),
		FatalErrors:                     append([]string(nil), in.FatalErrors...),
		RepairableIssues:                append([]string(nil), in.RepairableIssues...),
		Warnings:                        append([]string(nil), in.Warnings...),
		OptionalBackfillApplied:         in.OptionalBackfillApplied,
		HiddenOptionalSections:          append([]string(nil), in.HiddenOptionalSections...),
		FinalRenderedSections:           append([]string(nil), in.FinalRenderedSections...),
		MissingOptionalSections:         append([]string(nil), in.MissingOptionalSections...),
		CoreStoryValid:                  in.CoreStoryValid,
		GenerationSucceededWithWarnings: in.GenerationSucceededWithWarnings,
	}
}

func cloneStoryCanonical(src *domain.StoryCanonicalDiagnostics) *domain.StoryCanonicalDiagnostics {
	if src == nil {
		return nil
	}
	cp := *src
	return &cp
}

func cloneStoryIncompleteContract(src *domain.Stage3StoryIncompleteDiagnostics) *domain.Stage3StoryIncompleteDiagnostics {
	if src == nil {
		return nil
	}
	cp := *src
	if len(src.RawModelJSONKeys) > 0 {
		cp.RawModelJSONKeys = append([]string(nil), src.RawModelJSONKeys...)
	}
	if len(src.LegacyFieldsFound) > 0 {
		cp.LegacyFieldsFound = append([]string(nil), src.LegacyFieldsFound...)
	}
	return &cp
}

func ollamaGenerationSuggestedAction(code string) string {
	switch code {
	case "timeout", "prompt_too_large":
		return "Try a smaller date range or close other GPU-heavy apps, then generate again."
	case "quality_check_failed":
		return "Try again after Katha compacts the final prompt, or narrow the date range so the model sees less context."
	case "json_parse_failed", "empty_response":
		return "Generate again — local models sometimes return an invalid shape on busy weeks."
	case "story_incomplete":
		return "Generate again — Katha received valid JSON but could not find a usable story paragraph."
	default:
		return ""
	}
}

func (a *App) logGeneration(story domain.Katha, tr domain.TimeRange, activityCount int) {
	if !generationDebugEnabled() && !devMocksEnabled() {
		return
	}
	logFields := fmt.Sprintf(
		"generationProvider=%s modelName=%s activityCount=%d repoCount=%d selectedCommits=%d dateRange=%s..%s",
		story.Generation.Provider,
		story.Generation.ModelName,
		activityCount,
		story.Generation.Diagnostics.RepoCount,
		story.Generation.Diagnostics.SelectedCommits,
		tr.From.Format("2006-01-02"),
		tr.To.Format("2006-01-02"),
	)
	if story.Generation.Diagnostics.FinalResult != "" {
		logFields += fmt.Sprintf(
			" finalResult=%s failedStage=%s durationMs=%d promptChars=%d retryCount=%d",
			story.Generation.Diagnostics.FinalResult,
			story.Generation.Diagnostics.FailedStage,
			story.Generation.Diagnostics.DurationMs,
			story.Generation.Diagnostics.PromptChars,
			story.Generation.Diagnostics.RetryCount,
		)
	}
	wailsruntime.LogInfo(a.ctx, logFields)
	if generationDebugEnabled() {
		wailsruntime.LogInfof(a.ctx, "generationRawCount=%d timelineCount=%d stageCount=%d", len(story.Raw), len(story.Timeline), len(story.Generation.Diagnostics.Stages))
		for _, stage := range story.Generation.Diagnostics.Stages {
			wailsruntime.LogInfof(
				a.ctx,
				"generationStage=%s durationMs=%d promptChars=%d status=%d result=%s errorType=%s",
				stage.Stage,
				stage.DurationMs,
				stage.PromptChars,
				stage.ResponseStatus,
				stage.FinalResult,
				stage.ErrorType,
			)
		}
	}
}

func generationDebugEnabled() bool {
	value := strings.TrimSpace(strings.ToLower(os.Getenv("KATHA_DEBUG_GENERATION")))
	return value == "1" || value == "true" || value == "yes"
}
