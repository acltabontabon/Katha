package gitlab

import (
	"testing"
	"time"

	"github.com/acltabontabon/katha/internal/domain"
	"github.com/acltabontabon/katha/internal/source"
)

func TestEventToRaw_pushUsesCommitTitleActionAndTargetTitleRepo(t *testing.T) {
	t.Parallel()

	ev := gitlabEvent{
		ID:          11,
		ProjectID:   22,
		ActionName:  "pushed new",
		TargetTitle: "CPL Recon",
		CreatedAt:   "2026-04-29T13:53:31.527Z",
		PushData: &struct {
			CommitCount int    `json:"commit_count"`
			Action      string `json:"action"`
			RefType     string `json:"ref_type"`
			CommitFrom  string `json:"commit_from"`
			CommitTo    string `json:"commit_to"`
			Ref         string `json:"ref"`
			CommitTitle string `json:"commit_title"`
		}{
			CommitTo:    "abc123",
			CommitTitle: "LCI-00000 LMS x CMS Installment Authhold: exclude failed transactions",
		},
	}

	raw, ok := eventToRaw(ev, "group/project", "https://gitlab.local/group/project")
	if !ok {
		t.Fatal("expected event mapped")
	}
	if raw.Type != domain.ActivityCommit {
		t.Fatalf("type=%v", raw.Type)
	}
	if raw.Title != ev.PushData.CommitTitle {
		t.Fatalf("title=%q", raw.Title)
	}
	if raw.Description != ev.ActionName {
		t.Fatalf("description=%q", raw.Description)
	}
	if raw.Repo != ev.TargetTitle {
		t.Fatalf("repo=%q", raw.Repo)
	}
	if got, _ := raw.Metadata["target_title"].(string); got != ev.TargetTitle {
		t.Fatalf("target_title metadata=%q", got)
	}
	if got, _ := raw.Metadata["canonical_repo"].(string); got != "group/project" {
		t.Fatalf("canonical_repo=%q", got)
	}
}

func TestEventToRaw_projectTargetPushLikeBecomesCommit(t *testing.T) {
	t.Parallel()

	ev := gitlabEvent{
		ID:          101,
		ProjectID:   9,
		ActionName:  "pushed",
		TargetType:  "Project",
		TargetTitle: "CPL Recon",
		CreatedAt:   "2026-04-29T13:53:31.527Z",
	}

	raw, ok := eventToRaw(ev, "group/project", "https://gitlab.local/group/project")
	if !ok {
		t.Fatal("expected event mapped")
	}
	if raw.Type != domain.ActivityCommit {
		t.Fatalf("type=%v", raw.Type)
	}
	if raw.Repo != ev.TargetTitle {
		t.Fatalf("repo=%q", raw.Repo)
	}
	if raw.Description != ev.ActionName {
		t.Fatalf("description=%q", raw.Description)
	}
}

func TestEventToRaw_mergeRequestBestEffortWithoutIID(t *testing.T) {
	t.Parallel()

	ev := gitlabEvent{
		ID:         77,
		ProjectID:  9,
		ActionName: "updated",
		TargetType: "MergeRequest",
		CreatedAt:  "2026-04-29T13:53:31.527Z",
	}

	raw, ok := eventToRaw(ev, "group/project", "https://gitlab.local/group/project")
	if !ok {
		t.Fatal("expected event mapped")
	}
	if raw.Type != domain.ActivityPR {
		t.Fatalf("type=%v", raw.Type)
	}
	if raw.Title != "Merge request activity" {
		t.Fatalf("title=%q", raw.Title)
	}
	if raw.URL != "" {
		t.Fatalf("url=%q", raw.URL)
	}
}

func TestDedupeGitLabExtras_UsesCanonicalRepoMetadata(t *testing.T) {
	t.Parallel()

	out := &source.NormalizedActivityResult{
		Commits: []source.NormalizedCommit{{
			RepoFullName: "group/project",
			ID:           "abc123",
		}},
	}
	candidates := []domain.RawActivity{{
		ID:        "evt-1",
		Repo:      "CPL Recon",
		Type:      domain.ActivityCommit,
		Timestamp: time.Now(),
		Metadata: map[string]interface{}{
			"gitlabEventId":  999,
			"pushSha":        "abc123",
			"canonical_repo": "group/project",
		},
	}}

	got := dedupeGitLabExtras(out, candidates)
	if len(got) != 0 {
		t.Fatalf("expected duplicate commit event to be dropped, got %d", len(got))
	}
}
