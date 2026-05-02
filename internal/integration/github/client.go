package github

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/acltabontabon/katha/internal/domain"
)

var baseURL = "https://api.github.com"

type ErrorCode string

const (
	ErrBadCredentials ErrorCode = "bad_credentials"
	ErrRateLimited    ErrorCode = "rate_limited"
	ErrNoActivity     ErrorCode = "no_activity"
	ErrNetwork        ErrorCode = "network_error"
	ErrUnknown        ErrorCode = "unknown"
)

type Error struct {
	Code    ErrorCode
	Message string
	Details string
}

func (e *Error) Error() string {
	if e.Details == "" {
		return e.Message
	}
	return fmt.Sprintf("%s: %s", e.Message, e.Details)
}

type Profile struct {
	Username  string `json:"username"`
	AvatarURL string `json:"avatarUrl"`
}

type Client interface {
	VerifyToken(ctx context.Context, token string) (Profile, error)
	FetchActivity(ctx context.Context, token string, tr domain.TimeRange) (FetchResult, error)
}

type ActivitySummary struct {
	CommitCount         int      `json:"commitCount"`
	PullRequestCount    int      `json:"pullRequestCount"`
	IssueCount          int      `json:"issueCount"`
	RepositoryCount     int      `json:"repositoryCount"`
	SkippedRepoCount    int      `json:"skippedRepoCount"`
	SkippedRepoDetails  []string `json:"skippedRepoDetails"`
	PartialFailureCount int      `json:"partialFailureCount"`
}

type FetchResult struct {
	Activities []domain.RawActivity `json:"activities"`
	Summary    ActivitySummary      `json:"summary"`
}

type HTTPClient struct {
	httpClient *http.Client
}

const (
	maxReposToScan       = 20
	searchPageSize       = 100
	maxSearchPages       = 3
	repoPageSize         = 100
	maxRepoPages         = 3
	repoCommitTimeout    = 6 * time.Second
	maxErrorBodyReadSize = 2048
)

func NewClient() *HTTPClient {
	return &HTTPClient{
		httpClient: &http.Client{Timeout: 12 * time.Second},
	}
}

func (c *HTTPClient) VerifyToken(ctx context.Context, token string) (Profile, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, baseURL+"/user", nil)
	if err != nil {
		return Profile{}, err
	}
	addHeaders(req, token)
	res, err := c.httpClient.Do(req)
	if err != nil {
		return Profile{}, classifyNetworkError(err)
	}
	defer res.Body.Close()
	if res.StatusCode == http.StatusUnauthorized {
		return Profile{}, &Error{Code: ErrBadCredentials, Message: "That token didn't work. Check that it was copied correctly."}
	}
	if res.StatusCode == http.StatusForbidden || res.StatusCode == http.StatusTooManyRequests {
		return Profile{}, &Error{Code: ErrRateLimited, Message: "GitHub is asking us to slow down. Try again later."}
	}
	if res.StatusCode < 200 || res.StatusCode > 299 {
		body, _ := io.ReadAll(io.LimitReader(res.Body, 2048))
		return Profile{}, &Error{Code: ErrUnknown, Message: "Couldn't verify GitHub token.", Details: strings.TrimSpace(string(body))}
	}
	var payload struct {
		Login     string `json:"login"`
		AvatarURL string `json:"avatar_url"`
	}
	if err := json.NewDecoder(res.Body).Decode(&payload); err != nil {
		return Profile{}, &Error{Code: ErrUnknown, Message: "Couldn't parse GitHub profile.", Details: err.Error()}
	}
	return Profile{Username: payload.Login, AvatarURL: payload.AvatarURL}, nil
}

func (c *HTTPClient) FetchActivity(ctx context.Context, token string, tr domain.TimeRange) (FetchResult, error) {
	profile, err := c.VerifyToken(ctx, token)
	if err != nil {
		return FetchResult{}, err
	}

	repos, reposErr := c.fetchAccessibleRepos(ctx, token)
	if reposErr != nil {
		var ghErr *Error
		if errors.As(reposErr, &ghErr) {
			return FetchResult{}, ghErr
		}
		return FetchResult{}, &Error{Code: ErrUnknown, Message: "Couldn't load repositories from GitHub.", Details: reposErr.Error()}
	}

	summary := ActivitySummary{
		RepositoryCount: minInt(len(repos), maxReposToScan),
	}
	activities := make([]domain.RawActivity, 0, 256)

	eventActivities, err := c.fetchEvents(ctx, token, profile.Username, tr)
	if err != nil {
		var ghErr *Error
		if errors.As(err, &ghErr) && ghErr.Code != ErrNoActivity {
			return FetchResult{}, ghErr
		}
	} else {
		activities = append(activities, eventActivities...)
	}

	prActivities, err := c.searchIssuesAndPRs(ctx, token, profile.Username, tr, true)
	if err != nil {
		var ghErr *Error
		if errors.As(err, &ghErr) && ghErr.Code != ErrNoActivity {
			return FetchResult{}, ghErr
		}
	} else {
		activities = append(activities, prActivities...)
	}

	issueActivities, err := c.searchIssuesAndPRs(ctx, token, profile.Username, tr, false)
	if err != nil {
		var ghErr *Error
		if errors.As(err, &ghErr) && ghErr.Code != ErrNoActivity {
			return FetchResult{}, ghErr
		}
	} else {
		activities = append(activities, issueActivities...)
	}

	type repoResult struct {
		activities []domain.RawActivity
		repoName   string
		err        error
	}
	reposToScan := repos
	if len(reposToScan) > maxReposToScan {
		reposToScan = reposToScan[:maxReposToScan]
	}
	results := make(chan repoResult, len(reposToScan))
	var wg sync.WaitGroup
	for _, repo := range reposToScan {
		repo := repo
		wg.Add(1)
		go func() {
			defer wg.Done()
			repoCtx, cancel := context.WithTimeout(ctx, repoCommitTimeout)
			defer cancel()
			commitActivities, commitErr := c.fetchRepoCommits(repoCtx, token, profile.Username, repo, tr)
			results <- repoResult{
				activities: commitActivities,
				repoName:   repo.FullName,
				err:        commitErr,
			}
		}()
	}
	wg.Wait()
	close(results)

	for result := range results {
		if result.err != nil {
			summary.SkippedRepoCount++
			summary.PartialFailureCount++
			summary.SkippedRepoDetails = append(summary.SkippedRepoDetails, fmt.Sprintf("%s skipped", result.repoName))
			continue
		}
		activities = append(activities, result.activities...)
	}

	activities = dedupeActivities(activities)
	sort.Slice(activities, func(i, j int) bool {
		return activities[i].Timestamp.Before(activities[j].Timestamp)
	})
	for _, activity := range activities {
		switch activity.Type {
		case domain.ActivityCommit:
			summary.CommitCount++
		case domain.ActivityPR:
			summary.PullRequestCount++
		case domain.ActivityIssue:
			summary.IssueCount++
		}
	}
	if len(activities) == 0 {
		return FetchResult{
			Activities: nil,
			Summary:    summary,
		}, &Error{Code: ErrNoActivity, Message: "GitHub is connected, but I couldn't find activity for this range."}
	}
	return FetchResult{
		Activities: activities,
		Summary:    summary,
	}, nil
}

func (c *HTTPClient) fetchEvents(ctx context.Context, token string, username string, tr domain.TimeRange) ([]domain.RawActivity, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, baseURL+"/users/"+username+"/events?per_page=100", nil)
	if err != nil {
		return nil, err
	}
	addHeaders(req, token)
	res, err := c.httpClient.Do(req)
	if err != nil {
		return nil, classifyNetworkError(err)
	}
	defer res.Body.Close()
	if err := mapStatusToError(res); err != nil {
		return nil, err
	}
	var events []eventPayload
	if err := json.NewDecoder(res.Body).Decode(&events); err != nil {
		return nil, &Error{Code: ErrUnknown, Message: "Couldn't parse GitHub activity.", Details: err.Error()}
	}

	activities := make([]domain.RawActivity, 0, len(events))
	for _, event := range events {
		occurredAt, err := time.Parse(time.RFC3339, event.CreatedAt)
		if err != nil {
			continue
		}
		if occurredAt.Before(tr.From) || occurredAt.After(tr.To) {
			continue
		}
		activity, ok := mapEvent(event, occurredAt)
		if !ok {
			continue
		}
		activities = append(activities, activity)
	}
	if len(activities) == 0 {
		return nil, &Error{Code: ErrNoActivity, Message: "No matching events found for this range."}
	}
	return activities, nil
}

type searchIssueItem struct {
	ID            int64  `json:"id"`
	Title         string `json:"title"`
	HTMLURL       string `json:"html_url"`
	UpdatedAt     string `json:"updated_at"`
	RepositoryURL string `json:"repository_url"`
	PullRequest   struct {
		URL string `json:"url"`
	} `json:"pull_request"`
}

func (c *HTTPClient) searchIssuesAndPRs(ctx context.Context, token string, username string, tr domain.TimeRange, pullRequests bool) ([]domain.RawActivity, error) {
	all := make([]searchIssueItem, 0, searchPageSize)
	typeFilter := "is:issue"
	activityType := domain.ActivityIssue
	if pullRequests {
		typeFilter = "is:pr"
		activityType = domain.ActivityPR
	}
	start := tr.From.Format("2006-01-02")
	end := tr.To.Format("2006-01-02")
	for page := 1; page <= maxSearchPages; page++ {
		query := fmt.Sprintf("author:%s %s updated:%s..%s", username, typeFilter, start, end)
		endpoint := fmt.Sprintf("%s/search/issues?q=%s&sort=updated&order=desc&per_page=%d&page=%d",
			baseURL,
			url.QueryEscape(query),
			searchPageSize,
			page,
		)
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
		if err != nil {
			return nil, err
		}
		addHeaders(req, token)
		res, err := c.httpClient.Do(req)
		if err != nil {
			return nil, classifyNetworkError(err)
		}
		if err := mapStatusToError(res); err != nil {
			res.Body.Close()
			return nil, err
		}
		var payload struct {
			Items []searchIssueItem `json:"items"`
		}
		decodeErr := json.NewDecoder(res.Body).Decode(&payload)
		res.Body.Close()
		if decodeErr != nil {
			return nil, &Error{Code: ErrUnknown, Message: "Couldn't parse GitHub search results.", Details: decodeErr.Error()}
		}
		if len(payload.Items) == 0 {
			break
		}
		all = append(all, payload.Items...)
		if len(payload.Items) < searchPageSize {
			break
		}
	}

	activities := make([]domain.RawActivity, 0, len(all))
	for _, item := range all {
		ts, err := time.Parse(time.RFC3339, item.UpdatedAt)
		if err != nil {
			continue
		}
		repo := repoFromURL(item.RepositoryURL)
		activity := domain.RawActivity{
			ID:          fmt.Sprintf("search-%d", item.ID),
			Source:      "github",
			Type:        activityType,
			Title:       item.Title,
			Description: searchDescription(activityType),
			Repo:        repo,
			URL:         item.HTMLURL,
			Timestamp:   ts,
			Metadata: map[string]interface{}{
				"origin": "search",
			},
			Tags: []string{"github"},
		}
		activities = append(activities, activity)
	}
	if len(activities) == 0 {
		if pullRequests {
			return nil, &Error{Code: ErrNoActivity, Message: "No matching PRs found for this range."}
		}
		return nil, &Error{Code: ErrNoActivity, Message: "No matching issues found for this range."}
	}
	return activities, nil
}

type repoPayload struct {
	FullName string `json:"full_name"`
	Name     string `json:"name"`
	Private  bool   `json:"private"`
}

func (c *HTTPClient) fetchAccessibleRepos(ctx context.Context, token string) ([]repoPayload, error) {
	repos := make([]repoPayload, 0, repoPageSize)
	for page := 1; page <= maxRepoPages; page++ {
		endpoint := fmt.Sprintf("%s/user/repos?per_page=%d&page=%d&sort=pushed", baseURL, repoPageSize, page)
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
		if err != nil {
			return nil, err
		}
		addHeaders(req, token)
		res, err := c.httpClient.Do(req)
		if err != nil {
			return nil, classifyNetworkError(err)
		}
		if err := mapStatusToError(res); err != nil {
			res.Body.Close()
			return nil, err
		}
		var pageRepos []repoPayload
		decodeErr := json.NewDecoder(res.Body).Decode(&pageRepos)
		res.Body.Close()
		if decodeErr != nil {
			return nil, &Error{Code: ErrUnknown, Message: "Couldn't parse repository list.", Details: decodeErr.Error()}
		}
		repos = append(repos, pageRepos...)
		if len(pageRepos) < repoPageSize {
			break
		}
	}
	return repos, nil
}

type commitPayload struct {
	SHA     string `json:"sha"`
	HTMLURL string `json:"html_url"`
	Author  *struct {
		Login string `json:"login"`
	} `json:"author"`
	Commit struct {
		Message string `json:"message"`
		Author  struct {
			Name  string `json:"name"`
			Email string `json:"email"`
			Date  string `json:"date"`
		} `json:"author"`
	} `json:"commit"`
}

func (c *HTTPClient) fetchRepoCommits(ctx context.Context, token string, username string, repo repoPayload, tr domain.TimeRange) ([]domain.RawActivity, error) {
	endpoint := fmt.Sprintf("%s/repos/%s/commits?since=%s&until=%s&per_page=100",
		baseURL,
		repo.FullName,
		url.QueryEscape(tr.From.UTC().Format(time.RFC3339)),
		url.QueryEscape(tr.To.UTC().Format(time.RFC3339)),
	)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, err
	}
	addHeaders(req, token)
	res, err := c.httpClient.Do(req)
	if err != nil {
		return nil, classifyNetworkError(err)
	}
	if err := mapStatusToError(res); err != nil {
		res.Body.Close()
		return nil, err
	}
	var commits []commitPayload
	decodeErr := json.NewDecoder(res.Body).Decode(&commits)
	res.Body.Close()
	if decodeErr != nil {
		return nil, &Error{Code: ErrUnknown, Message: "Couldn't parse commits.", Details: decodeErr.Error()}
	}
	activities := make([]domain.RawActivity, 0, len(commits))
	for _, commit := range commits {
		if !commitMatchesUser(commit, username) {
			continue
		}
		at, err := time.Parse(time.RFC3339, commit.Commit.Author.Date)
		if err != nil {
			continue
		}
		title := commit.Commit.Message
		if newline := strings.Index(title, "\n"); newline > 0 {
			title = title[:newline]
		}
		activities = append(activities, domain.RawActivity{
			ID:          "commit-" + commit.SHA,
			Source:      "github",
			Type:        domain.ActivityCommit,
			Title:       title,
			Description: "Authored commit.",
			Repo:        repo.FullName,
			URL:         commit.HTMLURL,
			Timestamp:   at,
			Metadata: map[string]interface{}{
				"sha":    commit.SHA,
				"origin": "commits_api",
			},
			Tags: []string{"github"},
		})
	}
	return activities, nil
}

func commitMatchesUser(commit commitPayload, username string) bool {
	if commit.Author != nil && strings.EqualFold(commit.Author.Login, username) {
		return true
	}
	author := strings.ToLower(commit.Commit.Author.Name + " " + commit.Commit.Author.Email)
	return strings.Contains(author, strings.ToLower(username))
}

func dedupeActivities(items []domain.RawActivity) []domain.RawActivity {
	seen := make(map[string]struct{}, len(items))
	out := make([]domain.RawActivity, 0, len(items))
	for _, item := range items {
		key := string(item.Type) + "|" + item.URL + "|" + item.Timestamp.UTC().Format(time.RFC3339)
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}
		out = append(out, item)
	}
	return out
}

func searchDescription(activityType domain.ActivityKind) string {
	if activityType == domain.ActivityPR {
		return "Opened or updated a pull request."
	}
	return "Opened or updated an issue."
}

func repoFromURL(repositoryURL string) string {
	parts := strings.Split(repositoryURL, "/repos/")
	if len(parts) != 2 {
		return ""
	}
	return parts[1]
}

func mapStatusToError(res *http.Response) error {
	if res.StatusCode == http.StatusUnauthorized {
		return &Error{Code: ErrBadCredentials, Message: "That token didn't work. Check that it was copied correctly."}
	}
	if res.StatusCode == http.StatusForbidden || res.StatusCode == http.StatusTooManyRequests {
		return &Error{Code: ErrRateLimited, Message: "GitHub asked us to slow down. Try again later."}
	}
	if res.StatusCode >= 200 && res.StatusCode <= 299 {
		return nil
	}
	body, _ := io.ReadAll(io.LimitReader(res.Body, maxErrorBodyReadSize))
	return &Error{Code: ErrUnknown, Message: "GitHub request failed.", Details: strings.TrimSpace(string(body))}
}

func addHeaders(req *http.Request, token string) {
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("Authorization", "Bearer "+strings.TrimSpace(token))
	req.Header.Set("X-GitHub-Api-Version", "2022-11-28")
	req.Header.Set("User-Agent", "Katha")
}

func classifyNetworkError(err error) error {
	if errors.Is(err, context.DeadlineExceeded) {
		return &Error{Code: ErrNetwork, Message: "I couldn't reach GitHub. Check your internet connection.", Details: err.Error()}
	}
	var netErr net.Error
	if errors.As(err, &netErr) {
		return &Error{Code: ErrNetwork, Message: "I couldn't reach GitHub. Check your internet connection.", Details: err.Error()}
	}
	return &Error{Code: ErrUnknown, Message: "GitHub request failed.", Details: err.Error()}
}

type eventPayload struct {
	ID        string `json:"id"`
	Type      string `json:"type"`
	CreatedAt string `json:"created_at"`
	Repo      struct {
		Name string `json:"name"`
	} `json:"repo"`
	Payload map[string]interface{} `json:"payload"`
}

func mapEvent(event eventPayload, occurredAt time.Time) (domain.RawActivity, bool) {
	repo := event.Repo.Name
	base := domain.RawActivity{
		ID:        event.ID,
		Source:    "github",
		Repo:      repo,
		Timestamp: occurredAt,
		Metadata:  map[string]interface{}{"eventType": event.Type},
		Tags:      []string{"github"},
	}
	switch event.Type {
	case "PushEvent":
		commitCount := commitCount(event.Payload)
		base.Type = domain.ActivityCommit
		base.Title = "Pushed commits"
		base.Description = fmt.Sprintf("Pushed %d commit(s).", commitCount)
		base.Metadata["commitCount"] = commitCount
		base.URL = repoURL(repo)
		return base, true
	case "PullRequestEvent":
		base.Type = domain.ActivityPR
		base.Title = "Pull request activity"
		base.Description = "Opened or updated a pull request."
		base.URL = eventURL(event.Payload, "pull_request", repo)
		return base, true
	case "IssuesEvent":
		base.Type = domain.ActivityIssue
		base.Title = "Issue activity"
		base.Description = "Opened or updated an issue."
		base.URL = eventURL(event.Payload, "issue", repo)
		return base, true
	case "PullRequestReviewEvent", "PullRequestReviewCommentEvent":
		base.Type = domain.ActivityPR
		base.Title = "Review activity"
		base.Description = "Reviewed or commented on a pull request."
		base.URL = eventURL(event.Payload, "pull_request", repo)
		return base, true
	default:
		return domain.RawActivity{}, false
	}
}

func commitCount(payload map[string]interface{}) int {
	if payload == nil {
		return 1
	}
	raw, ok := payload["size"]
	if !ok {
		return 1
	}
	switch v := raw.(type) {
	case float64:
		if v <= 0 {
			return 1
		}
		return int(v)
	case string:
		n, err := strconv.Atoi(v)
		if err != nil || n <= 0 {
			return 1
		}
		return n
	default:
		return 1
	}
}

func minInt(a int, b int) int {
	if a < b {
		return a
	}
	return b
}

func repoURL(repo string) string {
	return "https://github.com/" + repo
}

func eventURL(payload map[string]interface{}, key string, repo string) string {
	if payload == nil {
		return repoURL(repo)
	}
	v, ok := payload[key]
	if !ok {
		return repoURL(repo)
	}
	obj, ok := v.(map[string]interface{})
	if !ok {
		return repoURL(repo)
	}
	if url, ok := obj["html_url"].(string); ok && url != "" {
		return url
	}
	return repoURL(repo)
}
