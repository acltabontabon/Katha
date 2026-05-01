package gitlab

import (
	"errors"
	"fmt"
	"strings"
)

var (
	errUnreachable = errors.New("GITLAB_UNREACHABLE")
	errAuth        = errors.New("GITLAB_AUTH")
	errBadHost     = errors.New("GITLAB_BAD_HOST")
	errGroup       = errors.New("GITLAB_GROUP")
	errProjects    = errors.New("GITLAB_PROJECTS")
	errRateLimited = errors.New("GITLAB_RATE_LIMIT")
	// ErrNoActivity signals zero activity in the requested range (handled like GitHub ErrNoActivity).
	ErrNoActivity = errors.New("gitlab_no_activity")
	// ErrNoOwnedGitLabActivity means GitLab had activity in range but none matched the authenticated user.
	ErrNoOwnedGitLabActivity = errors.New("gitlab_no_owned_activity")
)

// Exported aliases for errors.Is outside this package (same sentinel values).
var (
	ErrUnreachable    = errUnreachable
	ErrAuth           = errAuth
	ErrBadHost        = errBadHost
	ErrGroupAccess    = errGroup
	ErrProjectsAccess = errProjects
	ErrRateLimited    = errRateLimited
)

// FriendlyMessage maps internal sentinel errors to user-facing strings (spec §7).
func FriendlyMessage(err error) string {
	if err == nil {
		return ""
	}
	switch {
	case errors.Is(err, errUnreachable):
		return "GitLab host is unreachable."
	case errors.Is(err, errAuth):
		return "Token was rejected."
	case errors.Is(err, errBadHost):
		return "This GitLab host does not look valid."
	case errors.Is(err, errGroup):
		return "Katha could not access this group."
	case errors.Is(err, errProjects):
		return "Katha could not access one or more projects."
	case errors.Is(err, errRateLimited):
		return "GitLab asked us to slow down. Try again later."
	case errors.Is(err, ErrNoOwnedGitLabActivity):
		return "GitLab had activity in this range, but none matched your identity for journaling."
	default:
		s := err.Error()
		if strings.TrimSpace(s) == "" {
			return "GitLab request failed."
		}
		return s
	}
}

// RedactToken replaces PAT-like strings in diagnostics.
func RedactToken(s string) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return ""
	}
	const mask = "***"
	lower := strings.ToLower(s)
	for _, prefix := range []string{"glpat-", "gldt-", "gitlab_pat_"} {
		if strings.HasPrefix(lower, strings.TrimSuffix(prefix, "_")) || strings.Contains(lower, prefix) {
			return mask
		}
	}
	if len(s) > 12 && strings.Count(s, "-") >= 4 {
		return mask
	}
	return s
}

// WrapUnreachable wraps a network error.
func WrapUnreachable(cause error) error {
	return fmt.Errorf("%w: %w", errUnreachable, cause)
}
