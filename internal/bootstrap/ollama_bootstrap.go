package bootstrap

import (
	"context"
	"errors"
	"fmt"
	"runtime"
	"strings"
	"time"
)

func (b *DefaultOllamaBootstrapper) Bootstrap(ctx context.Context, modelName string, onProgress func(SetupStatus)) SetupStatus {
	model := resolveModel(modelName)
	status := SetupStatus{
		CurrentStep:     string(StepCheckingOllama),
		ProgressMessage: "Checking your local writer…",
		CanOpenOllama:   runtime.GOOS == "darwin",
	}
	emit := func() {
		if onProgress != nil {
			onProgress(status)
		}
	}
	base := b.baseURL()
	tags := b.fetchAPITags(ctx, base)
	readyForModel := false
	if tags.OK {
		status.Installed = true
		status.Running = true
		status.ProgressMessage = "Local writer is already running."
		emit()
		readyForModel = true
	}

	if !readyForModel {
		_, cliFound := b.lookupOllamaCLI(ctx)
		status.Installed = cliFound
		emit()

		if !cliFound {
			if runtime.GOOS != "darwin" {
				return withError(status, newBootstrapError(ErrCodeInstallUnsupported, errors.New("automatic installation is currently available on macOS only")))
			}
			status.CurrentStep = string(StepInstalling)
			status.ProgressMessage = "Installing Ollama via Homebrew…"
			emit()
			if err := b.installOllama(ctx, func(msg string) {
				status.ProgressMessage = msg
				emit()
			}); err != nil {
				return withError(status, err)
			}
			tags = b.fetchAPITags(ctx, base)
			if tags.OK {
				status.Installed = true
				status.Running = true
				readyForModel = true
			} else {
				_, cliAfter := b.lookupOllamaCLI(ctx)
				if !cliAfter {
					return withError(status, newBootstrapError(ErrCodeNotReachable, fmt.Errorf(
						"after install, Katha could not find the ollama command and could not reach the server at %s (GUI apps often have a minimal PATH; try opening Ollama.app, then Retry)",
						displayOllamaAddr(base),
					)))
				}
				status.Installed = true
			}
		}

		if !readyForModel {
			status.CurrentStep = string(StepStarting)
			status.ProgressMessage = "Starting Ollama in the background…"
			emit()
			if !b.fetchAPITags(ctx, base).OK {
				if err := b.Start(ctx); err != nil {
					return withError(status, err)
				}
				time.Sleep(startupGracePeriod)
				status.ProgressMessage = "Waiting for Ollama to accept connections…"
				emit()
				if err := waitForRunning(ctx, b, defaultStartupWait); err != nil {
					return withError(status, newBootstrapError(ErrCodeTimeout, fmt.Errorf("ollama server fails to start: %w", err)))
				}
			}
			tags = b.fetchAPITags(ctx, base)
			if !tags.OK {
				return withError(status, newBootstrapError(ErrCodeNotReachable, fmt.Errorf("Katha could not reach Ollama at %s", displayOllamaAddr(base))))
			}
			status.Installed = true
			status.Running = true
			emit()
		}
	}

	status.CurrentStep = string(StepDownloading)
	status.DownloadCompleted = 0
	status.DownloadTotal = 0
	status.ProgressMessage = fmt.Sprintf("Downloading model (%s)…", model)
	emit()
	if err := b.ensureModelWithProgress(ctx, model, func(done, total int64, line string) {
		status.DownloadCompleted = done
		status.DownloadTotal = total
		status.DownloadLastStatus = line
		if total > 0 {
			pct := float64(done) * 100 / float64(total)
			status.ProgressMessage = fmt.Sprintf("Downloading model (%s) — %.0f%%", model, pct)
		} else if strings.TrimSpace(line) != "" {
			status.ProgressMessage = fmt.Sprintf("Downloading model (%s) — %s", model, line)
		} else {
			status.ProgressMessage = fmt.Sprintf("Downloading model (%s)…", model)
		}
		emit()
	}); err != nil {
		return withError(status, err)
	}
	status.ModelAvailable = true
	status.DownloadCompleted = 0
	status.DownloadTotal = 0

	status.CurrentStep = string(StepLoadingModel)
	status.ProgressMessage = "Preparing the local model in memory…"
	emit()

	status.CurrentStep = string(StepRunningTest)
	status.ProgressMessage = "Verifying the model can generate a Katha…"
	emit()
	if err := b.TestModel(ctx, model); err != nil {
		return withError(status, err)
	}
	status.TestPassed = true
	preview, _ := b.testModelPreview(ctx, model)
	status.TestPreview = preview
	status.CurrentStep = string(StepCompleted)
	status.ActionableMessage = "Your local writer is ready. Your work will be processed privately on this Mac."
	status.ProgressMessage = "Local writer is ready."
	emit()
	return status
}

func (b *DefaultOllamaBootstrapper) RunModelTest(ctx context.Context, modelName string) SetupStatus {
	model := resolveModel(modelName)
	status := SetupStatus{
		CurrentStep:     string(StepRunningTest),
		ProgressMessage: "Verifying the model can generate a Katha…",
		CanOpenOllama:   runtime.GOOS == "darwin",
	}
	base := b.baseURL()
	tags := b.fetchAPITags(ctx, base)
	if !tags.OK {
		_, cliFound := b.lookupOllamaCLI(ctx)
		status.Installed = cliFound
		status.Running = false
		status.ErrorCode = string(ErrCodeNotRunning)
		status.ActionableMessage = fmt.Sprintf("Katha could not reach Ollama at %s.", displayOllamaAddr(base))
		if cliFound {
			status.SuggestedActions = []string{
				"Open Ollama manually, then click Test again.",
			}
		} else {
			status.SuggestedActions = []string{
				"Run full setup to install Ollama.",
			}
		}
		return status
	}
	status.Installed = true
	status.Running = true
	if !modelInstalledInList(model, tags.Models) {
		status.ErrorCode = string(ErrCodeModelNotFound)
		status.ActionableMessage = fmt.Sprintf("Local writer is running, but %s is not installed yet.", model)
		status.SuggestedActions = []string{
			"Run full setup to download the model.",
			fmt.Sprintf("Or run: ollama pull %s", model),
		}
		return status
	}
	status.ModelAvailable = true
	preview, err := b.testModelPreview(ctx, model)
	if err != nil {
		return withError(status, err)
	}
	status.TestPassed = true
	status.TestPreview = preview
	status.CurrentStep = string(StepCompleted)
	status.ProgressMessage = "Local writer is ready."
	status.ActionableMessage = "Your local writer is ready. Your work will be processed privately on this Mac."
	return status
}
