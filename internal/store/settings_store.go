package store

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"sync"
)

type AppSettings struct {
	SetupCompleted       bool   `json:"setupCompleted"`
	LocalAIReady         bool   `json:"localAIReady"`
	GitHubConnected      bool   `json:"githubConnected"`
	SelectedDefaultRange string `json:"selectedDefaultRange"`
	ModelName            string `json:"modelName"`
	// OllamaHost is an optional full base URL (e.g. http://127.0.0.1:11434). Empty uses OLLAMA_HOST / default.
	OllamaHost            string `json:"ollamaHost,omitempty"`
	GitHubUsername        string `json:"githubUsername"`
	GitHubAvatarURL       string `json:"githubAvatarUrl"`
	LastLocalAIReadyAt    string `json:"lastLocalAIReadyAt"`
	LastLocalAIReadyModel string `json:"lastLocalAIReadyModel"`
	Window                Window `json:"window"`

	// ActiveSourceProvider is "github" or "gitlab" (single active source).
	ActiveSourceProvider string `json:"activeSourceProvider"`

	GitLabConnected         bool     `json:"gitlabConnected"`
	GitLabHost              string   `json:"gitlabHost"`
	GitLabUsername          string   `json:"gitlabUsername"`
	GitLabAvatarURL         string   `json:"gitlabAvatarUrl"`
	GitLabScope             string   `json:"gitlabScope"` // user | group | projects
	GitLabGroupPath         string   `json:"gitlabGroupPath"`
	GitLabProjectPaths      []string `json:"gitlabProjectPaths"`
	GitLabIncludeArchived   bool     `json:"gitlabIncludeArchived"`
	GitLabSkipMergeRequests bool     `json:"gitlabSkipMergeRequests"` // when true, exclude MRs (default false = include)
	GitLabSkipIssues        bool     `json:"gitlabSkipIssues"`        // when true, exclude issues
	// GitLabCommitEmailAliases is multiline text (one email per line) used only to match commit authorship.
	GitLabCommitEmailAliases string `json:"gitlabCommitEmailAliases,omitempty"`
}

type Window struct {
	Width  int `json:"width"`
	Height int `json:"height"`
	X      int `json:"x"`
	Y      int `json:"y"`
}

type SettingsStore interface {
	Load(ctx context.Context) (AppSettings, error)
	Save(ctx context.Context, settings AppSettings) error
}

type FileSettingsStore struct {
	path string
	mu   sync.Mutex
}

func NewFileSettingsStore(path string) *FileSettingsStore {
	return &FileSettingsStore{path: path}
}

func (s *FileSettingsStore) Load(ctx context.Context) (AppSettings, error) {
	_ = ctx
	s.mu.Lock()
	defer s.mu.Unlock()

	content, err := os.ReadFile(s.path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return AppSettings{}, nil
		}
		return AppSettings{}, err
	}
	var settings AppSettings
	if err := json.Unmarshal(content, &settings); err != nil {
		return AppSettings{}, err
	}
	return settings, nil
}

func (s *FileSettingsStore) Save(ctx context.Context, settings AppSettings) error {
	_ = ctx
	s.mu.Lock()
	defer s.mu.Unlock()

	if err := os.MkdirAll(filepath.Dir(s.path), 0o755); err != nil {
		return err
	}
	content, err := json.MarshalIndent(settings, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(s.path, content, 0o644)
}
