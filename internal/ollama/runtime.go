package ollama

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"time"

	"github.com/acltabontabon/katha/internal/homebrew"
)

func (b *DefaultOllamaBootstrapper) IsInstalled(ctx context.Context) bool {
	_, ok := b.lookupOllamaCLI(ctx)
	return ok
}

func (b *DefaultOllamaBootstrapper) IsRunning(ctx context.Context) bool {
	return b.fetchAPITags(ctx, b.baseURL()).OK
}

func (b *DefaultOllamaBootstrapper) Start(ctx context.Context) error {
	cli, ok := b.lookupOllamaCLI(ctx)
	if !ok {
		return newBootstrapError(ErrCodeStartFailed, errors.New("ollama CLI not found (check PATH or Homebrew install location)"))
	}
	cmd := exec.CommandContext(ctx, cli, "serve")
	if err := cmd.Start(); err != nil {
		return newBootstrapError(ErrCodeStartFailed, fmt.Errorf("unable to start Ollama: %w", err))
	}
	if err := waitForRunning(ctx, b, defaultStartupWait); err != nil {
		return newBootstrapError(ErrCodeTimeout, fmt.Errorf("ollama server fails to start: %w", err))
	}
	return nil
}

func (b *DefaultOllamaBootstrapper) TryAutoStart(ctx context.Context) error {
	base := b.baseURL()
	if b.fetchAPITags(ctx, base).OK {
		return nil
	}
	_, cliFound := b.lookupOllamaCLI(ctx)
	if cliFound {
		return b.Start(ctx)
	}
	if runtime.GOOS == "darwin" {
		if _, ok := detectDesktopApp(); ok {
			cmd := exec.CommandContext(ctx, "open", "-a", "Ollama")
			if err := cmd.Run(); err != nil {
				return newBootstrapError(ErrCodeStartFailed, fmt.Errorf("unable to open Ollama app: %w", err))
			}
			time.Sleep(startupGracePeriod)
			if err := waitForRunning(ctx, b, defaultStartupWait); err != nil {
				return err
			}
			return nil
		}
	}
	return newBootstrapError(ErrCodeStartFailed, errors.New("Ollama CLI not found and Ollama.app is not installed"))
}

func (b *DefaultOllamaBootstrapper) EnsureModel(ctx context.Context, modelName string) error {
	return b.ensureModelWithProgress(ctx, modelName, nil)
}

func (b *DefaultOllamaBootstrapper) ensureModelWithProgress(ctx context.Context, modelName string, onLine func(done, total int64, status string)) error {
	model := resolveModel(modelName)
	if b.isModelAvailable(ctx, model) {
		return nil
	}
	streamErr := b.pullModelStream(ctx, model, onLine)
	if streamErr != nil || !b.isModelAvailable(ctx, model) {
		cli, ok := b.lookupOllamaCLI(ctx)
		if !ok {
			if streamErr != nil {
				return newBootstrapError(ErrCodeModelPullFailed, fmt.Errorf("pull failed and ollama CLI not found: %w", streamErr))
			}
			return newBootstrapError(ErrCodeModelPullFailed, errors.New("ollama CLI not found for model pull"))
		}
		cmd := exec.CommandContext(ctx, cli, "pull", model)
		output, err2 := cmd.CombinedOutput()
		if err2 != nil {
			if streamErr != nil {
				return newBootstrapError(ErrCodeModelPullFailed, fmt.Errorf("failed to pull model %s: stream err %v; cli: %w (%s)", model, streamErr, err2, strings.TrimSpace(string(output))))
			}
			return newBootstrapError(ErrCodeModelPullFailed, fmt.Errorf("failed to pull model %s: %w (%s)", model, err2, strings.TrimSpace(string(output))))
		}
	}
	return nil
}

func (b *DefaultOllamaBootstrapper) pullModelStream(ctx context.Context, model string, onLine func(done, total int64, status string)) error {
	payload := map[string]any{"name": model, "stream": true}
	body, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	u := strings.TrimSuffix(b.baseURL(), "/") + "/api/pull"
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, u, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	pullClient := &http.Client{Timeout: 2 * time.Hour}
	res, err := pullClient.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode < 200 || res.StatusCode > 299 {
		bb, _ := io.ReadAll(io.LimitReader(res.Body, 2048))
		return fmt.Errorf("pull API status %d: %s", res.StatusCode, strings.TrimSpace(string(bb)))
	}
	scanner := bufio.NewScanner(res.Body)
	maxLine := 8 * 1024 * 1024
	buf := make([]byte, 0, 64*1024)
	scanner.Buffer(buf, maxLine)
	lastEmit := time.Time{}
	for scanner.Scan() {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}
		line := scanner.Bytes()
		if len(line) == 0 {
			continue
		}
		var ev struct {
			Status    string `json:"status"`
			Completed int64  `json:"completed"`
			Total     int64  `json:"total"`
		}
		if err := json.Unmarshal(line, &ev); err != nil {
			continue
		}
		if onLine != nil {
			should := time.Since(lastEmit) > 180*time.Millisecond
			if ev.Total > 0 && ev.Completed >= ev.Total {
				should = true
			}
			if should || ev.Status == "success" {
				lastEmit = time.Now()
				onLine(ev.Completed, ev.Total, ev.Status)
			}
		}
	}
	if err := scanner.Err(); err != nil {
		return err
	}
	return nil
}

func (b *DefaultOllamaBootstrapper) TestModel(ctx context.Context, modelName string) error {
	var lastErr error
	for attempt := 1; attempt <= testRetryAttempts; attempt++ {
		if attempt > 1 {
			select {
			case <-ctx.Done():
				return newBootstrapError(ErrCodeTimeout, ctx.Err())
			case <-time.After(testRetryDelay):
			}
		}
		err := b.testModelOnce(ctx, modelName)
		if err == nil {
			return nil
		}
		lastErr = err
		if !isRetryableTestError(err) {
			return err
		}
	}
	if lastErr != nil {
		return newBootstrapError(ErrCodeTestRetriesExhausted, fmt.Errorf("model test failed after retries: %w", lastErr))
	}
	return newBootstrapError(ErrCodeUnknown, errors.New("model test failed"))
}

func (b *DefaultOllamaBootstrapper) testModelOnce(ctx context.Context, modelName string) error {
	_, err := b.testModelPreview(ctx, modelName)
	return err
}

func (b *DefaultOllamaBootstrapper) testModelPreview(ctx context.Context, modelName string) (string, error) {
	payload := map[string]any{
		"model":  resolveModel(modelName),
		"stream": false,
		"prompt": testPrompt,
	}
	body, _ := json.Marshal(payload)
	u := strings.TrimSuffix(b.baseURL(), "/") + "/api/generate"
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, u, bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	res, err := b.httpClient.Do(req)
	if err != nil {
		return "", classifyHTTPErr(err)
	}
	defer res.Body.Close()
	if res.StatusCode < 200 || res.StatusCode > 299 {
		responseBody, _ := io.ReadAll(io.LimitReader(res.Body, 2048))
		bodyText := strings.TrimSpace(string(responseBody))
		if strings.Contains(strings.ToLower(bodyText), "model") && strings.Contains(strings.ToLower(bodyText), "not found") {
			return "", newBootstrapError(ErrCodeModelNotFound, fmt.Errorf("test generation failed with status %d: %s", res.StatusCode, bodyText))
		}
		if res.StatusCode == http.StatusServiceUnavailable || res.StatusCode == http.StatusBadGateway || res.StatusCode == http.StatusGatewayTimeout {
			return "", newBootstrapError(ErrCodeTimeout, fmt.Errorf("test generation failed with status %d: %s", res.StatusCode, bodyText))
		}
		return "", newBootstrapError(ErrCodeTestFailed, fmt.Errorf("test generation failed with status %d: %s", res.StatusCode, bodyText))
	}
	var parsed struct {
		Response string `json:"response"`
	}
	if err := json.NewDecoder(res.Body).Decode(&parsed); err != nil {
		return "", newBootstrapError(ErrCodeTestFailed, fmt.Errorf("invalid generation response: %w", err))
	}
	response := strings.TrimSpace(parsed.Response)
	if response == "" {
		// Empty body still means the model responded; UI treats this as a "weak" success.
		return "", nil
	}
	return response, nil
}

func (b *DefaultOllamaBootstrapper) isModelAvailable(ctx context.Context, modelName string) bool {
	tags := b.fetchAPITags(ctx, b.baseURL())
	if !tags.OK {
		return false
	}
	return modelInstalledInList(modelName, tags.Models)
}

func (b *DefaultOllamaBootstrapper) installOllama(ctx context.Context, onFoundOffPATH func(msg string)) error {
	if runtime.GOOS != "darwin" {
		return newBootstrapError(ErrCodeInstallUnsupported, errors.New("automatic installation is currently available on macOS only"))
	}
	pathSeen := os.Getenv("PATH")
	log.Printf("katha bootstrap: local AI setup PATH seen by app: %q", pathSeen)

	res := homebrew.ResolveHomebrew()
	log.Printf("katha bootstrap: brew resolution found=%v path=%q detectionReason=%s", res.Found, res.Path, res.DetectionReason)

	if !res.Found {
		log.Printf("katha bootstrap: brew not found after PATH and default install location checks")
		return newBootstrapError(ErrCodeHomebrewMissing, errors.New("homebrew not found after resolver checks"))
	}

	if res.DetectionReason != homebrew.HomebrewReasonPATH && onFoundOffPATH != nil {
		onFoundOffPATH("Homebrew is installed, but Katha could not access it through the app environment. I found it at " + res.Path + " and will use that directly.")
	}

	cmd := homebrew.NewBrewInstallOllamaCommand(ctx, res.Path)
	output, runErr := cmd.CombinedOutput()
	exitCode := -1
	var exitErr *exec.ExitError
	if errors.As(runErr, &exitErr) {
		exitCode = exitErr.ExitCode()
	}
	if runErr != nil {
		log.Printf("katha bootstrap: brew install failed brewPath=%q exitCode=%d err=%v stdout_stderr=%q", res.Path, exitCode, runErr, strings.TrimSpace(string(output)))
		return newBootstrapError(ErrCodeInstallFailed, fmt.Errorf("homebrew install failed (exit %d): %w (%s)", exitCode, runErr, strings.TrimSpace(string(output))))
	}
	log.Printf("katha bootstrap: brew install succeeded brewPath=%q exitCode=0 stdout_stderr=%q", res.Path, strings.TrimSpace(string(output)))
	return nil
}

func resolveModel(modelName string) string {
	if strings.TrimSpace(modelName) == "" {
		return DefaultModel
	}
	return modelName
}

func waitForRunning(ctx context.Context, b *DefaultOllamaBootstrapper, timeout time.Duration) error {
	pollCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	ticker := time.NewTicker(defaultPollingTicker)
	defer ticker.Stop()

	for {
		if b.IsRunning(pollCtx) {
			return nil
		}
		select {
		case <-pollCtx.Done():
			return pollCtx.Err()
		case <-ticker.C:
		}
	}
}
