package github

import (
	"context"
	"errors"
	"sync"

	"github.com/acltabontabon/katha/internal/credentials"
	"github.com/acltabontabon/katha/internal/domain"
	gh "github.com/acltabontabon/katha/internal/integration/github"
	"github.com/acltabontabon/katha/internal/source"
	srcgh "github.com/acltabontabon/katha/internal/source/github"
)

// Provider adapts the unified source GitHub provider to domain.ActivityProvider.
type Provider struct {
	inner       *srcgh.Provider
	credentials credentials.Store
	mu          sync.RWMutex
	lastSummary gh.ActivitySummary
}

func NewProvider(client gh.Client, creds credentials.Store) *Provider {
	return &Provider{
		inner:       srcgh.NewProvider(client),
		credentials: creds,
	}
}

func (p *Provider) Fetch(ctx context.Context, tr domain.TimeRange, _ domain.FetchOptions) ([]domain.RawActivity, error) {
	token, err := p.credentials.GetGitHubToken(ctx)
	if err != nil {
		return nil, err
	}
	if token == "" {
		return nil, errors.New("github token is not set")
	}
	q := source.ActivityQuery{RangeStart: tr.From, RangeEnd: tr.To}
	norm, err := p.inner.FetchActivity(ctx, source.Config{Provider: source.IDGitHub, Token: token}, q)
	p.mu.Lock()
	p.lastSummary = summaryFromNormalized(norm)
	p.mu.Unlock()
	if err != nil {
		return nil, err
	}
	if norm == nil {
		return nil, errors.New("github: empty normalized result")
	}
	return norm.ToRawActivities(), nil
}

func summaryFromNormalized(n *source.NormalizedActivityResult) gh.ActivitySummary {
	if n == nil {
		return gh.ActivitySummary{}
	}
	var skipped []string
	for _, pf := range n.PartialFailures {
		skipped = append(skipped, pf.Resource)
	}
	return gh.ActivitySummary{
		CommitCount:         n.Counts.Commits,
		PullRequestCount:    n.Counts.PullRequests,
		IssueCount:          n.Counts.Issues,
		RepositoryCount:     n.Counts.Repositories,
		SkippedRepoCount:    len(n.PartialFailures),
		SkippedRepoDetails:  skipped,
		PartialFailureCount: len(n.PartialFailures),
	}
}

func (p *Provider) LastSummary() gh.ActivitySummary {
	p.mu.RLock()
	defer p.mu.RUnlock()
	return p.lastSummary
}
