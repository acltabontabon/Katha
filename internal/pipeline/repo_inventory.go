package pipeline

import (
	"encoding/json"
	"fmt"
	"regexp"
	"sort"
	"strings"

	"Katha/internal/domain"
)

// Repo inventory roles (deterministic).
const (
	RepoRolePrimary    = "primary"
	RepoRoleSupporting = "supporting"
	RepoRoleMinor      = "minor"
)

// Katha story types (deterministic; Stage 2 must echo; Stage 3 branches).
const (
	StoryTypeShortNote        = "short_note"
	StoryTypeFocusedChapter   = "focused_chapter"
	StoryTypeMultiRepoChapter = "multi_repo_chapter"
)

// RepoInventoryEntry is deterministic evidence for one repository in the selected range.
type RepoInventoryEntry struct {
	RepoName           string   `json:"repoName"`
	CommitCount        int      `json:"commitCount"`
	PullRequestCount   int      `json:"pullRequestCount"`
	IssueCount         int      `json:"issueCount"`
	TotalActivityCount int      `json:"totalActivityCount"`
	DateRangeTouched   string   `json:"dateRangeTouched"`
	TopCommitMessages  []string `json:"topCommitMessages"`
	ChangedComponents  []string `json:"changedComponents,omitempty"`
	DetectedThemes     []string `json:"detectedThemes"`
	StrongestSignals   []string `json:"strongestSignals"`
	ActivityScore      int      `json:"activityScore"`
	Role               string   `json:"role"`
}

// RepoAccountedFor is merged into Stage 2 output so every active repo is tracked.
type RepoAccountedFor struct {
	Repo             string `json:"repo"`
	Role             string `json:"role"`
	MustMention      bool   `json:"mustMention"`
	SuggestedMention string `json:"suggestedMention"`
}

var conventionalScopeRE = regexp.MustCompile(`(?i)^(?:feat|fix|refactor|perf|docs|test|chore|build|ci)\(([^)]+)\)\s*:`)

// ComputeDeterministicStoryType picks narrative shape from counts only (not model).
func ComputeDeterministicStoryType(selectedCommits, activityTotal, uniqueRepoCount int) string {
	if selectedCommits <= 2 || activityTotal <= 2 {
		return StoryTypeShortNote
	}
	if uniqueRepoCount == 1 && selectedCommits <= 3 {
		return StoryTypeShortNote
	}
	if uniqueRepoCount == 1 && selectedCommits >= 4 {
		return StoryTypeFocusedChapter
	}
	if uniqueRepoCount > 1 {
		return StoryTypeMultiRepoChapter
	}
	if uniqueRepoCount <= 1 {
		return StoryTypeFocusedChapter
	}
	return StoryTypeMultiRepoChapter
}

// BuildRepoInventory ranks repos, scores activity, and assigns roles.
func BuildRepoInventory(evidence []repoEvidence) []RepoInventoryEntry {
	if len(evidence) == 0 {
		return nil
	}
	out := make([]RepoInventoryEntry, 0, len(evidence))
	for _, e := range evidence {
		entry := buildOneInventoryEntry(e)
		out = append(out, entry)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].ActivityScore != out[j].ActivityScore {
			return out[i].ActivityScore > out[j].ActivityScore
		}
		if out[i].PullRequestCount != out[j].PullRequestCount {
			return out[i].PullRequestCount > out[j].PullRequestCount
		}
		return out[i].RepoName < out[j].RepoName
	})
	if len(out) == 0 {
		return out
	}
	assignRepoRoles(out)
	return out
}

// MergeRepoInventoryHints overlays provider-normalized themes/scores when present (hybrid GitLab/GitHub).
func MergeRepoInventoryHints(inv []RepoInventoryEntry, hints []domain.RepoInventoryHint) []RepoInventoryEntry {
	if len(inv) == 0 || len(hints) == 0 {
		return inv
	}
	by := make(map[string]domain.RepoInventoryHint, len(hints))
	for _, h := range hints {
		if strings.TrimSpace(h.RepoFullName) != "" {
			by[h.RepoFullName] = h
		}
	}
	for i := range inv {
		h, ok := by[inv[i].RepoName]
		if !ok {
			continue
		}
		if len(h.DetectedThemes) > 0 {
			inv[i].DetectedThemes = append([]string(nil), h.DetectedThemes...)
		}
		if len(h.StrongestSignals) > 0 {
			inv[i].StrongestSignals = append([]string(nil), h.StrongestSignals...)
		}
		if h.ActivityScore > inv[i].ActivityScore {
			inv[i].ActivityScore = h.ActivityScore
		}
	}
	sort.Slice(inv, func(i, j int) bool {
		if inv[i].ActivityScore != inv[j].ActivityScore {
			return inv[i].ActivityScore > inv[j].ActivityScore
		}
		if inv[i].PullRequestCount != inv[j].PullRequestCount {
			return inv[i].PullRequestCount > inv[j].PullRequestCount
		}
		return inv[i].RepoName < inv[j].RepoName
	})
	assignRepoRoles(inv)
	return inv
}

func assignRepoRoles(out []RepoInventoryEntry) {
	if len(out) == 0 {
		return
	}
	primaryScore := out[0].ActivityScore
	for i := range out {
		switch {
		case i == 0:
			out[i].Role = RepoRolePrimary
		case classifyMinor(&out[i], primaryScore):
			out[i].Role = RepoRoleMinor
		default:
			out[i].Role = RepoRoleSupporting
		}
	}
}

func classifyMinor(e *RepoInventoryEntry, primaryScore int) bool {
	if primaryScore <= 0 {
		primaryScore = 1
	}
	threshold := primaryScore / 4
	if threshold < 2 {
		threshold = 2
	}
	lowSignal := e.CommitCount <= 1 && e.PullRequestCount == 0 && e.IssueCount == 0
	if lowSignal && e.TotalActivityCount <= 3 {
		return true
	}
	if e.ActivityScore <= threshold && e.TotalActivityCount <= 2 {
		return true
	}
	if e.TotalActivityCount == 1 && e.ActivityScore < primaryScore {
		return true
	}
	return false
}

func buildOneInventoryEntry(e repoEvidence) RepoInventoryEntry {
	repo := strings.TrimSpace(e.Repo)
	cc := len(e.CommitMessages)
	pc := len(e.PRTitles)
	ic := len(e.IssueTitles)
	themes := inferThemesFromEvidence(e)
	components := extractChangedComponents(e.CommitMessages)
	uniqueThemes := len(themes)
	changedN := len(components)
	score := cc*1 + pc*3 + ic*2 + uniqueThemes*1 + changedN*1

	topMsgs := append([]string(nil), e.CommitMessages...)
	if len(topMsgs) > 5 {
		topMsgs = topMsgs[:5]
	}
	signals := buildStrongestSignals(cc, pc, ic, e)

	return RepoInventoryEntry{
		RepoName:           repo,
		CommitCount:        cc,
		PullRequestCount:   pc,
		IssueCount:         ic,
		TotalActivityCount: e.ActivityCount,
		DateRangeTouched:   strings.TrimSpace(e.DateRange),
		TopCommitMessages:  topMsgs,
		ChangedComponents:  components,
		DetectedThemes:     themes,
		StrongestSignals:   signals,
		ActivityScore:      score,
	}
}

func inferThemesFromEvidence(e repoEvidence) []string {
	seen := map[string]struct{}{}
	var out []string
	add := func(s string) {
		s = strings.TrimSpace(strings.ToLower(s))
		if s == "" || len(s) > 48 {
			return
		}
		if _, ok := seen[s]; ok {
			return
		}
		seen[s] = struct{}{}
		out = append(out, strings.TrimSpace(s))
	}
	for _, t := range e.InferredThemes {
		add(t)
	}
	for _, msg := range e.CommitMessages {
		l := strings.ToLower(msg)
		switch {
		case strings.HasPrefix(l, "feat"):
			add("features")
		case strings.HasPrefix(l, "fix"):
			add("fixes")
		case strings.HasPrefix(l, "refactor"):
			add("refactors")
		case strings.HasPrefix(l, "test"):
			add("tests")
		case strings.HasPrefix(l, "docs"):
			add("documentation")
		case strings.HasPrefix(l, "chore"):
			add("maintenance")
		default:
			if strings.Contains(l, "bump") || strings.Contains(l, "dependabot") {
				add("maintenance")
			}
		}
	}
	for _, t := range e.PRTitles {
		add(themeFromTitle(t))
	}
	for _, t := range e.IssueTitles {
		add(themeFromTitle(t))
	}
	if len(out) > 8 {
		out = out[:8]
	}
	return out
}

func themeFromTitle(t string) string {
	t = strings.TrimSpace(t)
	if t == "" {
		return ""
	}
	if len(t) > 40 {
		t = t[:40]
	}
	n := min(len(t), 32)
	return "work: " + strings.ToLower(t[:n])
}

func extractChangedComponents(commits []string) []string {
	seen := map[string]struct{}{}
	var out []string
	for _, msg := range commits {
		m := conventionalScopeRE.FindStringSubmatch(msg)
		if len(m) < 2 {
			continue
		}
		sc := strings.TrimSpace(m[1])
		if sc == "" {
			continue
		}
		key := strings.ToLower(sc)
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}
		out = append(out, sc)
		if len(out) >= 12 {
			break
		}
	}
	return out
}

func buildStrongestSignals(commits, prs, issues int, e repoEvidence) []string {
	var s []string
	if prs > 0 {
		s = append(s, pluralN(prs, "pull request", "pull requests"))
	}
	if issues > 0 {
		s = append(s, pluralN(issues, "issue", "issues"))
	}
	if commits > 0 {
		s = append(s, pluralN(commits, "curated commit", "curated commits"))
	}
	if len(e.PRTitles) > 0 {
		s = append(s, truncateSig(e.PRTitles[0]))
	}
	if len(s) > 4 {
		s = s[:4]
	}
	return s
}

func pluralN(n int, a, b string) string {
	if n == 1 {
		return "1 " + a
	}
	return fmt.Sprintf("%d %s", n, b)
}

func truncateSig(s string) string {
	s = strings.TrimSpace(s)
	if len(s) > 64 {
		return s[:61] + "…"
	}
	return s
}

// suggestedMentionForRepo builds a one-line deterministic cue for Stage 2/3.
func suggestedMentionForRepo(e RepoInventoryEntry) string {
	if len(e.TopCommitMessages) > 0 {
		return truncateSig(e.RepoName + ": " + e.TopCommitMessages[0])
	}
	if e.PullRequestCount > 0 {
		return fmt.Sprintf("%s: %d pull request(s) in range", e.RepoName, e.PullRequestCount)
	}
	if e.IssueCount > 0 {
		return fmt.Sprintf("%s: %d issue(s) in range", e.RepoName, e.IssueCount)
	}
	return fmt.Sprintf("%s: %d activity item(s)", e.RepoName, e.TotalActivityCount)
}

// mergeAllReposAccountedFor ensures every inventory repo appears in the synthesis plan.
func mergeAllReposAccountedFor(inv []RepoInventoryEntry, existing []RepoAccountedFor) []RepoAccountedFor {
	byRepo := map[string]RepoAccountedFor{}
	for _, x := range existing {
		r := strings.TrimSpace(x.Repo)
		if r == "" {
			continue
		}
		byRepo[strings.ToLower(r)] = x
	}
	out := make([]RepoAccountedFor, 0, len(inv))
	for _, e := range inv {
		key := strings.ToLower(e.RepoName)
		if prev, ok := byRepo[key]; ok && strings.TrimSpace(prev.SuggestedMention) != "" {
			out = append(out, RepoAccountedFor{
				Repo:             e.RepoName,
				Role:             firstNonEmptyStr(prev.Role, e.Role),
				MustMention:      true,
				SuggestedMention: strings.TrimSpace(prev.SuggestedMention),
			})
			continue
		}
		out = append(out, RepoAccountedFor{
			Repo:             e.RepoName,
			Role:             e.Role,
			MustMention:      true,
			SuggestedMention: suggestedMentionForRepo(e),
		})
	}
	return out
}

func firstNonEmptyStr(a, b string) string {
	if strings.TrimSpace(a) != "" {
		return a
	}
	return b
}

// RepoInventoryJSONForPrompt returns compact JSON for model prompts.
func RepoInventoryJSONForPrompt(inv []RepoInventoryEntry, maxRunes int) string {
	if len(inv) == 0 {
		return "[]"
	}
	trim := inv
	if len(trim) > 12 {
		trim = trim[:12]
	}
	b, err := json.Marshal(trim)
	if err != nil {
		return "[]"
	}
	s := string(b)
	if maxRunes > 0 && len([]rune(s)) > maxRunes {
		return string(truncateRunes(s, maxRunes)) + "…"
	}
	return s
}

// RepoNamesFromInventory returns repo names in inventory order.
func RepoNamesFromInventory(inv []RepoInventoryEntry) []string {
	out := make([]string, 0, len(inv))
	for _, e := range inv {
		if strings.TrimSpace(e.RepoName) != "" {
			out = append(out, e.RepoName)
		}
	}
	return out
}
