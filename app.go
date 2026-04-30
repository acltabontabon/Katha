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
	"Katha/internal/pipeline"
	"Katha/internal/store"
	wailsruntime "github.com/wailsapp/wails/v2/pkg/runtime"
)

const (
	defaultWindowWidth  = 1280
	defaultWindowHeight = 920
	minWindowWidth      = 1100
	minWindowHeight     = 800
)

type App struct {
	ctx              context.Context
	provider         domain.ActivityProvider
	mockProvider     domain.ActivityProvider
	githubProvider   domain.ActivityProvider
	normalizer       domain.ActivityNormalizer
	aggregator       domain.ActivityAggregator
	generator        domain.JournalGenerator
	journalStore     domain.JournalStore
	bootstrapper     bootstrap.OllamaBootstrapper
	settingsStore    store.SettingsStore
	credentialStore  credentials.Store
	githubClient     intgithub.Client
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

type EvidenceDTO struct {
	Label string `json:"label"`
	Repo  string `json:"repo"`
	Type  string `json:"type"`
	URL   string `json:"url"`
}

type GenerationDTO struct {
	Provider       string                   `json:"provider"`
	ModelName      string                   `json:"modelName"`
	FallbackUsed   bool                     `json:"fallbackUsed"`
	FallbackReason string                   `json:"fallbackReason"`
	Note           string                   `json:"note"`
	Diagnostics    GenerationDiagnosticsDTO `json:"diagnostics"`
}

type GenerationDiagnosticsDTO struct {
	Provider       string                          `json:"provider"`
	ModelName      string                          `json:"modelName"`
	Endpoint       string                          `json:"endpoint"`
	StartedAt      string                          `json:"startedAt"`
	DurationMs     int64                           `json:"durationMs"`
	ActivityCount  int                             `json:"activityCount"`
	PromptChars    int                             `json:"promptChars"`
	ResponseStatus int                             `json:"responseStatus"`
	ErrorType      string                          `json:"errorType"`
	RawError       string                          `json:"rawError"`
	ParseError     string                          `json:"parseError"`
	Retried        bool                            `json:"retried"`
	RetryCount     int                             `json:"retryCount"`
	FinalResult    string                          `json:"finalResult"`
	FailedStage    string                          `json:"failedStage"`
	Stages         []GenerationStageDiagnosticsDTO `json:"stages"`
	DebugSummary   string                          `json:"debugSummary,omitempty"`
}

type GenerationStageDiagnosticsDTO struct {
	Stage          string `json:"stage"`
	StartedAt      string `json:"startedAt"`
	DurationMs     int64  `json:"durationMs"`
	PromptChars    int    `json:"promptChars"`
	ResponseStatus int    `json:"responseStatus"`
	ErrorType      string `json:"errorType"`
	RawError       string `json:"rawError"`
	ParseError     string `json:"parseError"`
	Retried        bool   `json:"retried"`
	RetryCount     int    `json:"retryCount"`
	FinalResult    string `json:"finalResult"`
}

type KathaDTO struct {
	ID                     string             `json:"id"`
	CreatedAt              string             `json:"createdAt"`
	Range                  TimeRangeDTO       `json:"range"`
	Title                  string             `json:"title"`
	Summary                string             `json:"summary"`
	Opening                string             `json:"opening"`
	OpeningEvidence        []string           `json:"openingEvidence,omitempty"`
	Workstreams            []string           `json:"workstreams"`
	TopProjects            []TopProjectDTO    `json:"topProjects"`
	KeyMoments             []string           `json:"keyMoments"`
	KeyMomentsEvidence     [][]string         `json:"keyMomentsEvidence,omitempty"`
	ProblemsSolved         []string           `json:"problemsSolved"`
	ProblemsSolvedEvidence [][]string         `json:"problemsSolvedEvidence,omitempty"`
	FrictionPoints         []string           `json:"frictionPoints"`
	FrictionEvidence       [][]string         `json:"frictionEvidence,omitempty"`
	Learnings              []string           `json:"learnings"`
	LearningsEvidence      [][]string         `json:"learningsEvidence,omitempty"`
	Evidence               []EvidenceDTO      `json:"evidence"`
	PerformanceReviewNotes []string           `json:"performanceReviewNotes"`
	PerformanceEvidence    [][]string         `json:"performanceEvidence,omitempty"`
	NextChapter            []string           `json:"nextChapter"`
	Themes                 []string           `json:"themes"`
	Narrative              string             `json:"narrative"`
	Raw                    []string           `json:"raw"`
	Timeline               []TimelineDTO      `json:"timeline"`
	Generation             GenerationDTO      `json:"generation"`
	ActivitySummary        ActivitySummaryDTO `json:"activitySummary"`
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
	SelectedDefaultRange string   `json:"selectedDefaultRange"`
	GitHubUsername       string   `json:"githubUsername"`
	GitHubAvatarURL      string   `json:"githubAvatarUrl"`
	SampleActivityCount  int      `json:"sampleActivityCount"`
	AccessibleReposCount int      `json:"accessibleReposCount"`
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

func NewApp() *App {
	settingsPath := defaultSettingsPath()
	configDir, _ := os.UserConfigDir()
	credentialStore := credentials.NewGitHubTokenStore(configDir)
	githubClient := intgithub.NewClient()
	mockProvider := pipeline.MockActivityProvider{}
	githubProvider := activitygithub.NewProvider(githubClient, credentialStore)
	return &App{
		provider:       mockProvider,
		mockProvider:   mockProvider,
		githubProvider: githubProvider,
		normalizer:     pipeline.SimpleNormalizer{},
		aggregator:     pipeline.SimpleAggregator{},
		generator: pipeline.FallbackJournalGenerator{
			Primary:  pipeline.NewOllamaJournalGenerator(),
			Fallback: pipeline.TemplateJournalGenerator{},
		},
		journalStore:     store.NewMemoryJournalStore(),
		bootstrapper:     bootstrap.NewOllamaBootstrapper(),
		settingsStore:    store.NewFileSettingsStore(settingsPath),
		credentialStore:  credentialStore,
		githubClient:     githubClient,
		defaultModelName: bootstrap.DefaultModel,
	}
}

func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
	settings, err := a.settingsStore.Load(ctx)
	if err == nil {
		a.settings = settings
		a.setupCompleted = settings.SetupCompleted || settings.LocalAIReady
		if settings.ModelName != "" {
			a.defaultModelName = settings.ModelName
		}
		if settings.SelectedDefaultRange == "" {
			a.settings.SelectedDefaultRange = string(domain.RangeWeekly)
		}
		if settings.GitHubConnected {
			a.provider = a.githubProvider
		}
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
	if !a.settings.GitHubConnected {
		if !devMocksEnabled() {
			return KathaDTO{}, errors.New("GITHUB_ONBOARDING_REQUIRED: Connect GitHub to generate your Katha.")
		}
		raw, fetchErr := a.mockProvider.Fetch(a.ctx, tr, domain.FetchOptions{})
		if fetchErr != nil {
			return KathaDTO{}, fetchErr
		}
		return a.generateFromRaw(tr, raw, ActivitySummaryDTO{UserMessage: "Development mode mock activity generated."})
	}

	provider := a.activeProvider()
	raw, err := provider.Fetch(a.ctx, tr, domain.FetchOptions{})
	if err != nil {
		var ghErr *intgithub.Error
		if errors.As(err, &ghErr) {
			switch ghErr.Code {
			case intgithub.ErrNoActivity:
				return KathaDTO{}, errors.New("NO_GITHUB_ACTIVITY: GitHub is connected, but I couldn't find activity for this range.")
			case intgithub.ErrRateLimited:
				return KathaDTO{}, errors.New("GITHUB_RATE_LIMIT: GitHub asked us to slow down. Try again later.")
			case intgithub.ErrBadCredentials:
				return KathaDTO{}, errors.New("GITHUB_AUTH_FAILED: Your GitHub token is no longer valid. Reconnect GitHub to continue.")
			}
		}
		return KathaDTO{}, err
	}

	summary := ActivitySummaryDTO{}
	if summaryProvider, ok := provider.(interface {
		LastSummary() intgithub.ActivitySummary
	}); ok {
		fetchSummary := summaryProvider.LastSummary()
		summary = mapActivitySummary(fetchSummary)
		if summary.HasPartialFailures {
			summary.UserMessage = fmt.Sprintf("I couldn't read %d repositories. The rest were processed.", summary.SkippedRepoCount)
			summary.Details = strings.Join(summary.SkippedRepoDetails, "\n")
		}
	}
	return a.generateFromRaw(tr, raw, summary)
}

func (a *App) generateFromRaw(tr domain.TimeRange, raw []domain.RawActivity, activitySummary ActivitySummaryDTO) (KathaDTO, error) {
	normalized, err := a.normalizer.Normalize(a.ctx, raw)
	if err != nil {
		return KathaDTO{}, err
	}
	rangeActivity, weekly, err := a.aggregator.Aggregate(a.ctx, tr, normalized)
	if err != nil {
		return KathaDTO{}, err
	}
	req := domain.GenerationRequest{
		PreferOllama:          a.settings.LocalAIReady && a.settings.GitHubConnected && len(raw) > 0,
		ModelName:             resolveModelName("", a.defaultModelName),
		Debug:                 generationDebugEnabled(),
		AllowTemplateFallback: devMocksEnabled() && !a.settings.GitHubConnected,
	}
	katha, err := a.generator.Generate(a.ctx, rangeActivity, weekly, raw, req)
	if err != nil {
		var genErr *pipeline.GenerationError
		if errors.As(err, &genErr) {
			detailsPayload := map[string]any{
				"title":   "Local AI could not write this Katha.",
				"message": "Katha found your GitHub activity, but Ollama could not turn it into a story yet.",
				"reason":  genErr.FriendlyMessage(),
				"code":    genErr.Code,
				"details": toGenerationDiagnosticsDTO(genErr.Diagnostics),
			}
			payload, marshalErr := json.Marshal(detailsPayload)
			if marshalErr == nil {
				return KathaDTO{}, fmt.Errorf("OLLAMA_GENERATION_FAILED:%s", string(payload))
			}
		}
		return KathaDTO{}, err
	}
	a.logGeneration(katha, tr, len(raw))
	if err := a.journalStore.Save(a.ctx, katha); err != nil {
		return KathaDTO{}, err
	}
	result := toDTO(katha)
	result.ActivitySummary = activitySummary
	return result, nil
}

func (a *App) History() ([]KathaDTO, error) {
	stories, err := a.journalStore.List(a.ctx)
	if err != nil {
		return nil, err
	}
	result := make([]KathaDTO, 0, len(stories))
	for _, story := range stories {
		result = append(result, toDTO(story))
	}
	return result, nil
}

func (a *App) GetSetupStatus() (SetupStatusDTO, error) {
	modelName := a.defaultModelName
	status := a.bootstrapper.CheckStatus(a.ctx, modelName)
	dto := toSetupDTO(status, modelName, a.setupCompleted, false)
	if dto.Installed && !dto.Running && a.setupCompleted {
		if err := a.bootstrapper.Start(a.ctx); err == nil {
			status = a.bootstrapper.CheckStatus(a.ctx, modelName)
			dto = toSetupDTO(status, modelName, a.setupCompleted, true)
		}
	}
	dto.LocalAIReady = dto.Installed && dto.Running && dto.ModelAvailable && dto.TestPassed
	dto.GitHubConnected = a.settings.GitHubConnected
	dto.SelectedDefaultRange = a.selectedRange()
	dto.GitHubUsername = a.settings.GitHubUsername
	dto.GitHubAvatarURL = a.settings.GitHubAvatarURL
	dto.NeedsOnboarding = !dto.LocalAIReady || !dto.GitHubConnected
	return dto, nil
}

func (a *App) RunSetup(modelName string) (SetupStatusDTO, error) {
	resolvedModel := resolveModelName(modelName, a.defaultModelName)
	status := a.bootstrapper.Bootstrap(a.ctx, resolvedModel)
	dto := toSetupDTO(status, resolvedModel, status.TestPassed, false)
	dto.LocalAIReady = dto.Installed && dto.Running && dto.ModelAvailable && dto.TestPassed
	dto.GitHubConnected = a.settings.GitHubConnected
	dto.SelectedDefaultRange = a.selectedRange()
	dto.GitHubUsername = a.settings.GitHubUsername
	dto.GitHubAvatarURL = a.settings.GitHubAvatarURL
	dto.NeedsOnboarding = !dto.LocalAIReady || !dto.GitHubConnected
	if status.TestPassed {
		a.setupCompleted = true
		a.defaultModelName = resolvedModel
		a.settings.SetupCompleted = true
		a.settings.LocalAIReady = true
		a.settings.ModelName = resolvedModel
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
	dto.NeedsOnboarding = !dto.LocalAIReady || !dto.GitHubConnected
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

func (a *App) SkipGitHubForNow() (SetupStatusDTO, error) {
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

func (a *App) RemoveGitHubToken() error {
	_ = a.credentialStore.DeleteGitHubToken(a.ctx)
	a.settings.GitHubConnected = false
	a.settings.GitHubUsername = ""
	a.settings.GitHubAvatarURL = ""
	a.provider = a.mockProvider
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

func resolveModelName(candidate string, fallback string) string {
	if candidate != "" {
		return candidate
	}
	if fallback != "" {
		return fallback
	}
	return bootstrap.DefaultModel
}

func toSetupDTO(status bootstrap.SetupStatus, modelName string, setupCompleted bool, isAutoStart bool) SetupStatusDTO {
	return SetupStatusDTO{
		Installed:         status.Installed,
		Running:           status.Running,
		ModelAvailable:    status.ModelAvailable,
		TestPassed:        status.TestPassed,
		TestPreview:       status.TestPreview,
		CurrentStep:       status.CurrentStep,
		ErrorMessage:      status.ErrorMessage,
		ActionableMessage: status.ActionableMessage,
		Details:           status.Details,
		ErrorCode:         status.ErrorCode,
		ProgressMessage:   status.ProgressMessage,
		SuggestedActions:  status.SuggestedActions,
		CanOpenOllama:     status.CanOpenOllama,
		SetupCompleted:    setupCompleted,
		ModelName:         modelName,
		IsAutoStart:       isAutoStart,
	}
}

func (a *App) activeProvider() domain.ActivityProvider {
	if a.settings.GitHubConnected {
		return a.githubProvider
	}
	if devMocksEnabled() {
		return a.mockProvider
	}
	return a.mockProvider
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
		Title:                  story.Title,
		Summary:                story.Summary,
		Opening:                story.Opening,
		OpeningEvidence:        story.OpeningEvidence,
		Workstreams:            story.Workstreams,
		TopProjects:            topProjects,
		KeyMoments:             story.KeyMoments,
		KeyMomentsEvidence:     story.KeyMomentsEvidence,
		ProblemsSolved:         story.ProblemsSolved,
		ProblemsSolvedEvidence: story.ProblemsSolvedEvidence,
		FrictionPoints:         story.FrictionPoints,
		FrictionEvidence:       story.FrictionEvidence,
		Learnings:              story.Learnings,
		LearningsEvidence:      story.LearningsEvidence,
		Evidence:               evidence,
		PerformanceReviewNotes: story.PerformanceReviewNotes,
		PerformanceEvidence:    story.PerformanceEvidence,
		NextChapter:            story.NextChapter,
		Themes:                 story.Themes,
		Narrative:              story.Narrative,
		Raw:                    story.Raw,
		Timeline:               timeline,
		Generation: GenerationDTO{
			Provider:       story.Generation.Provider,
			ModelName:      story.Generation.ModelName,
			FallbackUsed:   story.Generation.FallbackUsed,
			FallbackReason: story.Generation.FallbackReason,
			Note:           story.Generation.Note,
			Diagnostics:    toGenerationDiagnosticsDTO(story.Generation.Diagnostics),
		},
	}
}

func toGenerationDiagnosticsDTO(in domain.GenerationDiagnostics) GenerationDiagnosticsDTO {
	stages := make([]GenerationStageDiagnosticsDTO, 0, len(in.Stages))
	for _, stage := range in.Stages {
		stages = append(stages, GenerationStageDiagnosticsDTO{
			Stage:          stage.Stage,
			StartedAt:      stage.StartedAt,
			DurationMs:     stage.DurationMs,
			PromptChars:    stage.PromptChars,
			ResponseStatus: stage.ResponseStatus,
			ErrorType:      stage.ErrorType,
			RawError:       stage.RawError,
			ParseError:     stage.ParseError,
			Retried:        stage.Retried,
			RetryCount:     stage.RetryCount,
			FinalResult:    stage.FinalResult,
		})
	}
	return GenerationDiagnosticsDTO{
		Provider:       in.Provider,
		ModelName:      in.ModelName,
		Endpoint:       in.Endpoint,
		StartedAt:      in.StartedAt,
		DurationMs:     in.DurationMs,
		ActivityCount:  in.ActivityCount,
		PromptChars:    in.PromptChars,
		ResponseStatus: in.ResponseStatus,
		ErrorType:      in.ErrorType,
		RawError:       in.RawError,
		ParseError:     in.ParseError,
		Retried:        in.Retried,
		RetryCount:     in.RetryCount,
		FinalResult:    in.FinalResult,
		FailedStage:    in.FailedStage,
		Stages:         stages,
		DebugSummary:   in.DebugSummary,
	}
}

func (a *App) logGeneration(story domain.Katha, tr domain.TimeRange, activityCount int) {
	if !generationDebugEnabled() && !devMocksEnabled() {
		return
	}
	reposCount := len(story.Workstreams)
	logFields := fmt.Sprintf(
		"generationProvider=%s modelName=%s activityCount=%d reposCount=%d dateRange=%s..%s",
		story.Generation.Provider,
		story.Generation.ModelName,
		activityCount,
		reposCount,
		tr.From.Format("2006-01-02"),
		tr.To.Format("2006-01-02"),
	)
	if strings.TrimSpace(story.Generation.FallbackReason) != "" {
		logFields += fmt.Sprintf(" fallbackReason=%s", story.Generation.FallbackReason)
	}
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
