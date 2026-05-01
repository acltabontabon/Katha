package bootstrap

import (
	"context"
	"fmt"
	"runtime"
	"strings"
	"time"
)

// Probe runs a lightweight local-AI readiness check that does not generate.
func (b *DefaultOllamaBootstrapper) Probe(ctx context.Context, modelName string) ReadinessProbe {
	model := resolveModel(modelName)
	base := b.baseURL()
	checkedAt := time.Now().UTC().Format(time.RFC3339)
	cliPath, cliFound := b.lookupOllamaCLI(ctx)
	desktopPath, desktopFound := detectDesktopApp()
	processes := detectRunningOllamaProcesses(ctx)
	tags := b.fetchAPITags(ctx, base)
	probe := ReadinessProbe{
		Provider:           "ollama",
		Endpoint:           base,
		APIServerReachable: tags.OK,
		APIServerStatus:    "unreachable",
		APIServerError:     strings.TrimSpace(tags.ErrText),
		CLIFound:           cliFound,
		CLIPath:            cliPath,
		CLIStatus:          "missing",
		DesktopAppFound:    desktopFound,
		DesktopAppPath:     desktopPath,
		RunningProcesses:   append([]OllamaProcess(nil), processes...),
		SelectedModel:      model,
		InstalledModels:    append([]string(nil), tags.Models...),
		ModelStatus:        "checking",
		Readiness:          ProbeStatusChecking,
		LastCheckedAt:      checkedAt,
		Status:             ProbeStatusChecking,
		ModelName:          model,
	}
	if cliFound {
		probe.CLIStatus = "found"
	}
	if tags.OK {
		probe.APIServerStatus = "reachable"
		probe.APIServerError = ""
	}
	if tags.OK {
		probe.Running = true
		probe.Installed = true
		probe.ModelAvailable = modelInstalledInList(model, tags.Models)
		probe.ModelPresent = probe.ModelAvailable
		if probe.ModelAvailable {
			probe.ModelStatus = "found"
		} else {
			probe.ModelStatus = "missing"
		}
		if !probe.ModelAvailable {
			probe.Readiness = ProbeStatusModelMissing
			probe.Status = probe.Readiness
			probe.ErrorMessage = fmt.Sprintf("Local writer is running, but %s is not installed yet.", model)
			probe.CanPullModel = true
			probe.CanGenerate = false
			probe.CanInstall = false
			probe.CanStart = false
			probe.Diagnostics = map[string]any{
				"note": "Server reachable but selected model missing.",
			}
			probe.Details = LocalAIDiagnostics{
				APIReachable:     true,
				APIServerStatus:  "reachable",
				APIEndpoint:      base,
				CLIFound:         cliFound,
				CLIPath:          cliPath,
				CLIStatus:        probe.CLIStatus,
				DesktopAppFound:  desktopFound,
				DesktopAppPath:   desktopPath,
				RunningProcesses: append([]OllamaProcess(nil), processes...),
				ExpectedModel:    model,
				InstalledModels:  append([]string(nil), tags.Models...),
				ModelAvailable:   false,
				ModelStatus:      "missing",
				Readiness:        probe.Readiness,
				CanGenerate:      false,
				CanInstall:       false,
				CanStart:         false,
				CanPullModel:     true,
				LastCheckAt:      checkedAt,
				Platform:         runtime.GOOS,
			}
			return probe
		}
		if !cliFound {
			probe.Readiness = ProbeStatusServerRunningCLIMissing
			probe.ErrorMessage = "Local writer ready. Ollama server is running, but the CLI is not installed or not in PATH."
			probe.Diagnostics = map[string]any{
				"note": "Ollama CLI was not found, but the Ollama server is already running. Katha can still use it.",
			}
		} else {
			probe.Readiness = ProbeStatusReady
		}
		probe.Status = probe.Readiness
		probe.CanGenerate = true
		probe.CanInstall = false
		probe.CanStart = false
		probe.CanPullModel = false
		probe.Details = LocalAIDiagnostics{
			APIReachable:     true,
			APIServerStatus:  "reachable",
			APIEndpoint:      base,
			CLIFound:         cliFound,
			CLIPath:          cliPath,
			CLIStatus:        probe.CLIStatus,
			DesktopAppFound:  desktopFound,
			DesktopAppPath:   desktopPath,
			RunningProcesses: append([]OllamaProcess(nil), processes...),
			ExpectedModel:    model,
			InstalledModels:  append([]string(nil), tags.Models...),
			ModelAvailable:   true,
			ModelStatus:      "found",
			Readiness:        probe.Readiness,
			CanGenerate:      true,
			CanInstall:       false,
			CanStart:         false,
			CanPullModel:     false,
			LastCheckAt:      checkedAt,
			Platform:         runtime.GOOS,
		}
		return probe
	}

	probe.Running = false
	probe.Installed = cliFound || desktopFound || len(processes) > 0
	probe.ModelPresent = false
	probe.ModelAvailable = false
	probe.ModelStatus = "checking"
	if probe.APIServerStatus == "" {
		probe.APIServerStatus = "unreachable"
	}
	if probe.APIServerError == "" {
		probe.APIServerError = fmt.Sprintf("Katha could not reach Ollama at %s.", displayOllamaAddr(base))
	}
	if isCustomEndpoint(base) {
		probe.Readiness = ProbeStatusEndpointUnreachable
		probe.ErrorMessage = fmt.Sprintf("Katha could not reach Ollama at %s.", base)
	} else if probe.Installed {
		probe.Readiness = ProbeStatusNotRunning
		probe.ErrorMessage = "Ollama appears to be installed, but the local server is not running."
	} else {
		probe.Readiness = ProbeStatusNotInstalled
		probe.ErrorMessage = "Ollama is not installed."
	}
	probe.Status = probe.Readiness
	probe.CanGenerate = false
	probe.CanPullModel = false
	probe.CanStart = probe.Readiness == ProbeStatusNotRunning
	probe.CanInstall = probe.Readiness == ProbeStatusNotInstalled
	probe.Diagnostics = map[string]any{
		"apiReachable":      false,
		"apiError":          probe.APIServerError,
		"customEndpoint":    isCustomEndpoint(base),
		"runningProcessCnt": len(processes),
	}
	probe.Details = LocalAIDiagnostics{
		APIReachable:     false,
		APIServerStatus:  "unreachable",
		APIEndpoint:      base,
		APIError:         probe.APIServerError,
		CLIFound:         cliFound,
		CLIPath:          cliPath,
		CLIStatus:        probe.CLIStatus,
		DesktopAppFound:  desktopFound,
		DesktopAppPath:   desktopPath,
		RunningProcesses: append([]OllamaProcess(nil), processes...),
		ExpectedModel:    model,
		InstalledModels:  append([]string(nil), tags.Models...),
		ModelAvailable:   false,
		ModelStatus:      probe.ModelStatus,
		Readiness:        probe.Readiness,
		CanGenerate:      false,
		CanInstall:       probe.CanInstall,
		CanStart:         probe.CanStart,
		CanPullModel:     false,
		LastCheckAt:      checkedAt,
		Platform:         runtime.GOOS,
	}
	return probe
}
