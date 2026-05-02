package source

import (
	"fmt"
	"strings"
	"time"

	"github.com/acltabontabon/katha/internal/domain"
)

// Provider IDs supported by Katha.
const (
	IDGitHub = "github"
	IDGitLab = "gitlab"
)

// GitLabScope selects how projects are discovered for GitLab.
type GitLabScope string

const (
	GitLabScopeUser     GitLabScope = "user"
	GitLabScopeGroup    GitLabScope = "group"
	GitLabScopeProjects GitLabScope = "projects"
)

// Config holds provider-specific options plus secrets loaded by the app layer.
// Token is the GitHub PAT or GitLab token (never persisted in SQLite).
type Config struct {
	Provider string
	Token    string

	// GitLab-only fields (ignored for github).
	GitLab GitLabConfig
}

// GitLabConfig controls discovery and optional MR/issue imports.
type GitLabConfig struct {
	BaseURL                 string
	Token                   string
	Scope                   GitLabScope
	GroupPath               string
	ProjectPaths            []string
	IncludePersonalProjects bool
	IncludeArchived         bool
	IncludeMergeRequests    bool
	IncludeIssues           bool
	// CommitEmailAliases are extra emails (one per line when parsed) used only to match Git commit authorship.
	CommitEmailAliases []string
}

// GitLabCurrentUser is the authenticated user from GET /api/v4/user (used for MR/issue ownership).
type GitLabCurrentUser struct {
	ID          int
	Username    string
	Name        string
	Email       string
	PublicEmail string
	WebURL      string
}

// GitLabOwnershipDiagnostics compares fetched vs identity-filtered GitLab activity (for evidence/details).
type GitLabOwnershipDiagnostics struct {
	FetchedCommits               int
	IncludedCommits              int
	ExcludedCommitsNotMine       int
	ExcludedCommitsUnknownAuthor int
	FetchedMRs                   int
	IncludedMRs                  int
	ExcludedMRsNotMine           int
	FetchedIssues                int
	IncludedIssues               int
	ExcludedIssuesNotMine        int
	FetchedRepos                 int // projects scanned
	IncludedRepos                int // repos with at least one included item
	ExcludedEventsNotMine        int
}

// ActivityQuery is the date range for fetching activity.
type ActivityQuery struct {
	RangeStart time.Time
	RangeEnd   time.Time
}

// ConnectionStatus is returned by TestConnection (non-secret metadata).
type ConnectionStatus struct {
	OK              bool
	Message         string
	Username        string
	AvatarURL       string
	AccessibleCount int    // repos or projects discovered in probe
	Details         string // developer-facing only
}

// ActivityCounts summarizes normalized entities.
type ActivityCounts struct {
	Commits      int
	PullRequests int
	Issues       int
	Repositories int
}

// NormalizedActivityResult is the canonical provider output before flattening to RawActivity.
type NormalizedActivityResult struct {
	Provider     string
	Host         string
	RangeStart   time.Time
	RangeEnd     time.Time
	Repositories []NormalizedRepositoryActivity
	Commits      []NormalizedCommit
	PullRequests []NormalizedPullRequest
	Issues       []NormalizedIssue
	// ExtraRaw is provider-specific activity not modeled as commit/PR/issue (e.g. GitLab Events API).
	ExtraRaw []domain.RawActivity
	Counts   ActivityCounts
	// PartialFailures mirrors GitHub skipped repos (project path / repo name + reason).
	PartialFailures []PartialFailure
	// GitLabOwnership is set by the GitLab provider after filtering to the authenticated user only.
	GitLabOwnership *GitLabOwnershipDiagnostics
}

// PartialFailure records a repo/project that could not be read.
type PartialFailure struct {
	Resource string
	Reason   string
}

// NormalizedRepositoryActivity is per-repo rollup for hybrid repo_inventory hints.
type NormalizedRepositoryActivity struct {
	Name             string
	FullName         string
	WebURL           string
	DefaultBranch    string
	CommitCount      int
	PullRequestCount int
	IssueCount       int
	ActivityScore    int
	DetectedThemes   []string
	StrongestSignals []string
}

// NormalizedCommit maps both GitHub commits and GitLab commits.
type NormalizedCommit struct {
	Provider       string
	RepoFullName   string
	ID             string
	ShortID        string
	Message        string
	Title          string
	AuthorName     string
	AuthorEmail    string
	CommitterEmail string // optional; used for GitLab commit ownership when present
	AuthoredAt     time.Time
	CommittedAt    time.Time
	WebURL         string
	ChangedFiles   []string
}

// NormalizedPullRequest maps GitHub PRs and GitLab merge requests.
type NormalizedPullRequest struct {
	Provider     string
	RepoFullName string
	ID           string
	Number       int
	Title        string
	State        string
	CreatedAt    time.Time
	UpdatedAt    time.Time
	MergedAt     *time.Time
	WebURL       string
}

// NormalizedIssue maps GitHub issues and GitLab issues.
type NormalizedIssue struct {
	Provider     string
	RepoFullName string
	ID           string
	Number       int
	Title        string
	State        string
	CreatedAt    time.Time
	UpdatedAt    time.Time
	ClosedAt     *time.Time
	WebURL       string
}

// ToRawActivities flattens normalized entities into the legacy pipeline shape.
func (n *NormalizedActivityResult) ToRawActivities() []domain.RawActivity {
	if n == nil {
		return nil
	}
	src := strings.TrimSpace(n.Provider)
	if src == "" {
		src = IDGitHub
	}
	out := make([]domain.RawActivity, 0, len(n.Commits)+len(n.PullRequests)+len(n.Issues)+len(n.ExtraRaw))

	for _, c := range n.Commits {
		title := strings.TrimSpace(c.Title)
		if title == "" {
			title = firstLine(c.Message)
		}
		ts := c.AuthoredAt
		if ts.IsZero() {
			ts = c.CommittedAt
		}
		meta := map[string]interface{}{
			"sha":         c.ShortID,
			"fullSha":     c.ID,
			"origin":      "normalized_commit",
			"author":      c.AuthorName,
			"authorEmail": c.AuthorEmail,
		}
		out = append(out, domain.RawActivity{
			ID:          fmt.Sprintf("commit-%s-%s", c.RepoFullName, c.ID),
			Source:      src,
			Type:        domain.ActivityCommit,
			Title:       title,
			Description: "Authored commit.",
			Repo:        c.RepoFullName,
			URL:         c.WebURL,
			Timestamp:   ts,
			Metadata:    meta,
			Tags:        []string{src},
		})
	}

	for _, pr := range n.PullRequests {
		desc := "Opened or updated a pull request."
		if src == IDGitLab {
			desc = "Opened or updated a merge request."
		}
		meta := map[string]interface{}{
			"number": pr.Number,
			"state":  pr.State,
			"origin": "normalized_pr",
		}
		out = append(out, domain.RawActivity{
			ID:          fmt.Sprintf("pr-%s-%d", pr.RepoFullName, pr.Number),
			Source:      src,
			Type:        domain.ActivityPR,
			Title:       pr.Title,
			Description: desc,
			Repo:        pr.RepoFullName,
			URL:         pr.WebURL,
			Timestamp:   pr.UpdatedAt,
			Metadata:    meta,
			Tags:        []string{src},
		})
	}

	for _, iss := range n.Issues {
		out = append(out, domain.RawActivity{
			ID:          fmt.Sprintf("issue-%s-%d", iss.RepoFullName, iss.Number),
			Source:      src,
			Type:        domain.ActivityIssue,
			Title:       iss.Title,
			Description: "Opened or updated an issue.",
			Repo:        iss.RepoFullName,
			URL:         iss.WebURL,
			Timestamp:   iss.UpdatedAt,
			Metadata: map[string]interface{}{
				"number": iss.Number,
				"state":  iss.State,
				"origin": "normalized_issue",
			},
			Tags: []string{src},
		})
	}

	out = append(out, n.ExtraRaw...)

	return out
}

func firstLine(s string) string {
	s = strings.TrimSpace(s)
	if i := strings.IndexAny(s, "\r\n"); i >= 0 {
		return strings.TrimSpace(s[:i])
	}
	return s
}
