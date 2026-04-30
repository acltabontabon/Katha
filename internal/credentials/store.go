package credentials

import "context"

type Store interface {
	SaveGitHubToken(ctx context.Context, token string) error
	GetGitHubToken(ctx context.Context) (string, error)
	DeleteGitHubToken(ctx context.Context) error
}
