package source

import "context"

// Provider is the unified activity source for GitHub and GitLab.
type Provider interface {
	ProviderID() string
	DisplayName() string
	TestConnection(ctx context.Context, cfg Config) (*ConnectionStatus, error)
	FetchActivity(ctx context.Context, cfg Config, q ActivityQuery) (*NormalizedActivityResult, error)
}
