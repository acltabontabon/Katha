package app

import (
	"context"
	"strings"

	"github.com/acltabontabon/katha/internal/domain"
	"github.com/acltabontabon/katha/internal/ollama"
	"github.com/acltabontabon/katha/internal/source"
	"github.com/acltabontabon/katha/internal/storage/appdata"
	storagesqlite "github.com/acltabontabon/katha/internal/storage/sqlite"
	"github.com/acltabontabon/katha/internal/store"

	wailsruntime "github.com/wailsapp/wails/v2/pkg/runtime"
)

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

func (a *App) Startup(ctx context.Context) {
	a.ctx = ctx
	a.sourceGitLab.SetLogger(wailsGitLabLogger{ctx: ctx})
	a.initChapterPersistence(ctx)
	ollama.SetAppHostOverride("")
	settings, err := a.settingsStore.Load(ctx)
	if err == nil {
		a.settings = settings
		ollama.SetAppHostOverride(strings.TrimSpace(settings.OllamaHost))
		a.setupCompleted = settings.SetupCompleted || settings.LocalAIReady
		a.defaultModelName = ollama.DefaultModel
		needsModelPersist := false
		if settings.ModelName == "" || settings.ModelName == "llama3.2:3b" || settings.ModelName == "qwen2.5:7b" || settings.ModelName != ollama.DefaultModel {
			a.settings.ModelName = ollama.DefaultModel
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

func (a *App) DomReady(ctx context.Context) {
	width := max(a.settings.Window.Width, defaultWindowWidth)
	height := max(a.settings.Window.Height, defaultWindowHeight)
	width = max(width, minWindowWidth)
	height = max(height, minWindowHeight)

	wailsruntime.WindowSetMinSize(ctx, minWindowWidth, minWindowHeight)
	wailsruntime.WindowSetSize(ctx, width, height)
	wailsruntime.WindowCenter(ctx)
}

func (a *App) Shutdown(ctx context.Context) {
	if a.chapterRepo != nil {
		_ = a.chapterRepo.Close()
	}
	width, height := wailsruntime.WindowGetSize(ctx)
	x, y := wailsruntime.WindowGetPosition(ctx)

	a.settings.Window = store.Window{
		Width:  max(width, minWindowWidth),
		Height: max(height, minWindowHeight),
		X:      x,
		Y:      y,
	}
	if err := a.settingsStore.Save(ctx, a.settings); err != nil {
		wailsruntime.LogWarningf(ctx, "Could not persist window settings: %v", err)
	}
}
