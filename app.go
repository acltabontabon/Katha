package main

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	stdruntime "runtime"
	"time"

	"Katha/internal/bootstrap"
	"Katha/internal/domain"
	"Katha/internal/pipeline"
	"Katha/internal/store"
	wailsruntime "github.com/wailsapp/wails/v2/pkg/runtime"
)

const (
	defaultWindowWidth  = 1200
	defaultWindowHeight = 900
	minWindowWidth      = 1000
	minWindowHeight     = 760
)

type App struct {
	ctx              context.Context
	provider         domain.ActivityProvider
	normalizer       domain.ActivityNormalizer
	aggregator       domain.ActivityAggregator
	generator        domain.JournalGenerator
	journalStore     domain.JournalStore
	bootstrapper     bootstrap.OllamaBootstrapper
	settingsStore    store.SettingsStore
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

type KathaDTO struct {
	ID                     string        `json:"id"`
	CreatedAt              string        `json:"createdAt"`
	Range                  TimeRangeDTO  `json:"range"`
	Title                  string        `json:"title"`
	Summary                string        `json:"summary"`
	Workstreams            []string      `json:"workstreams"`
	KeyMoments             []string      `json:"keyMoments"`
	ProblemsSolved         []string      `json:"problemsSolved"`
	FrictionPoints         []string      `json:"frictionPoints"`
	Learnings              []string      `json:"learnings"`
	Evidence               []string      `json:"evidence"`
	PerformanceReviewNotes []string      `json:"performanceReviewNotes"`
	NextChapter            string        `json:"nextChapter"`
	Narrative              string        `json:"narrative"`
	Raw                    []string      `json:"raw"`
	Timeline               []TimelineDTO `json:"timeline"`
}

type SetupStatusDTO struct {
	Installed         bool     `json:"installed"`
	Running           bool     `json:"running"`
	ModelAvailable    bool     `json:"modelAvailable"`
	TestPassed        bool     `json:"testPassed"`
	TestPreview       string   `json:"testPreview"`
	CurrentStep       string   `json:"currentStep"`
	ErrorMessage      string   `json:"errorMessage"`
	ActionableMessage string   `json:"actionableMessage"`
	Details           string   `json:"details"`
	ErrorCode         string   `json:"errorCode"`
	ProgressMessage   string   `json:"progressMessage"`
	SuggestedActions  []string `json:"suggestedActions"`
	CanOpenOllama     bool     `json:"canOpenOllama"`
	SetupCompleted    bool     `json:"setupCompleted"`
	ModelName         string   `json:"modelName"`
	NeedsOnboarding   bool     `json:"needsOnboarding"`
	IsAutoStart       bool     `json:"isAutoStart"`
}

func NewApp() *App {
	settingsPath := defaultSettingsPath()
	return &App{
		provider:         pipeline.MockActivityProvider{},
		normalizer:       pipeline.SimpleNormalizer{},
		aggregator:       pipeline.SimpleAggregator{},
		generator:        pipeline.TemplateJournalGenerator{},
		journalStore:     store.NewMemoryJournalStore(),
		bootstrapper:     bootstrap.NewOllamaBootstrapper(),
		settingsStore:    store.NewFileSettingsStore(settingsPath),
		defaultModelName: bootstrap.DefaultModel,
	}
}

func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
	settings, err := a.settingsStore.Load(ctx)
	if err == nil {
		a.settings = settings
		a.setupCompleted = settings.SetupCompleted
		if settings.ModelName != "" {
			a.defaultModelName = settings.ModelName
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

	if !a.isSavedPositionLikelyVisible(ctx, width, height) {
		wailsruntime.WindowCenter(ctx)
		return
	}
	wailsruntime.WindowSetPosition(ctx, a.settings.Window.X, a.settings.Window.Y)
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
	tr, err := parseTimeRange(preset, fromISO, toISO)
	if err != nil {
		return KathaDTO{}, err
	}
	raw, err := a.provider.Fetch(a.ctx, tr, domain.FetchOptions{
		MockTheme: domain.MockTheme(mockTheme),
	})
	if err != nil {
		return KathaDTO{}, err
	}
	normalized, err := a.normalizer.Normalize(a.ctx, raw)
	if err != nil {
		return KathaDTO{}, err
	}
	rangeActivity, weekly, err := a.aggregator.Aggregate(a.ctx, tr, normalized)
	if err != nil {
		return KathaDTO{}, err
	}
	katha, err := a.generator.Generate(a.ctx, rangeActivity, weekly)
	if err != nil {
		return KathaDTO{}, err
	}
	if err := a.journalStore.Save(a.ctx, katha); err != nil {
		return KathaDTO{}, err
	}
	return toDTO(katha), nil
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
	dto.NeedsOnboarding = !(dto.Installed && dto.Running && dto.ModelAvailable && dto.TestPassed)
	return dto, nil
}

func (a *App) RunSetup(modelName string) (SetupStatusDTO, error) {
	resolvedModel := resolveModelName(modelName, a.defaultModelName)
	status := a.bootstrapper.Bootstrap(a.ctx, resolvedModel)
	dto := toSetupDTO(status, resolvedModel, status.TestPassed, false)
	dto.NeedsOnboarding = !(dto.Installed && dto.Running && dto.ModelAvailable && dto.TestPassed)
	if status.TestPassed {
		a.setupCompleted = true
		a.defaultModelName = resolvedModel
		a.settings.SetupCompleted = true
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
	dto.NeedsOnboarding = !(dto.Installed && dto.Running && dto.ModelAvailable && dto.TestPassed)
	return dto, nil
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
		Workstreams:            story.Workstreams,
		KeyMoments:             story.KeyMoments,
		ProblemsSolved:         story.ProblemsSolved,
		FrictionPoints:         story.FrictionPoints,
		Learnings:              story.Learnings,
		Evidence:               story.Evidence,
		PerformanceReviewNotes: story.PerformanceReviewNotes,
		NextChapter:            story.NextChapter,
		Narrative:              story.Narrative,
		Raw:                    story.Raw,
		Timeline:               timeline,
	}
}
