package gitlab

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/acltabontabon/katha/internal/domain"
)

// gitlabEvent mirrors GitLab Events API payloads used for activity mapping.
// See https://docs.gitlab.com/ee/api/events.html
type gitlabEvent struct {
	ID          int    `json:"id"`
	ProjectID   int    `json:"project_id"`
	ActionName  string `json:"action_name"`
	TargetID    int    `json:"target_id"`
	TargetIID   int    `json:"target_iid"`
	TargetType  string `json:"target_type"`
	TargetTitle string `json:"target_title"`
	CreatedAt   string `json:"created_at"`
	AuthorID    int    `json:"author_id"`
	AuthorUser  string `json:"author_username"`
	PushData    *struct {
		CommitCount int    `json:"commit_count"`
		Action      string `json:"action"`
		RefType     string `json:"ref_type"`
		CommitFrom  string `json:"commit_from"`
		CommitTo    string `json:"commit_to"`
		Ref         string `json:"ref"`
		CommitTitle string `json:"commit_title"`
	} `json:"push_data"`
	Note *struct {
		NoteableType string `json:"noteable_type"`
		NoteableIID  int    `json:"noteable_iid"`
		Body         string `json:"body"`
	} `json:"note"`
}

// eventToRaw maps a GitLab event into domain.RawActivity using repo path and project web URL.
func eventToRaw(ev gitlabEvent, repoFull, projectWebURL string) (domain.RawActivity, bool) {
	ts := parseGitLabTime(ev.CreatedAt)
	if ts.IsZero() {
		return domain.RawActivity{}, false
	}
	action := strings.TrimSpace(strings.ToLower(ev.ActionName))
	targetType := strings.TrimSpace(ev.TargetType)
	displayRepo := strings.TrimSpace(ev.TargetTitle)
	if displayRepo == "" {
		displayRepo = repoFull
	}
	canonicalRepo := strings.TrimSpace(repoFull)

	meta := map[string]interface{}{
		"origin":         "gitlab_event",
		"gitlabEventId":  ev.ID,
		"action_name":    ev.ActionName,
		"target_type":    targetType,
		"target_title":   ev.TargetTitle,
		"project_id":     ev.ProjectID,
		"canonical_repo": canonicalRepo,
	}
	if ev.AuthorID != 0 {
		meta["author_id"] = ev.AuthorID
	}
	if ev.AuthorUser != "" {
		meta["author_username"] = ev.AuthorUser
	}

	base := strings.TrimRight(strings.TrimSpace(projectWebURL), "/")

	switch {
	case ev.PushData != nil && isPushLikeAction(action):
		title := strings.TrimSpace(ev.PushData.CommitTitle)
		if title == "" && ev.PushData.Ref != "" {
			title = fmt.Sprintf("Push to %s", ev.PushData.Ref)
		}
		if title == "" {
			title = "Push"
		}
		sha := strings.TrimSpace(ev.PushData.CommitTo)
		if sha == "" {
			sha = strconv.Itoa(ev.ID)
		}
		meta["pushSha"] = sha
		web := ""
		if sha != "" && base != "" {
			web = base + "/-/commit/" + sha
		} else if base != "" {
			web = base + "/-/commits"
		}
		return domain.RawActivity{
			ID:          fmt.Sprintf("gl-ev-push-%d-%d", ev.ProjectID, ev.ID),
			Source:      "gitlab",
			Type:        domain.ActivityCommit,
			Title:       title,
			Description: strings.TrimSpace(ev.ActionName),
			Repo:        displayRepo,
			URL:         web,
			Timestamp:   ts,
			Metadata:    meta,
			Tags:        []string{"gitlab"},
		}, true

	case targetType == "Project" && isPushLikeAction(action):
		title := strings.TrimSpace(ev.TargetTitle)
		if title == "" {
			title = "Project push activity"
		}
		sha := strconv.Itoa(ev.ID)
		meta["pushSha"] = sha
		web := ""
		if base != "" {
			web = base + "/-/commits"
		}
		return domain.RawActivity{
			ID:          fmt.Sprintf("gl-ev-project-push-%d-%d", ev.ProjectID, ev.ID),
			Source:      "gitlab",
			Type:        domain.ActivityCommit,
			Title:       title,
			Description: strings.TrimSpace(ev.ActionName),
			Repo:        displayRepo,
			URL:         web,
			Timestamp:   ts,
			Metadata:    meta,
			Tags:        []string{"gitlab"},
		}, true

	case targetType == "MergeRequest":
		title := strings.TrimSpace(ev.TargetTitle)
		if title == "" && ev.TargetIID > 0 {
			title = fmt.Sprintf("Merge request !%d", ev.TargetIID)
		}
		if title == "" {
			title = "Merge request activity"
		}
		if ev.TargetIID > 0 {
			meta["target_iid"] = ev.TargetIID
		}
		web := ""
		if base != "" && ev.TargetIID > 0 {
			web = fmt.Sprintf("%s/-/merge_requests/%d", base, ev.TargetIID)
		}
		return domain.RawActivity{
			ID:          fmt.Sprintf("gl-ev-mr-%s-%d-%d", repoFull, ev.TargetIID, ev.ID),
			Source:      "gitlab",
			Type:        domain.ActivityPR,
			Title:       title,
			Description: "Merge request activity: " + ev.ActionName,
			Repo:        displayRepo,
			URL:         web,
			Timestamp:   ts,
			Metadata:    meta,
			Tags:        []string{"gitlab"},
		}, true

	case targetType == "Issue" && ev.TargetIID > 0:
		title := strings.TrimSpace(ev.TargetTitle)
		if title == "" {
			title = fmt.Sprintf("Issue #%d", ev.TargetIID)
		}
		meta["target_iid"] = ev.TargetIID
		web := ""
		if base != "" {
			web = fmt.Sprintf("%s/-/issues/%d", base, ev.TargetIID)
		}
		return domain.RawActivity{
			ID:          fmt.Sprintf("gl-ev-issue-%s-%d-%d", repoFull, ev.TargetIID, ev.ID),
			Source:      "gitlab",
			Type:        domain.ActivityIssue,
			Title:       title,
			Description: "Issue activity: " + ev.ActionName,
			Repo:        displayRepo,
			URL:         web,
			Timestamp:   ts,
			Metadata:    meta,
			Tags:        []string{"gitlab"},
		}, true

	case targetType == "Note" && ev.Note != nil:
		nt := strings.TrimSpace(ev.Note.NoteableType)
		iid := ev.Note.NoteableIID
		if iid == 0 {
			iid = ev.TargetIID
		}
		body := firstLine(ev.Note.Body)
		if body == "" {
			body = "Comment"
		}
		switch nt {
		case "MergeRequest":
			title := fmt.Sprintf("Comment on MR !%d", iid)
			if iid == 0 {
				title = "Comment on merge request"
			}
			if iid > 0 {
				meta["target_iid"] = iid
			}
			web := ""
			if base != "" && iid > 0 {
				web = fmt.Sprintf("%s/-/merge_requests/%d", base, iid)
			}
			meta["note_preview"] = truncateRunes(body, 120)
			return domain.RawActivity{
				ID:          fmt.Sprintf("gl-ev-note-mr-%s-%d-%d", repoFull, iid, ev.ID),
				Source:      "gitlab",
				Type:        domain.ActivityPR,
				Title:       title,
				Description: body,
				Repo:        displayRepo,
				URL:         web,
				Timestamp:   ts,
				Metadata:    meta,
				Tags:        []string{"gitlab"},
			}, true
		case "Issue":
			title := fmt.Sprintf("Comment on issue #%d", iid)
			if iid == 0 {
				title = "Comment on issue"
			}
			if iid > 0 {
				meta["target_iid"] = iid
			}
			web := ""
			if base != "" && iid > 0 {
				web = fmt.Sprintf("%s/-/issues/%d", base, iid)
			}
			meta["note_preview"] = truncateRunes(body, 120)
			return domain.RawActivity{
				ID:          fmt.Sprintf("gl-ev-note-issue-%s-%d-%d", repoFull, iid, ev.ID),
				Source:      "gitlab",
				Type:        domain.ActivityIssue,
				Title:       title,
				Description: body,
				Repo:        displayRepo,
				URL:         web,
				Timestamp:   ts,
				Metadata:    meta,
				Tags:        []string{"gitlab"},
			}, true
		}
	}

	title := strings.TrimSpace(ev.TargetTitle)
	if title == "" {
		title = strings.TrimSpace(ev.ActionName)
	}
	if title == "" {
		title = "Project activity"
	}
	meta["fallback"] = true
	return domain.RawActivity{
		ID:          fmt.Sprintf("gl-ev-%d-%d", ev.ProjectID, ev.ID),
		Source:      "gitlab",
		Type:        domain.ActivityFeature,
		Title:       title,
		Description: ev.ActionName,
		Repo:        displayRepo,
		URL:         base,
		Timestamp:   ts,
		Metadata:    meta,
		Tags:        []string{"gitlab"},
	}, true
}

func isPushLikeAction(action string) bool {
	action = strings.TrimSpace(strings.ToLower(action))
	if action == "" {
		return false
	}
	return action == "pushed" || action == "pushed new" || strings.Contains(action, "push")
}

func truncateRunes(s string, max int) string {
	s = strings.TrimSpace(s)
	if max <= 0 || len(s) <= max {
		return s
	}
	r := []rune(s)
	if len(r) <= max {
		return s
	}
	return string(r[:max]) + "…"
}

func eventInTimeRange(ev gitlabEvent, start, end time.Time) bool {
	ts := parseGitLabTime(ev.CreatedAt)
	if ts.IsZero() {
		return false
	}
	return !ts.Before(start) && !ts.After(end)
}

func mrInTimeRange(m mrResp, start, end time.Time) bool {
	u := parseGitLabTime(m.UpdatedAt)
	if !u.IsZero() && !u.Before(start) && !u.After(end) {
		return true
	}
	if strings.TrimSpace(m.MergedAt) != "" {
		mt := parseGitLabTime(m.MergedAt)
		if !mt.IsZero() && !mt.Before(start) && !mt.After(end) {
			return true
		}
	}
	c := parseGitLabTime(m.CreatedAt)
	return !c.IsZero() && !c.Before(start) && !c.After(end)
}

func issueInTimeRange(iss issueResp, start, end time.Time) bool {
	u := parseGitLabTime(iss.UpdatedAt)
	if !u.IsZero() && !u.Before(start) && !u.After(end) {
		return true
	}
	if strings.TrimSpace(iss.ClosedAt) != "" {
		ct := parseGitLabTime(iss.ClosedAt)
		if !ct.IsZero() && !ct.Before(start) && !ct.After(end) {
			return true
		}
	}
	c := parseGitLabTime(iss.CreatedAt)
	return !c.IsZero() && !c.Before(start) && !c.After(end)
}

func commitInTimeRange(c commitResp, start, end time.Time) bool {
	at := parseGitLabTime(c.AuthoredDate)
	if at.IsZero() {
		at = parseGitLabTime(c.CommittedDate)
	}
	if at.IsZero() {
		return false
	}
	return !at.Before(start) && !at.After(end)
}
