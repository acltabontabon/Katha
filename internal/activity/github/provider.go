package github

import (
	"context"
	"errors"

	"Katha/internal/credentials"
	"Katha/internal/domain"
	gh "Katha/internal/integration/github"
)

type Provider struct {
	client      gh.Client
	credentials credentials.Store
}

func NewProvider(client gh.Client, credentials credentials.Store) *Provider {
	return &Provider{client: client, credentials: credentials}
}

func (p *Provider) Fetch(ctx context.Context, tr domain.TimeRange, _ domain.FetchOptions) ([]domain.RawActivity, error) {
	token, err := p.credentials.GetGitHubToken(ctx)
	if err != nil {
		return nil, err
	}
	if token == "" {
		return nil, errors.New("github token is not set")
	}
	return p.client.FetchEvents(ctx, token, tr)
}
