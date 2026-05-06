package modeljson

import (
	"errors"
	"net"
	"strings"
)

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

func IsTransientError(code string) bool {
	return code == "timeout" || code == "http_error" || code == "not_running"
}

func ClassifyError(err error) string {
	msg := strings.ToLower(err.Error())
	switch {
	case strings.Contains(msg, "connection refused"):
		return "not_running"
	case strings.Contains(msg, "model") && strings.Contains(msg, "not found"):
		return "model_missing"
	case strings.Contains(msg, "timeout"), strings.Contains(msg, "deadline exceeded"):
		return "timeout"
	case strings.Contains(msg, "status 413"), strings.Contains(msg, "too large"), strings.Contains(msg, "context length"):
		return "prompt_too_large"
	case strings.Contains(msg, "parse"), strings.Contains(msg, "json"):
		return "json_parse_failed"
	case strings.Contains(msg, "empty response"):
		return "empty_response"
	case strings.Contains(msg, "status"):
		return "http_error"
	default:
		var netErr net.Error
		if errors.As(err, &netErr) && netErr.Timeout() {
			return "timeout"
		}
	}
	return "unknown"
}
