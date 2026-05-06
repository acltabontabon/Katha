package gitlab

import (
	"fmt"
	"strings"

	"github.com/acltabontabon/katha/internal/domain"
	"github.com/acltabontabon/katha/internal/source"
)

func intFromMeta(m map[string]interface{}, key string) (int, bool) {
	if m == nil {
		return 0, false
	}
	v, ok := m[key]
	if !ok {
		return 0, false
	}
	switch x := v.(type) {
	case int:
		return x, true
	case int64:
		return int(x), true
	case float64:
		return int(x), true
	default:
		return 0, false
	}
}

// dedupeGitLabExtras drops event-derived rows that duplicate normalized REST rows or repeat the same GitLab event id.
func dedupeGitLabExtras(out *source.NormalizedActivityResult, candidates []domain.RawActivity) []domain.RawActivity {
	if out == nil || len(candidates) == 0 {
		return nil
	}
	normalizedKeys := map[string]struct{}{}
	for _, c := range out.Commits {
		normalizedKeys[c.RepoFullName+"|sha|"+strings.TrimSpace(c.ID)] = struct{}{}
	}
	for _, pr := range out.PullRequests {
		normalizedKeys[fmt.Sprintf("%s|pr|%d", pr.RepoFullName, pr.Number)] = struct{}{}
	}
	for _, iss := range out.Issues {
		normalizedKeys[fmt.Sprintf("%s|iss|%d", iss.RepoFullName, iss.Number)] = struct{}{}
	}
	seenEventIDs := map[int]struct{}{}
	var outList []domain.RawActivity
	for _, r := range candidates {
		eid, hasEid := intFromMeta(r.Metadata, "gitlabEventId")
		if hasEid && eid != 0 {
			if _, dup := seenEventIDs[eid]; dup {
				continue
			}
			seenEventIDs[eid] = struct{}{}
		}
		switch r.Type {
		case domain.ActivityCommit:
			if sha, ok := r.Metadata["pushSha"].(string); ok && strings.TrimSpace(sha) != "" {
				key := canonicalRepoForRaw(r) + "|sha|" + strings.TrimSpace(sha)
				if _, clash := normalizedKeys[key]; clash {
					continue
				}
			}
		case domain.ActivityPR:
			if n, ok := intFromMeta(r.Metadata, "target_iid"); ok && n > 0 {
				key := fmt.Sprintf("%s|pr|%d", canonicalRepoForRaw(r), n)
				if _, clash := normalizedKeys[key]; clash {
					continue
				}
			}
		case domain.ActivityIssue:
			if n, ok := intFromMeta(r.Metadata, "target_iid"); ok && n > 0 {
				key := fmt.Sprintf("%s|iss|%d", canonicalRepoForRaw(r), n)
				if _, clash := normalizedKeys[key]; clash {
					continue
				}
			}
		}
		outList = append(outList, r)
	}
	return outList
}

func canonicalRepoForRaw(r domain.RawActivity) string {
	if v, ok := r.Metadata["canonical_repo"].(string); ok {
		v = strings.TrimSpace(v)
		if v != "" {
			return v
		}
	}
	return strings.TrimSpace(r.Repo)
}
