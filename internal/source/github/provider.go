package github

import (
	"context"
	"errors"
	"regexp"
	"sort"
	"strings"

	"github.com/acltabontabon/katha/internal/domain"
	intgithub "github.com/acltabontabon/katha/internal/integration/github"
	"github.com/acltabontabon/katha/internal/source"
)

// Provider implements source.Provider using the existing GitHub HTTP client.
type Provider struct {
	Client intgithub.Client
}

var _ source.Provider = (*Provider)(nil)

// NewProvider builds a GitHub source provider.
func NewProvider(c intgithub.Client) *Provider {
	return &Provider{Client: c}
}

func (p *Provider) ProviderID() string { return source.IDGitHub }

func (p *Provider) DisplayName() string { return "GitHub" }

func (p *Provider) TestConnection(ctx context.Context, cfg source.Config) (*source.ConnectionStatus, error) {
	token := strings.TrimSpace(cfg.Token)
	if token == "" {
		return &source.ConnectionStatus{OK: false, Message: "GitHub token is not set."}, nil
	}
	prof, err := p.Client.VerifyToken(ctx, token)
	if err != nil {
		return &source.ConnectionStatus{OK: false, Message: err.Error()}, nil
	}
	return &source.ConnectionStatus{
		OK:        true,
		Username:  prof.Username,
		AvatarURL: prof.AvatarURL,
		Message:   "Connected to GitHub.",
	}, nil
}

func (p *Provider) FetchActivity(ctx context.Context, cfg source.Config, q source.ActivityQuery) (*source.NormalizedActivityResult, error) {
	token := strings.TrimSpace(cfg.Token)
	if token == "" {
		return nil, errors.New("github token is not set")
	}
	tr := domain.TimeRange{From: q.RangeStart, To: q.RangeEnd, Preset: domain.RangeWeekly}
	result, err := p.Client.FetchActivity(ctx, token, tr)
	n := buildNormalizedFromFetch(result, q)
	if err != nil {
		return n, err
	}
	return n, nil
}

func buildNormalizedFromFetch(fr intgithub.FetchResult, q source.ActivityQuery) *source.NormalizedActivityResult {
	n := &source.NormalizedActivityResult{
		Provider:     source.IDGitHub,
		Host:         "github.com",
		RangeStart:   q.RangeStart,
		RangeEnd:     q.RangeEnd,
		Commits:      nil,
		PullRequests: nil,
		Issues:       nil,
	}
	summary := fr.Summary
	for _, d := range summary.SkippedRepoDetails {
		n.PartialFailures = append(n.PartialFailures, source.PartialFailure{Resource: d, Reason: "skipped"})
	}

	byRepo := map[string]*repoAgg{}
	for _, a := range fr.Activities {
		g := byRepo[a.Repo]
		if g == nil {
			g = &repoAgg{}
			byRepo[a.Repo] = g
		}
		switch a.Type {
		case domain.ActivityCommit:
			g.commits++
			g.commitTitles = append(g.commitTitles, firstLineGitHub(a.Title))
		case domain.ActivityPR:
			g.prs++
			g.prTitles = append(g.prTitles, strings.TrimSpace(a.Title))
		case domain.ActivityIssue:
			g.issues++
			g.issueTitles = append(g.issueTitles, strings.TrimSpace(a.Title))
		}
	}

	for repo, g := range byRepo {
		themes := inferThemesSimple(append(append([]string{}, g.commitTitles...), g.prTitles...))
		signals := strongestSignalsGitHub(g.commits, g.prs, g.issues)
		score := g.commits*1 + g.prs*3 + g.issues*2 + len(themes) + len(signals)
		n.Repositories = append(n.Repositories, source.NormalizedRepositoryActivity{
			Name:             repo[strings.LastIndex(repo, "/")+1:],
			FullName:         repo,
			WebURL:           "https://github.com/" + repo,
			CommitCount:      g.commits,
			PullRequestCount: g.prs,
			IssueCount:       g.issues,
			ActivityScore:    score,
			DetectedThemes:   themes,
			StrongestSignals: signals,
		})
	}
	sort.Slice(n.Repositories, func(i, j int) bool {
		return n.Repositories[i].FullName < n.Repositories[j].FullName
	})

	for _, a := range fr.Activities {
		repo := a.Repo
		switch a.Type {
		case domain.ActivityCommit:
			id := shaFromMetadata(a.Metadata)
			if id == "" {
				id = strings.TrimPrefix(a.ID, "commit-")
			}
			n.Commits = append(n.Commits, source.NormalizedCommit{
				Provider:     source.IDGitHub,
				RepoFullName: repo,
				ID:           id,
				ShortID:      shortSHA(id),
				Message:      a.Title,
				Title:        firstLineGitHub(a.Title),
				AuthoredAt:   a.Timestamp,
				CommittedAt:  a.Timestamp,
				WebURL:       a.URL,
			})
		case domain.ActivityPR:
			num := numFromMetadata(a.Metadata, "number")
			n.PullRequests = append(n.PullRequests, source.NormalizedPullRequest{
				Provider:     source.IDGitHub,
				RepoFullName: repo,
				ID:           a.ID,
				Number:       num,
				Title:        strings.TrimSpace(a.Title),
				State:        "open",
				CreatedAt:    a.Timestamp,
				UpdatedAt:    a.Timestamp,
				WebURL:       a.URL,
			})
		case domain.ActivityIssue:
			num := numFromMetadata(a.Metadata, "number")
			n.Issues = append(n.Issues, source.NormalizedIssue{
				Provider:     source.IDGitHub,
				RepoFullName: repo,
				ID:           a.ID,
				Number:       num,
				Title:        strings.TrimSpace(a.Title),
				State:        "open",
				CreatedAt:    a.Timestamp,
				UpdatedAt:    a.Timestamp,
				WebURL:       a.URL,
			})
		}
	}

	n.Counts = source.ActivityCounts{
		Commits:      summary.CommitCount,
		PullRequests: summary.PullRequestCount,
		Issues:       summary.IssueCount,
		Repositories: summary.RepositoryCount,
	}
	return n
}

type repoAgg struct {
	commits, prs, issues int
	commitTitles         []string
	prTitles             []string
	issueTitles          []string
}

func firstLineGitHub(s string) string {
	s = strings.TrimSpace(s)
	if i := strings.IndexAny(s, "\r\n"); i >= 0 {
		return strings.TrimSpace(s[:i])
	}
	return s
}

var keywordRE = regexp.MustCompile(`(?i)\b(fix|feat|refactor|perf|docs|test|chore|bug|release|migrate)\b`)

func inferThemesSimple(lines []string) []string {
	seen := map[string]struct{}{}
	var out []string
	for _, line := range lines {
		for _, m := range keywordRE.FindAllString(strings.ToLower(line), 3) {
			k := strings.TrimSpace(m)
			if k == "" {
				continue
			}
			if _, ok := seen[k]; ok {
				continue
			}
			seen[k] = struct{}{}
			out = append(out, k)
			if len(out) >= 5 {
				return out
			}
		}
	}
	return out
}

func strongestSignalsGitHub(cc, pc, ic int) []string {
	var s []string
	if cc > 0 {
		s = append(s, "commits")
	}
	if pc > 0 {
		s = append(s, "pull requests")
	}
	if ic > 0 {
		s = append(s, "issues")
	}
	return s
}

func shaFromMetadata(meta map[string]interface{}) string {
	if meta == nil {
		return ""
	}
	if v, ok := meta["sha"].(string); ok {
		return v
	}
	return ""
}

func shortSHA(full string) string {
	full = strings.TrimSpace(full)
	if len(full) >= 7 {
		return full[:7]
	}
	return full
}

func numFromMetadata(meta map[string]interface{}, key string) int {
	if meta == nil {
		return 0
	}
	switch v := meta[key].(type) {
	case float64:
		return int(v)
	case int:
		return v
	default:
		return 0
	}
}
