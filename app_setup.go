package main

import (
	"os/exec"
	stdruntime "runtime"
	"strings"
	"time"

	"Katha/internal/bootstrap"
	"Katha/internal/domain"
	intgithub "Katha/internal/integration/github"
	"Katha/internal/ollama"
	"Katha/internal/source"

	wailsruntime "github.com/wailsapp/wails/v2/pkg/runtime"
)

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

func (a *App) selectedRange() string {
	if a.settings.SelectedDefaultRange == "" {
		return string(domain.RangeWeekly)
	}
	return a.settings.SelectedDefaultRange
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
