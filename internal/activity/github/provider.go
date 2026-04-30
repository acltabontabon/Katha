package github

import (
	"context"
	"errors"
	"sync"

	"Katha/internal/credentials"
	"Katha/internal/domain"
	gh "Katha/internal/integration/github"
)

type Provider struct {
	client      gh.Client
	credentials credentials.Store
	mu          sync.RWMutex
	lastSummary gh.ActivitySummary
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
	result, err := p.client.FetchActivity(ctx, token, tr)
	if err != nil {
		p.mu.Lock()
		p.lastSummary = result.Summary
		p.mu.Unlock()
		return nil, err
	}
	p.mu.Lock()
	p.lastSummary = result.Summary
	p.mu.Unlock()
	return result.Activities, nil
}

func (p *Provider) LastSummary() gh.ActivitySummary {
	p.mu.RLock()
	defer p.mu.RUnlock()
	return p.lastSummary
}
