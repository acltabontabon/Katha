package main

import (
	"os"

	activitygithub "Katha/internal/activity/github"
	"Katha/internal/bootstrap"
	"Katha/internal/credentials"
	intgithub "Katha/internal/integration/github"
	"Katha/internal/pipeline"
	srcgithub "Katha/internal/source/github"
	srcgitlab "Katha/internal/source/gitlab"
	"Katha/internal/store"
)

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
