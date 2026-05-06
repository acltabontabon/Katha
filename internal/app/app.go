package app

import (
	"context"
	"os"

	"github.com/acltabontabon/katha/internal/activity"
	activitygithub "github.com/acltabontabon/katha/internal/activity/github"
	activitymock "github.com/acltabontabon/katha/internal/activity/mock"
	"github.com/acltabontabon/katha/internal/credentials"
	"github.com/acltabontabon/katha/internal/domain"
	intgithub "github.com/acltabontabon/katha/internal/integration/github"
	"github.com/acltabontabon/katha/internal/ollama"
	"github.com/acltabontabon/katha/internal/pipeline"
	srcgithub "github.com/acltabontabon/katha/internal/source/github"
	srcgitlab "github.com/acltabontabon/katha/internal/source/gitlab"
	"github.com/acltabontabon/katha/internal/store"
)

type App struct {
	ctx            context.Context
	provider       activity.ActivityProvider
	mockProvider   activity.ActivityProvider
	githubProvider activity.ActivityProvider
	normalizer     activity.ActivityNormalizer
	aggregator     activity.ActivityAggregator
	generator      domain.JournalGenerator
	// Single chapter store: NewApp uses an in-memory placeholder until startup replaces it
	// with SQLite (or a fresh in-memory repo on DB failure). Nothing is merged across both.
	chapterRepo      store.ChapterRepository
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

func NewApp(version string) *App {
	settingsPath := defaultSettingsPath()
	configDir, _ := os.UserConfigDir()
	credentialStore := credentials.NewSourcePATStore(configDir)
	githubClient := intgithub.NewClient()
	mockProvider := activitymock.Provider{}
	githubProvider := activitygithub.NewProvider(githubClient, credentialStore)
	srcGH := srcgithub.NewProvider(githubClient)
	srcGL := srcgitlab.NewProvider(nil)
	return &App{
		provider:         mockProvider,
		mockProvider:     mockProvider,
		githubProvider:   githubProvider,
		sourceGitHub:     srcGH,
		sourceGitLab:     srcGL,
		normalizer:       activity.SimpleNormalizer{},
		aggregator:       activity.SimpleAggregator{},
		generator:        pipeline.NewOllamaJournalGenerator(),
		chapterRepo:      store.NewMemoryChapterRepository(),
		bootstrapper:     ollama.NewOllamaBootstrapper(),
		settingsStore:    store.NewFileSettingsStore(settingsPath),
		credentialStore:  credentialStore,
		githubClient:     githubClient,
		defaultModelName: ollama.DefaultModel,
		appVersion:       version,
	}
}
