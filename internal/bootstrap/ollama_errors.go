package bootstrap

import (
	"context"
	"errors"
	"fmt"
	"net"
	"strings"
)

type BootstrapErrorCode string

const (
	ErrCodeTimeout              BootstrapErrorCode = "timeout"
	ErrCodeConnectionRefused    BootstrapErrorCode = "connection_refused"
	ErrCodeNotReachable         BootstrapErrorCode = "not_reachable"
	ErrCodeNotRunning           BootstrapErrorCode = "not_running"
	ErrCodeStartFailed          BootstrapErrorCode = "start_failed"
	ErrCodeModelNotFound        BootstrapErrorCode = "model_not_found"
	ErrCodeModelPullFailed      BootstrapErrorCode = "model_pull_failed"
	ErrCodeTestFailed           BootstrapErrorCode = "test_failed"
	ErrCodeTestRetriesExhausted BootstrapErrorCode = "test_retries_exhausted"
	ErrCodeHomebrewMissing      BootstrapErrorCode = "homebrew_missing"
	ErrCodeInstallUnsupported   BootstrapErrorCode = "install_unsupported"
	ErrCodeInstallFailed        BootstrapErrorCode = "install_failed"
	ErrCodeUnknown              BootstrapErrorCode = "unknown"
)

type BootstrapError struct {
	Code BootstrapErrorCode
	Err  error
}

func (e *BootstrapError) Error() string {
	return e.Err.Error()
}

func (e *BootstrapError) Unwrap() error {
	return e.Err
}

func newBootstrapError(code BootstrapErrorCode, err error) error {
	return &BootstrapError{Code: code, Err: err}
}

func friendlyError(err error) (string, string, BootstrapErrorCode, []string) {
	code := classifyErrorCode(err)
	switch code {
	case ErrCodeHomebrewMissing:
		return "I couldn't find Homebrew.", "Install Ollama manually, or install Homebrew and retry setup.", code, []string{
			"Install Ollama from " + manualInstallURLMac + ".",
			"Or install Homebrew, then retry local AI setup.",
		}
	case ErrCodeTimeout:
		return "I couldn't reach your local AI yet. It may still be starting.", "Please wait a moment and click Retry.", code, []string{
			"Click Retry to run setup again.",
			"Open Ollama manually if it is not already open.",
			"Restart the app if needed.",
		}
	case ErrCodeConnectionRefused, ErrCodeNotRunning, ErrCodeNotReachable, ErrCodeStartFailed:
		return "I couldn't start your local writer yet.", "Ollama isn't running yet. Let's try starting it again.", code, []string{
			"Try opening Ollama manually.",
			"Click Retry after it starts.",
			"Restart the app if needed.",
		}
	case ErrCodeModelNotFound:
		return "The storytelling model isn't ready yet.", "I'll download it now when you retry setup.", code, []string{
			"Click Retry to download the model.",
			"Keep your internet connection active during download.",
		}
	case ErrCodeModelPullFailed:
		return "The model download did not finish.", fmt.Sprintf("Katha could not download %s. Check your connection or try running `ollama pull %s`.", DefaultModel, DefaultModel), code, []string{
			"Retry the setup.",
			"Verify your network connection.",
		}
	default:
		return "I couldn't finish local AI setup yet.", "Please retry setup. If this keeps happening, open details and share the error.", code, []string{
			"Click Retry to re-run all setup checks.",
			"Open details if you need technical diagnostics.",
		}
	}
}

func withError(status SetupStatus, err error) SetupStatus {
	friendly, actionable, code, suggestions := friendlyError(err)
	status.ErrorMessage = friendly
	status.ActionableMessage = actionable
	status.Details = err.Error()
	status.ErrorCode = string(code)
	status.SuggestedActions = suggestions
	return status
}

func isNetErr(err error) bool {
	var netErr net.Error
	return errors.As(err, &netErr)
}

func classifyErrorCode(err error) BootstrapErrorCode {
	var bootstrapErr *BootstrapError
	if errors.As(err, &bootstrapErr) {
		return bootstrapErr.Code
	}
	msg := strings.ToLower(err.Error())
	switch {
	case strings.Contains(msg, "context deadline exceeded"), strings.Contains(msg, "timeout"):
		return ErrCodeTimeout
	case strings.Contains(msg, "connection refused"):
		return ErrCodeConnectionRefused
	case strings.Contains(msg, "model") && strings.Contains(msg, "not found"):
		return ErrCodeModelNotFound
	default:
		return ErrCodeUnknown
	}
}

func classifyHTTPErr(err error) error {
	if errors.Is(err, context.DeadlineExceeded) || strings.Contains(strings.ToLower(err.Error()), "client.timeout exceeded") {
		return newBootstrapError(ErrCodeTimeout, err)
	}
	msg := strings.ToLower(err.Error())
	if strings.Contains(msg, "connection refused") {
		return newBootstrapError(ErrCodeConnectionRefused, err)
	}
	if isNetErr(err) {
		return newBootstrapError(ErrCodeNotReachable, err)
	}
	return newBootstrapError(ErrCodeUnknown, err)
}

func isRetryableTestError(err error) bool {
	code := classifyErrorCode(err)
	return code == ErrCodeTimeout || code == ErrCodeConnectionRefused || code == ErrCodeNotReachable || code == ErrCodeNotRunning
}
