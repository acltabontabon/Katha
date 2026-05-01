package gitlab

// Logger receives debug-style diagnostics for GitLab API calls (no secrets).
type Logger interface {
	Debugf(format string, args ...any)
}

type noopLogger struct{}

func (noopLogger) Debugf(string, ...any) {}
