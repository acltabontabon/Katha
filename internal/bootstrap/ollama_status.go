package bootstrap

import (
	"context"
	"fmt"
	"runtime"
)

func (b *DefaultOllamaBootstrapper) CheckStatus(ctx context.Context, modelName string) SetupStatus {
	return b.checkStatusCore(ctx, modelName, true)
}

func (b *DefaultOllamaBootstrapper) CheckStatusSkipGenerate(ctx context.Context, modelName string) SetupStatus {
	return b.checkStatusCore(ctx, modelName, false)
}

func (b *DefaultOllamaBootstrapper) checkStatusCore(ctx context.Context, modelName string, runGenerate bool) SetupStatus {
	model := resolveModel(modelName)
	base := b.baseURL()
	status := SetupStatus{
		CurrentStep:     string(StepCheckingOllama),
		ProgressMessage: "Checking your local writer…",
		CanOpenOllama:   runtime.GOOS == "darwin",
	}
	tags := b.fetchAPITags(ctx, base)
	cliPath, cliFound := b.lookupOllamaCLI(ctx)
	_ = cliPath

	if tags.OK {
		status.Installed = true
		status.Running = true
		if !cliFound {
			status.ProgressMessage = "Local writer is running. The Ollama CLI was not found, but Katha can still use the local server."
		} else {
			status.ProgressMessage = "Checking whether your local writer is responding…"
		}
		if !modelInstalledInList(model, tags.Models) {
			status.ErrorCode = string(ErrCodeModelNotFound)
			status.ActionableMessage = fmt.Sprintf("Local writer is running, but %s is not installed yet.", model)
			status.SuggestedActions = []string{
				"Click Set up local AI to download the model.",
				"Keep this app open while the download finishes.",
				fmt.Sprintf("Or run: ollama pull %s", model),
			}
			return status
		}
		status.ProgressMessage = "Checking for the storytelling model…"
		status.ModelAvailable = true
		if !runGenerate {
			status.CurrentStep = string(StepCompleted)
			status.ProgressMessage = "Local writer is reachable and the model is installed."
			return status
		}
		if err := b.TestModel(ctx, model); err != nil {
			friendly, action, code, suggestions := friendlyError(err)
			status.ErrorMessage = friendly
			status.ActionableMessage = action
			status.Details = err.Error()
			status.ErrorCode = string(code)
			status.SuggestedActions = suggestions
			return status
		}
		status.TestPassed = true
		preview, _ := b.testModelPreview(ctx, model)
		status.TestPreview = preview
		status.CurrentStep = string(StepCompleted)
		status.ProgressMessage = "Local writer is ready."
		return status
	}

	status.Running = false
	status.Installed = cliFound
	reachErr := fmt.Sprintf("Katha could not reach Ollama at %s.", displayOllamaAddr(base))
	if cliFound {
		status.ErrorCode = string(ErrCodeNotRunning)
		status.ActionableMessage = reachErr
		status.SuggestedActions = []string{
			"Open the Ollama app or run `ollama serve`, then click Check Again.",
			"Confirm nothing else is blocking the API port.",
		}
		return status
	}
	status.ActionableMessage = reachErr + " Ollama may not be installed on this Mac."
	status.SuggestedActions = []string{
		"Click Set up local AI to install it automatically.",
		"If install does not start, install Ollama manually from " + manualInstallURLMac + ".",
	}
	return status
}
