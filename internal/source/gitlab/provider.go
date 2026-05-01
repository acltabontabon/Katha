package gitlab

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"Katha/internal/source"
)

const (
	maxProjectsToScan = 20
	maxPages          = 3
	perPage           = 100
)

// Provider implements source.Provider for GitLab.com and self-managed GitLab.
type Provider struct {
	Client *Client
}

var _ source.Provider = (*Provider)(nil)

// NewProvider constructs a GitLab activity provider.
func NewProvider(c *Client) *Provider {
	if c == nil {
		c = NewClient()
	}
	return &Provider{Client: c}
}

func (p *Provider) ProviderID() string { return source.IDGitLab }

func (p *Provider) DisplayName() string { return "GitLab" }

func (p *Provider) TestConnection(ctx context.Context, cfg source.Config) (*source.ConnectionStatus, error) {
	token := strings.TrimSpace(cfg.Token)
	if token == "" {
		return &source.ConnectionStatus{OK: false, Message: "GitLab token is not set."}, nil
	}
	base, err := NormalizeBaseURL(cfg.GitLab.BaseURL)
	if err != nil {
		return &source.ConnectionStatus{OK: false, Message: FriendlyMessage(err)}, nil
	}
	apiBase := APIBase(base)
	var u userResp
	_, err = p.Client.GetJSON(ctx, apiBase, "/user", token, nil, &u)
	if err != nil {
		if errors.Is(err, errAuth) {
			return &source.ConnectionStatus{OK: false, Message: FriendlyMessage(errAuth)}, nil
		}
		if errors.Is(err, errUnreachable) {
			return &source.ConnectionStatus{OK: false, Message: FriendlyMessage(errUnreachable)}, nil
		}
		return &source.ConnectionStatus{OK: false, Message: FriendlyMessage(err), Details: RedactToken(err.Error())}, nil
	}

	gl := cfg.GitLab
	switch gl.Scope {
	case source.GitLabScopeGroup:
		if strings.TrimSpace(gl.GroupPath) == "" {
			return &source.ConnectionStatus{OK: false, Message: "Group path is required."}, nil
		}
		gpath := EncodeProjectPath(strings.Trim(gl.GroupPath, "/"))
		var groupObj map[string]interface{}
		code, err := p.Client.GetJSON(ctx, apiBase, "/groups/"+gpath, token, nil, &groupObj)
		if code == http.StatusNotFound || code == http.StatusForbidden {
			return &source.ConnectionStatus{OK: false, Message: FriendlyMessage(errGroup)}, nil
		}
		if err != nil {
			return &source.ConnectionStatus{OK: false, Message: FriendlyMessage(err)}, nil
		}
	case source.GitLabScopeProjects:
		if len(gl.ProjectPaths) == 0 {
			return &source.ConnectionStatus{OK: false, Message: "At least one project path is required."}, nil
		}
		var failed int
		for _, raw := range gl.ProjectPaths {
			line := strings.TrimSpace(raw)
			if line == "" {
				continue
			}
			path := EncodeProjectPath(line)
			var proj projectResp
			code, err := p.Client.GetJSON(ctx, apiBase, "/projects/"+path, token, nil, &proj)
			if code == http.StatusNotFound || err != nil {
				failed++
			}
		}
		if failed > 0 {
			return &source.ConnectionStatus{OK: false, Message: FriendlyMessage(errProjects)}, nil
		}
	}

	projects, _, err := p.discoverProjects(ctx, apiBase, token, cfg.GitLab)
	if err != nil {
		return &source.ConnectionStatus{OK: false, Message: FriendlyMessage(err)}, nil
	}
	return &source.ConnectionStatus{
		OK:              true,
		Message:         "Connected to GitLab.",
		Username:        u.Username,
		AvatarURL:       u.AvatarURL,
		AccessibleCount: len(projects),
	}, nil
}

func (p *Provider) FetchActivity(ctx context.Context, cfg source.Config, q source.ActivityQuery) (*source.NormalizedActivityResult, error) {
	token := strings.TrimSpace(cfg.Token)
	if token == "" {
		return nil, errors.New("gitlab token is not set")
	}
	base, err := NormalizeBaseURL(cfg.GitLab.BaseURL)
	if err != nil {
		return nil, err
	}
	apiBase := APIBase(base)

	var u userResp
	if _, err := p.Client.GetJSON(ctx, apiBase, "/user", token, nil, &u); err != nil {
		return nil, err
	}
	userEmail := strings.ToLower(strings.TrimSpace(u.Email))

	projects, partial, err := p.discoverProjects(ctx, apiBase, token, cfg.GitLab)
	if err != nil {
		return nil, err
	}
	if len(projects) == 0 {
		n := &source.NormalizedActivityResult{
			Provider:        source.IDGitLab,
			Host:            hostFromBase(base),
			RangeStart:      q.RangeStart,
			RangeEnd:        q.RangeEnd,
			PartialFailures: partial,
		}
		return n, ErrNoActivity
	}

	since := q.RangeStart.UTC().Format(time.RFC3339)
	until := q.RangeEnd.UTC().Format(time.RFC3339)

	out := &source.NormalizedActivityResult{
		Provider:        source.IDGitLab,
		Host:            hostFromBase(base),
		RangeStart:      q.RangeStart,
		RangeEnd:        q.RangeEnd,
		PartialFailures: partial,
	}

	repoStats := map[string]*source.NormalizedRepositoryActivity{}

	for _, proj := range projects {
		if len(out.Commits)+len(out.PullRequests)+len(out.Issues) > 8000 {
			break
		}
		repoFull := proj.PathWithNamespace
		pid := strconv.Itoa(proj.ID)

		commits, cerr := p.fetchCommits(ctx, apiBase, token, pid, since, until, userEmail)
		if cerr != nil {
			out.PartialFailures = append(out.PartialFailures, source.PartialFailure{
				Resource: repoFull + " (commits)",
				Reason:   cerr.Error(),
			})
		} else {
			for _, c := range commits {
				nc := mapCommit(repoFull, c)
				out.Commits = append(out.Commits, nc)
				ensureRepo(repoStats, proj, repoFull).CommitCount++
			}
		}

		gl := cfg.GitLab
		if gl.IncludeMergeRequests {
			mrs, merr := p.fetchMergeRequests(ctx, apiBase, token, pid, since, until)
			if merr != nil {
				out.PartialFailures = append(out.PartialFailures, source.PartialFailure{
					Resource: repoFull + " (merge_requests)",
					Reason:   merr.Error(),
				})
			} else {
				for _, mr := range mrs {
					out.PullRequests = append(out.PullRequests, mapMR(repoFull, mr))
					ensureRepo(repoStats, proj, repoFull).PullRequestCount++
				}
			}
		}
		if gl.IncludeIssues {
			issues, ierr := p.fetchIssues(ctx, apiBase, token, pid, since, until)
			if ierr != nil {
				out.PartialFailures = append(out.PartialFailures, source.PartialFailure{
					Resource: repoFull + " (issues)",
					Reason:   ierr.Error(),
				})
			} else {
				for _, iss := range issues {
					out.Issues = append(out.Issues, mapIssue(repoFull, iss))
					ensureRepo(repoStats, proj, repoFull).IssueCount++
				}
			}
		}
	}

	for _, r := range repoStats {
		cc := r.CommitCount
		pc := r.PullRequestCount
		ic := r.IssueCount
		r.ActivityScore = cc*1 + pc*3 + ic*2
		if len(r.DetectedThemes) == 0 {
			r.DetectedThemes = inferThemesGitLab(cc, pc, ic)
		}
		if len(r.StrongestSignals) == 0 {
			r.StrongestSignals = strongestSignalsGitLab(cc, pc, ic)
		}
		out.Repositories = append(out.Repositories, *r)
	}

	out.Counts = source.ActivityCounts{
		Commits:      len(out.Commits),
		PullRequests: len(out.PullRequests),
		Issues:       len(out.Issues),
		Repositories: len(projects),
	}

	if len(out.Commits)+len(out.PullRequests)+len(out.Issues) == 0 {
		return out, ErrNoActivity
	}
	return out, nil
}

func hostFromBase(base string) string {
	base = strings.TrimRight(strings.TrimSpace(base), "/")
	if strings.HasPrefix(base, "https://") {
		return strings.TrimPrefix(base, "https://")
	}
	if strings.HasPrefix(base, "http://") {
		return strings.TrimPrefix(base, "http://")
	}
	return base
}

func ensureRepo(m map[string]*source.NormalizedRepositoryActivity, proj projectResp, repoFull string) *source.NormalizedRepositoryActivity {
	if x, ok := m[repoFull]; ok {
		return x
	}
	x := &source.NormalizedRepositoryActivity{
		Name:          proj.Path,
		FullName:      repoFull,
		WebURL:        proj.WebURL,
		DefaultBranch: proj.DefaultBranch,
	}
	m[repoFull] = x
	return x
}

func inferThemesGitLab(cc, pc, ic int) []string {
	var t []string
	if cc > 0 {
		t = append(t, "commits")
	}
	if pc > 0 {
		t = append(t, "merge requests")
	}
	if ic > 0 {
		t = append(t, "issues")
	}
	return t
}

func strongestSignalsGitLab(cc, pc, ic int) []string {
	return inferThemesGitLab(cc, pc, ic)
}

func (p *Provider) discoverProjects(ctx context.Context, apiBase, token string, gl source.GitLabConfig) ([]projectResp, []source.PartialFailure, error) {
	var out []projectResp
	var partial []source.PartialFailure
	switch gl.Scope {
	case source.GitLabScopeGroup:
		gpath := EncodeProjectPath(strings.Trim(gl.GroupPath, "/"))
		q := url.Values{}
		q.Set("include_subgroups", "true")
		q.Set("per_page", strconv.Itoa(perPage))
		for page := 1; page <= maxPages && len(out) < maxProjectsToScan; page++ {
			q.Set("page", strconv.Itoa(page))
			var batch []projectResp
			path := "/groups/" + gpath + "/projects"
			_, err := p.Client.GetJSON(ctx, apiBase, path, token, q, &batch)
			if err != nil {
				return nil, partial, err
			}
			for _, proj := range batch {
				if !gl.IncludeArchived && proj.Archived {
					continue
				}
				out = append(out, proj)
				if len(out) >= maxProjectsToScan {
					break
				}
			}
			if len(batch) < perPage {
				break
			}
		}
	case source.GitLabScopeProjects:
		for _, raw := range gl.ProjectPaths {
			line := strings.TrimSpace(raw)
			if line == "" {
				continue
			}
			if len(out) >= maxProjectsToScan {
				break
			}
			path := EncodeProjectPath(strings.Trim(line, "/"))
			var proj projectResp
			code, err := p.Client.GetJSON(ctx, apiBase, "/projects/"+path, token, nil, &proj)
			if err != nil || code == http.StatusNotFound {
				partial = append(partial, source.PartialFailure{Resource: line, Reason: "not found or inaccessible"})
				continue
			}
			if !gl.IncludeArchived && proj.Archived {
				continue
			}
			out = append(out, proj)
		}
	default: // user membership
		q := url.Values{}
		q.Set("membership", "true")
		q.Set("simple", "true")
		q.Set("order_by", "last_activity_at")
		q.Set("sort", "desc")
		q.Set("per_page", strconv.Itoa(perPage))
		for page := 1; page <= maxPages && len(out) < maxProjectsToScan; page++ {
			q.Set("page", strconv.Itoa(page))
			var batch []projectResp
			_, err := p.Client.GetJSON(ctx, apiBase, "/projects", token, q, &batch)
			if err != nil {
				return nil, partial, err
			}
			for _, proj := range batch {
				if !gl.IncludeArchived && proj.Archived {
					continue
				}
				out = append(out, proj)
				if len(out) >= maxProjectsToScan {
					break
				}
			}
			if len(batch) < perPage {
				break
			}
		}
	}
	return out, partial, nil
}

func (p *Provider) fetchCommits(ctx context.Context, apiBase, token, projectID, since, until, userEmail string) ([]commitResp, error) {
	q := url.Values{}
	q.Set("since", since)
	q.Set("until", until)
	q.Set("per_page", strconv.Itoa(perPage))
	var all []commitResp
	for page := 1; page <= maxPages; page++ {
		q.Set("page", strconv.Itoa(page))
		var batch []commitResp
		path := "/projects/" + url.PathEscape(projectID) + "/repository/commits"
		_, err := p.Client.GetJSON(ctx, apiBase, path, token, q, &batch)
		if err != nil {
			return nil, err
		}
		for _, c := range batch {
			if userEmail != "" && !strings.EqualFold(strings.TrimSpace(c.AuthorEmail), userEmail) {
				continue
			}
			all = append(all, c)
		}
		if len(batch) < perPage {
			break
		}
	}
	return all, nil
}

func (p *Provider) fetchMergeRequests(ctx context.Context, apiBase, token, projectID, since, until string) ([]mrResp, error) {
	q := url.Values{}
	q.Set("scope", "created_by_me")
	q.Set("updated_after", since)
	q.Set("updated_before", until)
	q.Set("per_page", strconv.Itoa(perPage))
	var all []mrResp
	for page := 1; page <= maxPages; page++ {
		q.Set("page", strconv.Itoa(page))
		var batch []mrResp
		path := "/projects/" + url.PathEscape(projectID) + "/merge_requests"
		_, err := p.Client.GetJSON(ctx, apiBase, path, token, q, &batch)
		if err != nil {
			return nil, err
		}
		all = append(all, batch...)
		if len(batch) < perPage {
			break
		}
	}
	return all, nil
}

func (p *Provider) fetchIssues(ctx context.Context, apiBase, token, projectID, since, until string) ([]issueResp, error) {
	q := url.Values{}
	q.Set("scope", "created_by_me")
	q.Set("updated_after", since)
	q.Set("updated_before", until)
	q.Set("per_page", strconv.Itoa(perPage))
	var all []issueResp
	for page := 1; page <= maxPages; page++ {
		q.Set("page", strconv.Itoa(page))
		var batch []issueResp
		path := "/projects/" + url.PathEscape(projectID) + "/issues"
		_, err := p.Client.GetJSON(ctx, apiBase, path, token, q, &batch)
		if err != nil {
			return nil, err
		}
		all = append(all, batch...)
		if len(batch) < perPage {
			break
		}
	}
	return all, nil
}
