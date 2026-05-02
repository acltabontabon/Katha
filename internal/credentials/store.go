package credentials

import "context"

// Store persists GitHub and GitLab PATs outside SQLite (Keychain on macOS, file fallback elsewhere).
type Store interface {
	SaveGitHubToken(ctx context.Context, token string) error
	GetGitHubToken(ctx context.Context) (string, error)
	DeleteGitHubToken(ctx context.Context) error

	SaveSourceToken(ctx context.Context, provider string, token string) error
	GetSourceToken(ctx context.Context, provider string) (string, error)
	DeleteSourceToken(ctx context.Context, provider string) error
}
