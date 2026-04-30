package pipeline

import (
	"sort"
	"strings"
	"time"

	"Katha/internal/domain"
)

const (
	evidenceCommitCap = 15
)

type commitCandidate struct {
	message   string
	score     int
	timestamp time.Time
}

// repoEvidence is deterministic per-repo input for stage 1 (curated GitHub signals).
type repoEvidence struct {
	Repo            string   `json:"repo"`
	ActivityCount   int      `json:"activityCount"`
	CommitMessages  []string `json:"commitMessages"`
	PRTitles        []string `json:"prTitles"`
	IssueTitles     []string `json:"issueTitles"`
	DateRange       string   `json:"dateRange"`
	InferredThemes  []string `json:"inferredThemes"`
	CommitsIncluded int      `json:"commitsIncluded"`
	CommitsOmitted  int      `json:"commitsOmitted"`
}

func buildAllRepoEvidence(prepared preparedInput) []repoEvidence {
	out := make([]repoEvidence, 0, len(prepared.ActivitiesByRepo))
	for repo, acts := range prepared.ActivitiesByRepo {
		ev := buildRepoEvidenceForRepo(repo, acts)
		if ev.ActivityCount > 0 {
			out = append(out, ev)
		}
	}
	sort.Slice(out, func(i, j int) bool {
		return out[i].Repo < out[j].Repo
	})
	return out
}

func buildRepoEvidenceForRepo(repo string, acts []preparedActivity) repoEvidence {
	ev := repoEvidence{
		Repo:           repo,
		ActivityCount:  len(acts),
		InferredThemes: nil,
	}
	var prs, issues []string
	var commits []commitCandidate
	seenPR := map[string]struct{}{}
	seenIssue := map[string]struct{}{}

	var minT, maxT time.Time
	firstTS := true

	for _, a := range acts {
		ts, errParse := time.Parse(time.RFC3339, a.Timestamp)
		if errParse == nil {
			if firstTS {
				minT, maxT = ts, ts
				firstTS = false
			} else {
				if ts.Before(minT) {
					minT = ts
				}
				if ts.After(maxT) {
					maxT = ts
				}
			}
		}

		switch a.Type {
		case string(domain.ActivityCommit):
			clean := normalizeCommitMessage(a.Title)
			if clean == "" {
				continue
			}
			sc := scoreCommitMessage(clean)
			var commitTS time.Time
			if errParse == nil {
				commitTS = ts
			}
			commits = append(commits, commitCandidate{message: clean, score: sc, timestamp: commitTS})
		case string(domain.ActivityPR):
			t := strings.TrimSpace(a.Title)
			if t == "" {
				continue
			}
			if _, ok := seenPR[t]; ok {
				continue
			}
			seenPR[t] = struct{}{}
			prs = append(prs, t)
		case string(domain.ActivityIssue):
			t := strings.TrimSpace(a.Title)
			if t == "" {
				continue
			}
			if _, ok := seenIssue[t]; ok {
				continue
			}
			seenIssue[t] = struct{}{}
			issues = append(issues, t)
		}
	}

	// Deduplicate commits (prefer higher score, then newer).
	byMsg := map[string]commitCandidate{}
	for _, c := range commits {
		key := strings.ToLower(strings.TrimSpace(c.message))
		if key == "" {
			continue
		}
		if prev, ok := byMsg[key]; !ok || c.score > prev.score || (c.score == prev.score && c.timestamp.After(prev.timestamp)) {
			byMsg[key] = c
		}
	}
	deduped := make([]commitCandidate, 0, len(byMsg))
	for _, c := range byMsg {
		deduped = append(deduped, c)
	}
	sort.Slice(deduped, func(i, j int) bool {
		if deduped[i].score != deduped[j].score {
			return deduped[i].score > deduped[j].score
		}
		return deduped[i].timestamp.After(deduped[j].timestamp)
	})

	totalCand := len(deduped)
	msgs := make([]string, 0, min(totalCand, evidenceCommitCap))
	commitsOmitted := 0
	if totalCand > 0 {
		n := min(totalCand, evidenceCommitCap)
		selected := deduped[:n]
		for _, c := range selected {
			msgs = append(msgs, c.message)
		}
		commitsOmitted = totalCand - n
	}

	ev.CommitMessages = msgs
	ev.PRTitles = prs
	ev.IssueTitles = issues
	ev.CommitsIncluded = len(msgs)
	ev.CommitsOmitted = commitsOmitted

	if !minT.IsZero() && !maxT.IsZero() {
		ev.DateRange = minT.Format("2006-01-02") + " to " + maxT.Format("2006-01-02")
	} else {
		ev.DateRange = ""
	}
	return ev
}

func scoreCommitMessage(msg string) int {
	lower := strings.ToLower(strings.TrimSpace(msg))
	base := 45
	switch {
	case strings.HasPrefix(lower, "feat"):
		base = 100
	case strings.HasPrefix(lower, "fix"):
		base = 95
	case strings.HasPrefix(lower, "refactor"):
		base = 90
	case strings.HasPrefix(lower, "perf"):
		base = 88
	case strings.HasPrefix(lower, "docs"):
		base = 70
	case strings.HasPrefix(lower, "test"):
		base = 75
	case strings.HasPrefix(lower, "build:"), strings.HasPrefix(lower, "ci:"):
		base = 35
	case strings.Contains(lower, "bump") || strings.Contains(lower, "dependabot") ||
		strings.Contains(lower, "dependency") || strings.Contains(lower, "deps"):
		base = 25
	case strings.HasPrefix(lower, "chore"):
		base = 40
	case strings.Contains(lower, "format") || strings.Contains(lower, "lint") || strings.Contains(lower, "typo"):
		base = 20
	default:
		if len(lower) >= 40 {
			base = 55
		}
	}
	if strings.Contains(msg, "(") && strings.Contains(msg, ":") {
		base += 5
	}
	if strings.Contains(msg, "/") {
		base += 3
	}
	return base
}
