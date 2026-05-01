package gitlab

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"Katha/internal/domain"
	"Katha/internal/source"
)

const (
	maxProjectsToScan     = 20
	maxPages              = 3
	discoverPerPage       = 100
	activityFetchPerPage  = 50
	commitFallbackPerPage = 20
)

// Provider implements source.Provider for GitLab.com and self-managed GitLab.
type Provider struct {
	Client *Client
	log    Logger
}

var _ source.Provider = (*Provider)(nil)

// NewProvider constructs a GitLab activity provider.
func NewProvider(c *Client) *Provider {
	return NewProviderWithLogger(c, nil)
}

// NewProviderWithLogger constructs a provider with optional debug logging (no secrets).
func NewProviderWithLogger(c *Client, log Logger) *Provider {
	if c == nil {
		c = NewClient()
	}
	if log == nil {
		log = noopLogger{}
	}
	return &Provider{Client: c, log: log}
}

// SetLogger replaces the activity logger (e.g. after Wails startup binds a context).
func (p *Provider) SetLogger(log Logger) {
	if p == nil {
		return
	}
	if log == nil {
		p.log = noopLogger{}
		return
	}
	p.log = log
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

	if _, err := p.Client.GetJSON(ctx, apiBase, "/user", token, nil, new(userResp)); err != nil {
		return nil, err
	}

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

	start := q.RangeStart.UTC()
	end := q.RangeEnd.UTC()
	sinceRFC := start.Format(time.RFC3339)
	untilRFC := end.Format(time.RFC3339)

	out := &source.NormalizedActivityResult{
		Provider:        source.IDGitLab,
		Host:            hostFromBase(base),
		RangeStart:      q.RangeStart,
		RangeEnd:        q.RangeEnd,
		PartialFailures: partial,
	}

	repoStats := map[string]*source.NormalizedRepositoryActivity{}
	byID := map[int]projectResp{}
	for _, proj := range projects {
		byID[proj.ID] = proj
	}

	var extraCandidates []domain.RawActivity
	seenCommitKeys := map[string]struct{}{}

	if cfg.GitLab.Scope == source.GitLabScopeUser {
		userEv, fullURL, status, uerr := p.fetchUserEvents(ctx, apiBase, token)
		if uerr != nil {
			out.PartialFailures = append(out.PartialFailures, source.PartialFailure{
				Resource: "gitlab /events (user)",
				Reason:   uerr.Error(),
			})
		} else {
			if len(userEv) == 0 {
				p.logEmpty("api_returned_empty", "user_events", fullURL, "", status, 0, sampleEvents(nil))
			} else {
				p.logFetch("user_events", fullURL, "", status, len(userEv), sampleEvents(userEv), "")
			}
			for _, ev := range userEv {
				if !eventInTimeRange(ev, start, end) {
					continue
				}
				proj, ok := byID[ev.ProjectID]
				if !ok {
					continue
				}
				repoFull := proj.PathWithNamespace
				if ra, ok := eventToRaw(ev, repoFull, proj.WebURL); ok {
					extraCandidates = append(extraCandidates, ra)
				}
			}
		}
	}

	for _, proj := range projects {
		if len(out.Commits)+len(out.PullRequests)+len(out.Issues)+len(extraCandidates) > 8000 {
			break
		}
		repoFull := proj.PathWithNamespace
		pid := strconv.Itoa(proj.ID)

		pev, peURL, peStatus, peErr := p.fetchProjectEvents(ctx, apiBase, token, pid)
		if peErr != nil {
			out.PartialFailures = append(out.PartialFailures, source.PartialFailure{
				Resource: repoFull + " (events)",
				Reason:   peErr.Error(),
			})
		} else {
			var inRange []gitlabEvent
			for _, ev := range pev {
				if eventInTimeRange(ev, start, end) {
					inRange = append(inRange, ev)
				}
			}
			if len(pev) == 0 {
				p.logEmpty("api_returned_empty", "project_events", peURL, pid, peStatus, 0, sampleEvents(pev))
			} else if len(inRange) == 0 {
				p.logFetch("project_events", peURL, pid, peStatus, len(pev), sampleEvents(pev), "date_filter_removed_all")
			} else {
				p.logFetch("project_events", peURL, pid, peStatus, len(pev), sampleEvents(pev), "")
			}
			for _, ev := range inRange {
				if ra, ok := eventToRaw(ev, repoFull, proj.WebURL); ok {
					extraCandidates = append(extraCandidates, ra)
				}
			}
			if len(inRange) == 0 {
				fb, fbURL, fbStatus, fbErr := p.fetchCommitsRecent(ctx, apiBase, token, pid, commitFallbackPerPage)
				if fbErr != nil {
					out.PartialFailures = append(out.PartialFailures, source.PartialFailure{
						Resource: repoFull + " (commits fallback)",
						Reason:   fbErr.Error(),
					})
				} else {
					if len(fb) == 0 {
						p.logEmpty("api_returned_empty", "commits_fallback", fbURL, pid, fbStatus, 0, sampleCommits(fb))
					} else {
						p.logFetch("commits_fallback", fbURL, pid, fbStatus, len(fb), sampleCommits(fb), "")
					}
					for _, c := range fb {
						if !commitInTimeRange(c, start, end) {
							continue
						}
						nc := mapCommit(repoFull, c)
						key := repoFull + "|sha|" + strings.TrimSpace(nc.ID)
						if _, dup := seenCommitKeys[key]; dup {
							continue
						}
						seenCommitKeys[key] = struct{}{}
						out.Commits = append(out.Commits, nc)
						ensureRepo(repoStats, proj, repoFull).CommitCount++
					}
				}
			}
		}

		commits, cerr := p.fetchCommitsInRange(ctx, apiBase, token, pid, start, end, sinceRFC, untilRFC)
		if cerr != nil {
			out.PartialFailures = append(out.PartialFailures, source.PartialFailure{
				Resource: repoFull + " (commits)",
				Reason:   cerr.Error(),
			})
		} else {
			for _, c := range commits {
				nc := mapCommit(repoFull, c)
				key := repoFull + "|sha|" + strings.TrimSpace(nc.ID)
				if _, dup := seenCommitKeys[key]; dup {
					continue
				}
				seenCommitKeys[key] = struct{}{}
				out.Commits = append(out.Commits, nc)
				ensureRepo(repoStats, proj, repoFull).CommitCount++
			}
		}

		gl := cfg.GitLab
		if gl.IncludeMergeRequests {
			mrs, mURL, mStatus, merr := p.fetchMergeRequestsInRange(ctx, apiBase, token, pid, start, end)
			if merr != nil {
				out.PartialFailures = append(out.PartialFailures, source.PartialFailure{
					Resource: repoFull + " (merge_requests)",
					Reason:   merr.Error(),
				})
			} else {
				p.logFetch("merge_requests", mURL, pid, mStatus, len(mrs), sampleMRs(mrs), "")
				for _, mr := range mrs {
					out.PullRequests = append(out.PullRequests, mapMR(repoFull, mr))
					ensureRepo(repoStats, proj, repoFull).PullRequestCount++
				}
			}
		}
		if gl.IncludeIssues {
			issues, iURL, iStatus, ierr := p.fetchIssuesInRange(ctx, apiBase, token, pid, start, end)
			if ierr != nil {
				out.PartialFailures = append(out.PartialFailures, source.PartialFailure{
					Resource: repoFull + " (issues)",
					Reason:   ierr.Error(),
				})
			} else {
				p.logFetch("issues", iURL, pid, iStatus, len(issues), sampleIssues(issues), "")
				for _, iss := range issues {
					out.Issues = append(out.Issues, mapIssue(repoFull, iss))
					ensureRepo(repoStats, proj, repoFull).IssueCount++
				}
			}
		}
	}

	out.ExtraRaw = dedupeGitLabExtras(out, extraCandidates)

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

	total := len(out.Commits) + len(out.PullRequests) + len(out.Issues) + len(out.ExtraRaw)
	if total == 0 {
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
		q.Set("per_page", strconv.Itoa(discoverPerPage))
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
			if len(batch) < discoverPerPage {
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
		q.Set("per_page", strconv.Itoa(discoverPerPage))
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
			if len(batch) < discoverPerPage {
				break
			}
		}
	}
	return out, partial, nil
}

func buildGitLabURL(apiBase, path string, q url.Values) string {
	u := strings.TrimRight(apiBase, "/") + path
	if len(q) > 0 {
		u += "?" + q.Encode()
	}
	return u
}

func (p *Provider) logEmpty(reason, endpoint, fullURL, projectID string, status int, apiLen int, samples []string) {
	p.log.Debugf("EMPTY_ACTIVITY_RESPONSE reason=%s endpoint=%s url=%s project_id=%s status=%d api_len=%d samples=%v",
		reason, endpoint, fullURL, projectID, status, apiLen, samples)
}

func (p *Provider) logFetch(endpoint, fullURL, projectID string, status, apiLen int, samples []string, note string) {
	if note != "" {
		p.log.Debugf("gitlab_activity_fetch endpoint=%s url=%s project_id=%s status=%d api_len=%d note=%s samples=%v",
			endpoint, fullURL, projectID, status, apiLen, note, samples)
		return
	}
	p.log.Debugf("gitlab_activity_fetch endpoint=%s url=%s project_id=%s status=%d api_len=%d samples=%v",
		endpoint, fullURL, projectID, status, apiLen, samples)
}

func sampleEvents(ev []gitlabEvent) []string {
	if len(ev) == 0 {
		return nil
	}
	n := min(2, len(ev))
	out := make([]string, 0, n)
	for i := 0; i < n; i++ {
		out = append(out, fmt.Sprintf("id=%d action=%q type=%q", ev[i].ID, ev[i].ActionName, ev[i].TargetType))
	}
	return out
}

func sampleCommits(c []commitResp) []string {
	if len(c) == 0 {
		return nil
	}
	n := min(2, len(c))
	out := make([]string, 0, n)
	for i := 0; i < n; i++ {
		out = append(out, fmt.Sprintf("short_id=%q title=%q", c[i].ShortID, truncateStr(c[i].Title, 40)))
	}
	return out
}

func sampleMRs(m []mrResp) []string {
	if len(m) == 0 {
		return nil
	}
	n := min(2, len(m))
	out := make([]string, 0, n)
	for i := 0; i < n; i++ {
		out = append(out, fmt.Sprintf("iid=%d state=%q", m[i].IID, m[i].State))
	}
	return out
}

func sampleIssues(iss []issueResp) []string {
	if len(iss) == 0 {
		return nil
	}
	n := min(2, len(iss))
	out := make([]string, 0, n)
	for i := 0; i < n; i++ {
		out = append(out, fmt.Sprintf("iid=%d state=%q", iss[i].IID, iss[i].State))
	}
	return out
}

func truncateStr(s string, max int) string {
	s = strings.TrimSpace(s)
	if len(s) <= max {
		return s
	}
	return s[:max] + "…"
}

func (p *Provider) fetchUserEvents(ctx context.Context, apiBase, token string) ([]gitlabEvent, string, int, error) {
	q := url.Values{}
	q.Set("scope", "all")
	q.Set("per_page", strconv.Itoa(activityFetchPerPage))
	q.Set("sort", "desc")
	path := "/events"
	fullURL := buildGitLabURL(apiBase, path, q)
	var batch []gitlabEvent
	status, err := p.Client.GetJSON(ctx, apiBase, path, token, q, &batch)
	return batch, fullURL, status, err
}

func (p *Provider) fetchProjectEvents(ctx context.Context, apiBase, token, projectID string) ([]gitlabEvent, string, int, error) {
	q := url.Values{}
	q.Set("per_page", strconv.Itoa(activityFetchPerPage))
	q.Set("sort", "desc")
	path := "/projects/" + url.PathEscape(projectID) + "/events"
	fullURL := buildGitLabURL(apiBase, path, q)
	var batch []gitlabEvent
	status, err := p.Client.GetJSON(ctx, apiBase, path, token, q, &batch)
	return batch, fullURL, status, err
}

func (p *Provider) fetchCommitsRecent(ctx context.Context, apiBase, token, projectID string, perPage int) ([]commitResp, string, int, error) {
	q := url.Values{}
	q.Set("per_page", strconv.Itoa(perPage))
	path := "/projects/" + url.PathEscape(projectID) + "/repository/commits"
	fullURL := buildGitLabURL(apiBase, path, q)
	var batch []commitResp
	status, err := p.Client.GetJSON(ctx, apiBase, path, token, q, &batch)
	return batch, fullURL, status, err
}

func (p *Provider) fetchCommitsInRange(ctx context.Context, apiBase, token, projectID string, start, end time.Time, sinceRFC, untilRFC string) ([]commitResp, error) {
	path := "/projects/" + url.PathEscape(projectID) + "/repository/commits"
	var collected []commitResp
	q := url.Values{}
	q.Set("per_page", strconv.Itoa(activityFetchPerPage))
	for page := 1; page <= maxPages; page++ {
		q.Set("page", strconv.Itoa(page))
		fullURL := buildGitLabURL(apiBase, path, q)
		var batch []commitResp
		status, err := p.Client.GetJSON(ctx, apiBase, path, token, q, &batch)
		if page == 1 {
			if len(batch) == 0 {
				p.logEmpty("api_returned_empty", "repository/commits", fullURL, projectID, status, 0, sampleCommits(batch))
			} else {
				p.logFetch("repository/commits_unfiltered", fullURL, projectID, status, len(batch), sampleCommits(batch), "")
			}
		}
		if err != nil {
			return nil, err
		}
		for _, c := range batch {
			if commitInTimeRange(c, start, end) {
				collected = append(collected, c)
			}
		}
		if len(batch) < activityFetchPerPage {
			break
		}
	}
	if len(collected) > 0 {
		return collected, nil
	}

	q2 := url.Values{}
	q2.Set("since", sinceRFC)
	q2.Set("until", untilRFC)
	q2.Set("per_page", strconv.Itoa(activityFetchPerPage))
	for page := 1; page <= maxPages; page++ {
		q2.Set("page", strconv.Itoa(page))
		fullURL := buildGitLabURL(apiBase, path, q2)
		var batch []commitResp
		status, err := p.Client.GetJSON(ctx, apiBase, path, token, q2, &batch)
		if page == 1 {
			if len(batch) == 0 {
				p.logEmpty("api_returned_empty", "repository/commits_since_until", fullURL, projectID, status, 0, sampleCommits(batch))
			} else {
				p.logFetch("repository/commits_since_until", fullURL, projectID, status, len(batch), sampleCommits(batch), "")
			}
		}
		if err != nil {
			return nil, err
		}
		for _, c := range batch {
			if commitInTimeRange(c, start, end) {
				collected = append(collected, c)
			}
		}
		if len(batch) < activityFetchPerPage {
			break
		}
	}
	return collected, nil
}

func (p *Provider) fetchMergeRequestsInRange(ctx context.Context, apiBase, token, projectID string, start, end time.Time) ([]mrResp, string, int, error) {
	q := url.Values{}
	q.Set("state", "all")
	q.Set("order_by", "updated_at")
	q.Set("sort", "desc")
	q.Set("per_page", strconv.Itoa(activityFetchPerPage))
	path := "/projects/" + url.PathEscape(projectID) + "/merge_requests"
	fullURL := buildGitLabURL(apiBase, path, q)
	var all []mrResp
	var lastStatus int
	for page := 1; page <= maxPages; page++ {
		q.Set("page", strconv.Itoa(page))
		var batch []mrResp
		status, err := p.Client.GetJSON(ctx, apiBase, path, token, q, &batch)
		lastStatus = status
		if err != nil {
			return nil, fullURL, status, err
		}
		for _, mr := range batch {
			if mrInTimeRange(mr, start, end) {
				all = append(all, mr)
			}
		}
		if len(batch) < activityFetchPerPage {
			break
		}
	}
	return all, fullURL, lastStatus, nil
}

func (p *Provider) fetchIssuesInRange(ctx context.Context, apiBase, token, projectID string, start, end time.Time) ([]issueResp, string, int, error) {
	q := url.Values{}
	q.Set("state", "all")
	q.Set("order_by", "updated_at")
	q.Set("sort", "desc")
	q.Set("per_page", strconv.Itoa(activityFetchPerPage))
	path := "/projects/" + url.PathEscape(projectID) + "/issues"
	fullURL := buildGitLabURL(apiBase, path, q)
	var all []issueResp
	var lastStatus int
	for page := 1; page <= maxPages; page++ {
		q.Set("page", strconv.Itoa(page))
		var batch []issueResp
		status, err := p.Client.GetJSON(ctx, apiBase, path, token, q, &batch)
		lastStatus = status
		if err != nil {
			return nil, fullURL, status, err
		}
		for _, iss := range batch {
			if issueInTimeRange(iss, start, end) {
				all = append(all, iss)
			}
		}
		if len(batch) < activityFetchPerPage {
			break
		}
	}
	return all, fullURL, lastStatus, nil
}
