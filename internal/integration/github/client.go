package github

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"strings"
	"time"

	"Katha/internal/domain"
)

const baseURL = "https://api.github.com"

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
	FetchEvents(ctx context.Context, token string, tr domain.TimeRange) ([]domain.RawActivity, error)
}

type HTTPClient struct {
	httpClient *http.Client
}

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

func (c *HTTPClient) FetchEvents(ctx context.Context, token string, tr domain.TimeRange) ([]domain.RawActivity, error) {
	profile, err := c.VerifyToken(ctx, token)
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, baseURL+"/users/"+profile.Username+"/events?per_page=100", nil)
	if err != nil {
		return nil, err
	}
	addHeaders(req, token)
	res, err := c.httpClient.Do(req)
	if err != nil {
		return nil, classifyNetworkError(err)
	}
	defer res.Body.Close()
	if res.StatusCode == http.StatusUnauthorized {
		return nil, &Error{Code: ErrBadCredentials, Message: "That token didn't work. Check that it was copied correctly."}
	}
	if res.StatusCode == http.StatusForbidden || res.StatusCode == http.StatusTooManyRequests {
		return nil, &Error{Code: ErrRateLimited, Message: "GitHub is asking us to slow down. Try again later."}
	}
	if res.StatusCode < 200 || res.StatusCode > 299 {
		body, _ := io.ReadAll(io.LimitReader(res.Body, 2048))
		return nil, &Error{Code: ErrUnknown, Message: "Couldn't fetch GitHub activity.", Details: strings.TrimSpace(string(body))}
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
		return nil, &Error{Code: ErrNoActivity, Message: "GitHub connected, but I couldn't find recent activity yet."}
	}
	return activities, nil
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
		base.Type = domain.ActivityCommit
		base.Title = "Pushed commits"
		base.Description = "Updated branch with new commits."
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
