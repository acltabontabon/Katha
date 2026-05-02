package generation

import (
	"errors"
	"fmt"
	"net"
	"strings"

	"github.com/acltabontabon/katha/internal/domain"
)

type GenerationError struct {
	Code        string
	Reason      string
	Cause       error
	Diagnostics domain.GenerationDiagnostics
}

func (e *GenerationError) Error() string {
	if e.Cause == nil {
		return e.Reason
	}
	return fmt.Sprintf("%s: %v", e.Reason, e.Cause)
}

func (e *GenerationError) Unwrap() error {
	return e.Cause
}

func (e *GenerationError) FriendlyMessage() string {
	switch e.Code {
	case "not_running":
		return "Ollama is not running."
	case "model_missing":
		return "The storytelling model is not installed."
	case "timeout":
		return "The local model took too long to respond."
	case "prompt_too_large":
		return "This date range produced too much activity for the current model."
	case "json_parse_failed":
		return "The local model responded, but Katha could not read the response format."
	case "story_incomplete":
		return "Katha received valid JSON, but could not find a usable story paragraph."
	case "empty_response":
		return "The local model returned an empty response."
	case "quality_check_failed":
		return "The generated journal did not meet Katha's grounded-writing rules after a retry. Try a smaller date range or generate again."
	default:
		return "Ollama could not complete this generation."
	}
}

func ClassifyGenerationError(err error) *GenerationError {
	var genErr *GenerationError
	if errors.As(err, &genErr) {
		return &GenerationError{
			Code:        genErr.Code,
			Reason:      genErr.Reason,
			Cause:       genErr.Cause,
			Diagnostics: genErr.Diagnostics,
		}
	}
	msg := strings.ToLower(err.Error())
	code := "unknown"
	switch {
	case strings.Contains(msg, "connection refused"):
		code = "not_running"
	case strings.Contains(msg, "model") && strings.Contains(msg, "not found"):
		code = "model_missing"
	case strings.Contains(msg, "timeout"), strings.Contains(msg, "deadline exceeded"):
		code = "timeout"
	case strings.Contains(msg, "status 413"), strings.Contains(msg, "too large"), strings.Contains(msg, "context length"):
		code = "prompt_too_large"
	case strings.Contains(msg, "parse"), strings.Contains(msg, "json"):
		code = "json_parse_failed"
	case strings.Contains(msg, "empty response"):
		code = "empty_response"
	case strings.Contains(msg, "status"):
		code = "http_error"
	default:
		var netErr net.Error
		if errors.As(err, &netErr) && netErr.Timeout() {
			code = "timeout"
		}
	}
	return &GenerationError{
		Code:   code,
		Reason: code,
		Cause:  err,
	}
}

// WithGenerationDiagnostics classifies err and attaches the given diagnostics
// (e.g. partial pipeline state returned alongside the error).
func WithGenerationDiagnostics(diag domain.GenerationDiagnostics, err error) *GenerationError {
	e := ClassifyGenerationError(err)
	e.Diagnostics = diag
	return e
}

func IsTransientError(code string) bool {
	return code == "timeout" || code == "http_error" || code == "not_running"
}

func SanitizeRawError(err error) string {
	if err == nil {
		return ""
	}
	msg := err.Error()
	if len(msg) > 800 {
		msg = msg[:800]
	}
	return msg
}
