package app

import (
	"context"
	"testing"

	"github.com/acltabontabon/katha/internal/source"
	"github.com/acltabontabon/katha/internal/store"
)

type noopSettingsStore struct{}

func (noopSettingsStore) Load(context.Context) (store.AppSettings, error) {
	return store.AppSettings{}, nil
}

func (noopSettingsStore) Save(context.Context, store.AppSettings) error { return nil }

func TestSetActiveSourceProvider_invalid(t *testing.T) {
	a := &App{
		ctx:            context.Background(),
		settings:       store.AppSettings{GitHubConnected: true, GitLabConnected: true},
		settingsStore:  noopSettingsStore{},
	}
	err := a.SetActiveSourceProvider("bitbucket")
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestSetActiveSourceProvider_notConnected(t *testing.T) {
	a := &App{
		ctx:            context.Background(),
		settings:       store.AppSettings{GitHubConnected: false, GitLabConnected: true},
		settingsStore:  noopSettingsStore{},
	}
	err := a.SetActiveSourceProvider(source.IDGitHub)
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestSetActiveSourceProvider_switchesWhenBothConnected(t *testing.T) {
	a := &App{
		ctx: context.Background(),
		settings: store.AppSettings{
			GitHubConnected:          true,
			GitLabConnected:          true,
			ActiveSourceProvider:     source.IDGitLab,
		},
		settingsStore: noopSettingsStore{},
	}
	if err := a.SetActiveSourceProvider(source.IDGitHub); err != nil {
		t.Fatal(err)
	}
	if a.settings.ActiveSourceProvider != source.IDGitHub {
		t.Fatalf("active: %q", a.settings.ActiveSourceProvider)
	}
}
