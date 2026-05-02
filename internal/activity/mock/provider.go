// Package mock provides a dev-only activity provider for Katha when no source is connected.
package mock

import (
	"context"
	"fmt"
	"hash/fnv"
	"math/rand"
	"sort"
	"strings"
	"time"

	"github.com/acltabontabon/katha/internal/domain"
)

// Provider synthesizes plausible raw activities for development and demos.
type Provider struct{}

func (m Provider) Fetch(_ context.Context, tr domain.TimeRange, opts domain.FetchOptions) ([]domain.RawActivity, error) {
	theme := opts.MockTheme
	if theme == "" {
		theme = domain.MockThemeBalanced
	}
	rng := rand.New(rand.NewSource(seedForRange(tr, theme)))
	repos := []string{"katha-app", "pragmata", "loan-service"}
	days := int(tr.To.Sub(tr.From).Hours()/24) + 1
	activities := make([]domain.RawActivity, 0, days*4)

	nextID := 1
	for day := 0; day < days; day++ {
		dayStart := tr.From.AddDate(0, 0, day)
		weekday := dayStart.Weekday()
		intensity := workloadForDay(rng, weekday)
		if intensity == 0 {
			continue
		}
		eventCount := intensity + rng.Intn(3)
		for i := 0; i < eventCount; i++ {
			repo := weightedRepo(rng, repos, theme)
			kind := weightedActivityType(rng, theme)
			activity := newActivity(rng, nextID, kind, repo, dayStart, tr, theme)
			activities = append(activities, activity)
			nextID++

			// Lifecycle follow-up events make history feel real.
			if kind == domain.ActivityPR && rng.Intn(100) < 55 {
				followAt := activity.Timestamp.Add(time.Duration(3+rng.Intn(18)) * time.Hour)
				if followAt.Before(tr.To) {
					activities = append(activities, newPRMergeActivity(rng, nextID, repo, followAt))
					nextID++
				}
			}
			if kind == domain.ActivityIssue && rng.Intn(100) < 45 {
				resolveAt := activity.Timestamp.Add(time.Duration(5+rng.Intn(36)) * time.Hour)
				if resolveAt.Before(tr.To) {
					activities = append(activities, newIssueResolveActivity(rng, nextID, repo, resolveAt))
					nextID++
				}
			}
		}
	}

	sort.Slice(activities, func(i, j int) bool {
		return activities[i].Timestamp.Before(activities[j].Timestamp)
	})
	return activities, nil
}

func seedForRange(tr domain.TimeRange, theme domain.MockTheme) int64 {
	h := fnv.New64a()
	_, _ = h.Write([]byte(tr.From.Format(time.RFC3339)))
	_, _ = h.Write([]byte(tr.To.Format(time.RFC3339)))
	_, _ = h.Write([]byte(theme))
	return int64(h.Sum64())
}

func workloadForDay(rng *rand.Rand, weekday time.Weekday) int {
	if weekday == time.Saturday || weekday == time.Sunday {
		if rng.Intn(100) < 60 {
			return 0
		}
		return 1
	}
	roll := rng.Intn(100)
	switch {
	case roll < 15:
		return 0
	case roll < 45:
		return 2
	case roll < 80:
		return 4
	default:
		return 6
	}
}

func weightedRepo(rng *rand.Rand, repos []string, theme domain.MockTheme) string {
	switch theme {
	case domain.MockThemeChaoticIncident:
		if rng.Intn(100) < 50 {
			return "loan-service"
		}
	case domain.MockThemeFeatureHeavy:
		if rng.Intn(100) < 50 {
			return "katha-app"
		}
	}
	return repos[rng.Intn(len(repos))]
}

func weightedActivityType(rng *rand.Rand, theme domain.MockTheme) domain.ActivityKind {
	roll := rng.Intn(100)
	switch theme {
	case domain.MockThemeFeatureHeavy:
		switch {
		case roll < 42:
			return domain.ActivityCommit
		case roll < 68:
			return domain.ActivityFeature
		case roll < 82:
			return domain.ActivityPR
		case roll < 90:
			return domain.ActivityIssue
		case roll < 96:
			return domain.ActivityRefactor
		default:
			return domain.ActivityBugFix
		}
	case domain.MockThemeBugFixing:
		switch {
		case roll < 33:
			return domain.ActivityBugFix
		case roll < 58:
			return domain.ActivityIssue
		case roll < 75:
			return domain.ActivityCommit
		case roll < 86:
			return domain.ActivityPR
		case roll < 95:
			return domain.ActivityRefactor
		default:
			return domain.ActivityFeature
		}
	case domain.MockThemeRefactorCleanup:
		switch {
		case roll < 36:
			return domain.ActivityRefactor
		case roll < 58:
			return domain.ActivityCommit
		case roll < 74:
			return domain.ActivityCommit
		case roll < 88:
			return domain.ActivityPR
		default:
			return domain.ActivityIssue
		}
	case domain.MockThemeChaoticIncident:
		switch {
		case roll < 35:
			return domain.ActivityBugFix
		case roll < 58:
			return domain.ActivityIssue
		case roll < 73:
			return domain.ActivityCommit
		case roll < 86:
			return domain.ActivityPR
		case roll < 94:
			return domain.ActivityRefactor
		default:
			return domain.ActivityFeature
		}
	default:
		switch {
		case roll < 40:
			return domain.ActivityCommit
		case roll < 58:
			return domain.ActivityPR
		case roll < 74:
			return domain.ActivityIssue
		case roll < 84:
			return domain.ActivityFeature
		case roll < 93:
			return domain.ActivityBugFix
		default:
			return domain.ActivityRefactor
		}
	}
}

func newActivity(rng *rand.Rand, id int, kind domain.ActivityKind, repo string, dayStart time.Time, tr domain.TimeRange, theme domain.MockTheme) domain.RawActivity {
	timestamp := dayStart.Add(time.Duration(9+rng.Intn(10))*time.Hour + time.Duration(rng.Intn(59))*time.Minute)
	if timestamp.After(tr.To) {
		timestamp = tr.To.Add(-time.Duration(rng.Intn(20)+5) * time.Minute)
	}
	title, desc, tags := messageForType(rng, kind, repo, theme)
	metadata := map[string]interface{}{
		"linesChanged": 45 + rng.Intn(420),
		"cycleTimeHrs": 1 + rng.Intn(36),
	}
	return domain.RawActivity{
		ID:          fmt.Sprintf("a-%04d", id),
		Source:      "mock",
		Type:        kind,
		Title:       title,
		Description: desc,
		Repo:        repo,
		URL:         fmt.Sprintf("https://mock.local/%s/%s/%d", repo, kind, id),
		Timestamp:   timestamp,
		Metadata:    metadata,
		Tags:        tags,
	}
}

func newPRMergeActivity(rng *rand.Rand, id int, repo string, at time.Time) domain.RawActivity {
	pr := 100 + rng.Intn(800)
	return domain.RawActivity{
		ID:          fmt.Sprintf("a-%04d", id),
		Source:      "mock",
		Type:        domain.ActivityPR,
		Title:       fmt.Sprintf("chore: merge PR #%d", pr),
		Description: "Merged after CI green and review feedback addressed.",
		Repo:        repo,
		URL:         fmt.Sprintf("https://mock.local/%s/pull/%d", repo, pr),
		Timestamp:   at,
		Metadata: map[string]interface{}{
			"prNumber":   pr,
			"prStatus":   "merged",
			"reviewers":  1 + rng.Intn(3),
			"checksPass": true,
		},
		Tags: []string{"delivery", "review"},
	}
}

func newIssueResolveActivity(rng *rand.Rand, id int, repo string, at time.Time) domain.RawActivity {
	issue := 1000 + rng.Intn(4000)
	return domain.RawActivity{
		ID:          fmt.Sprintf("a-%04d", id),
		Source:      "mock",
		Type:        domain.ActivityIssue,
		Title:       fmt.Sprintf("fix: resolve issue #%d", issue),
		Description: "Closed after reproducing, patching, and verifying with regression checks.",
		Repo:        repo,
		URL:         fmt.Sprintf("https://mock.local/%s/issues/%d", repo, issue),
		Timestamp:   at,
		Metadata: map[string]interface{}{
			"issueNumber": issue,
			"issueState":  "resolved",
			"severity":    []string{"low", "medium", "high"}[rng.Intn(3)],
		},
		Tags: []string{"stability", "quality"},
	}
}

func messageForType(rng *rand.Rand, kind domain.ActivityKind, repo string, theme domain.MockTheme) (string, string, []string) {
	featureTitles := []string{
		"feat: add weekly journal generation flow",
		"feat: support mock theme presets in generator",
		"feat: ship chapter-style summary cards",
	}
	fixTitles := []string{
		"fix: handle ollama connection timeout",
		"fix: prevent duplicate timeline entries on reload",
		"fix: patch edge-case in date range parsing",
	}
	refactorTitles := []string{
		"refactor: simplify activity normalization logic",
		"refactor: extract timeline builder into utility",
		"refactor: split provider options from app wiring",
	}
	choreTitles := []string{
		"chore: clean up unused configs",
		"chore: prune stale mock fixtures",
		"chore: align lint rules with project defaults",
	}
	docsTitles := []string{
		"docs: update README for Katha concept",
		"docs: add architecture note for mock pipeline",
	}
	prTitles := []string{
		"feat: open PR for chapter readability improvements",
		"fix: open PR for timeline stability patch",
		"refactor: open PR for provider cleanup",
	}
	issueTitles := []string{
		"fix: investigate flaky journal generation",
		"fix: track intermittent network timeout fallback",
		"fix: capture null narrative regression",
	}

	switch kind {
	case domain.ActivityFeature:
		return pick(rng, featureTitles), "Delivered a user-visible slice and validated behavior in local QA.", []string{"feature", "product"}
	case domain.ActivityBugFix:
		return pick(rng, fixTitles), "Root-caused production-like behavior and shipped an explicit fix with coverage.", []string{"stability", "quality"}
	case domain.ActivityRefactor:
		return pick(rng, refactorTitles), "Reduced complexity to speed up future changes and improve maintainability.", []string{"architecture", "cleanup"}
	case domain.ActivityPR:
		title := pick(rng, prTitles)
		pr := 100 + rng.Intn(800)
		return title, fmt.Sprintf("Opened PR #%d in %s and requested review.", pr, repo), []string{"review", "delivery"}
	case domain.ActivityIssue:
		return pick(rng, issueTitles), "Created issue with steps to reproduce, impact, and mitigation path.", []string{"tracking", "quality"}
	default:
		pool := append(append(append(append([]string{}, featureTitles...), fixTitles...), refactorTitles...), choreTitles...)
		pool = append(pool, docsTitles...)
		title := pick(rng, pool)
		tags := []string{"delivery", "momentum"}
		if strings.HasPrefix(title, "docs:") {
			tags = []string{"docs", "communication"}
		}
		if theme == domain.MockThemeChaoticIncident {
			tags = []string{"incident", "stability"}
		}
		return title, "Progressed core engineering work with iterative commits and context capture.", tags
	}
}

func pick(rng *rand.Rand, items []string) string {
	return items[rng.Intn(len(items))]
}
