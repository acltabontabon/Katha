package gitlab

import (
	"strconv"
	"strings"
	"time"

	"github.com/acltabontabon/katha/internal/source"
)

// userFullResp is GET /api/v4/user (subset used by Katha).
type userFullResp struct {
	ID          int    `json:"id"`
	Username    string `json:"username"`
	Name        string `json:"name"`
	Email       string `json:"email"`
	PublicEmail string `json:"public_email"`
	AvatarURL   string `json:"avatar_url"`
	WebURL      string `json:"web_url"`
}

func gitLabCurrentUserFromAPI(u userFullResp) source.GitLabCurrentUser {
	return source.GitLabCurrentUser{
		ID:          u.ID,
		Username:    strings.TrimSpace(u.Username),
		Name:        strings.TrimSpace(u.Name),
		Email:       strings.TrimSpace(u.Email),
		PublicEmail: strings.TrimSpace(u.PublicEmail),
		WebURL:      strings.TrimSpace(u.WebURL),
	}
}

type projectResp struct {
	ID                int    `json:"id"`
	PathWithNamespace string `json:"path_with_namespace"`
	Path              string `json:"path"`
	Name              string `json:"name"`
	WebURL            string `json:"web_url"`
	DefaultBranch     string `json:"default_branch"`
	Archived          bool   `json:"archived"`
	LastActivityAt    string `json:"last_activity_at"`
}

type commitResp struct {
	ID             string `json:"id"`
	ShortID        string `json:"short_id"`
	Title          string `json:"title"`
	Message        string `json:"message"`
	AuthorName     string `json:"author_name"`
	AuthorEmail    string `json:"author_email"`
	CommitterEmail string `json:"committer_email"`
	AuthoredDate   string `json:"authored_date"`
	CommittedDate  string `json:"committed_date"`
	WebURL         string `json:"web_url"`
}

type authorRef struct {
	ID int `json:"id"`
}

type mrResp struct {
	IID       int       `json:"iid"`
	Title     string    `json:"title"`
	State     string    `json:"state"`
	CreatedAt string    `json:"created_at"`
	UpdatedAt string    `json:"updated_at"`
	MergedAt  string    `json:"merged_at"`
	WebURL    string    `json:"web_url"`
	Author    authorRef `json:"author"`
}

type issueResp struct {
	IID       int       `json:"iid"`
	Title     string    `json:"title"`
	State     string    `json:"state"`
	CreatedAt string    `json:"created_at"`
	UpdatedAt string    `json:"updated_at"`
	ClosedAt  string    `json:"closed_at"`
	WebURL    string    `json:"web_url"`
	Author    authorRef `json:"author"`
}

func parseGitLabTime(s string) time.Time {
	s = strings.TrimSpace(s)
	if s == "" {
		return time.Time{}
	}
	t, err := time.Parse(time.RFC3339, s)
	if err == nil {
		return t
	}
	t, err = time.Parse("2006-01-02T15:04:05.000Z07:00", s)
	if err == nil {
		return t
	}
	return time.Time{}
}

func firstLine(s string) string {
	s = strings.TrimSpace(s)
	if i := strings.IndexAny(s, "\r\n"); i >= 0 {
		return strings.TrimSpace(s[:i])
	}
	return s
}

func mapCommit(repoFull string, c commitResp) source.NormalizedCommit {
	msg := strings.TrimSpace(c.Message)
	if msg == "" {
		msg = strings.TrimSpace(c.Title)
	}
	title := strings.TrimSpace(c.Title)
	if title == "" {
		title = firstLine(msg)
	}
	at := parseGitLabTime(c.AuthoredDate)
	ct := parseGitLabTime(c.CommittedDate)
	if at.IsZero() {
		at = ct
	}
	return source.NormalizedCommit{
		Provider:       source.IDGitLab,
		RepoFullName:   repoFull,
		ID:             strings.TrimSpace(c.ID),
		ShortID:        strings.TrimSpace(c.ShortID),
		Message:        msg,
		Title:          title,
		AuthorName:     strings.TrimSpace(c.AuthorName),
		AuthorEmail:    strings.TrimSpace(c.AuthorEmail),
		CommitterEmail: strings.TrimSpace(c.CommitterEmail),
		AuthoredAt:     at,
		CommittedAt:    ct,
		WebURL:         strings.TrimSpace(c.WebURL),
	}
}

func mapMR(repoFull string, r mrResp) source.NormalizedPullRequest {
	var merged *time.Time
	if strings.TrimSpace(r.MergedAt) != "" {
		t := parseGitLabTime(r.MergedAt)
		merged = &t
	}
	return source.NormalizedPullRequest{
		Provider:     source.IDGitLab,
		RepoFullName: repoFull,
		ID:           strconv.Itoa(r.IID),
		Number:       r.IID,
		Title:        strings.TrimSpace(r.Title),
		State:        strings.TrimSpace(r.State),
		CreatedAt:    parseGitLabTime(r.CreatedAt),
		UpdatedAt:    parseGitLabTime(r.UpdatedAt),
		MergedAt:     merged,
		WebURL:       strings.TrimSpace(r.WebURL),
	}
}

func mapIssue(repoFull string, r issueResp) source.NormalizedIssue {
	var closed *time.Time
	if strings.TrimSpace(r.ClosedAt) != "" {
		t := parseGitLabTime(r.ClosedAt)
		closed = &t
	}
	return source.NormalizedIssue{
		Provider:     source.IDGitLab,
		RepoFullName: repoFull,
		ID:           strconv.Itoa(r.IID),
		Number:       r.IID,
		Title:        strings.TrimSpace(r.Title),
		State:        strings.TrimSpace(r.State),
		CreatedAt:    parseGitLabTime(r.CreatedAt),
		UpdatedAt:    parseGitLabTime(r.UpdatedAt),
		ClosedAt:     closed,
		WebURL:       strings.TrimSpace(r.WebURL),
	}
}
