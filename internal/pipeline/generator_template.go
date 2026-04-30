package pipeline

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"time"
	"unicode"

	"Katha/internal/domain"
)

type TemplateJournalGenerator struct{}

func (t TemplateJournalGenerator) Generate(_ context.Context, rangeActivity domain.RangeActivity, weekly domain.WeeklyActivity, _ []domain.RawActivity, _ domain.GenerationRequest) (domain.Katha, error) {
	workstreams := topKeys(rangeActivity.WorkstreamStats)
	themes := nonEmptyOr(weekly.Themes, []string{"delivery"})
	title := fmt.Sprintf(
		"Chapter of %s: %s through %s",
		titleize(strings.ReplaceAll(themes[0], "-", " ")),
		rangeActivity.Range.From.Format("Jan 2"),
		rangeActivity.Range.To.Format("Jan 2"),
	)
	summary := fmt.Sprintf(
		"Across %d activities in %d repositories, the week moved between %d code fragments and %d turning-point events, with %s as the dominant thread.",
		len(rangeActivity.Activities),
		len(workstreams),
		len(weekly.Fragments),
		len(weekly.Events),
		themes[0],
	)

	keyMoments := weekly.Highlights
	if len(keyMoments) == 0 {
		keyMoments = []string{"Stabilized weekly flow and maintained shipping momentum."}
	}
	if len(keyMoments) > 5 {
		keyMoments = keyMoments[:5]
	}

	narrative := buildNarrative(rangeActivity, weekly)

	trimmedActs := pickTimelineActivities(rangeActivity.Activities, 14)

	raw := make([]string, 0, len(trimmedActs))
	evidence := make([]domain.EvidenceItem, 0, len(trimmedActs))
	timeline := make([]domain.Timeline, 0, len(trimmedActs))
	for _, act := range trimmedActs {
		raw = append(raw, fmt.Sprintf("[%s] %s", act.Kind, act.Summary))
		evidence = append(evidence, domain.EvidenceItem{
			Label: act.Summary,
			Repo:  act.Repo,
			Type:  string(act.Kind),
			URL:   "",
		})
		timeline = append(timeline, domain.Timeline{
			Label: act.Summary,
			At:    act.OccurredAt,
			Kind:  string(act.Kind),
		})
	}

	problemsSolved := summarizeByKind(rangeActivity.Activities, map[domain.ActivityKind]string{
		domain.ActivityBugFix:  "Closed reliability gaps and validated fixes with tighter feedback loops.",
		domain.ActivityIssue:   "Resolved tracked issues by turning reports into concrete patches.",
		domain.ActivityPR:      "Unblocked delivery through review cycles and merged decisions quickly.",
		domain.ActivityFeature: "Delivered feature slices with clear user-facing outcomes.",
	})
	frictions := frictionPointsFromMix(rangeActivity.Activities, themes)
	learnings := learningsFromWorkstream(workstreams, themes)
	next := nextChapterFromThemes(themes)
	topProjects := buildTopProjects(rangeActivity.WorkstreamStats, themes)

	return domain.Katha{
		ID:        fmt.Sprintf("katha-%d", time.Now().UnixNano()),
		CreatedAt: time.Now(),
		Range:     rangeActivity.Range,
		Title:     title,
		Summary:   summary,
		Opening:   narrative,
		Workstreams: nonEmptyOr(workstreams, []string{
			"katha-app",
		}),
		TopProjects:            topProjects,
		KeyMoments:             keyMoments,
		ProblemsSolved:         nonEmptyOr(problemsSolved, []string{"Kept progress steady by resolving blockers before they cascaded."}),
		FrictionPoints:         frictions,
		Learnings:              learnings,
		Evidence:               evidence,
		PerformanceReviewNotes: []string{"Demonstrated ownership from planning through delivery with visible impact across repositories."},
		NextChapter:            []string{next},
		Themes:                 themes,
		Narrative:              narrative,
		Raw:                    raw,
		Timeline:               timeline,
		Generation: domain.GenerationInfo{
			Provider:  "template",
			ModelName: "",
		},
	}, nil
}

func buildNarrative(rangeActivity domain.RangeActivity, weekly domain.WeeklyActivity) string {
	themes := weekly.Themes
	if len(themes) == 0 {
		themes = []string{"delivery"}
	}
	topRepos := topKeys(rangeActivity.WorkstreamStats)
	primaryRepo := "core work"
	if len(topRepos) > 0 {
		primaryRepo = topRepos[0]
	}
	return fmt.Sprintf(
		"This chapter started in %s, where %d commit fragments created momentum. From there, %d event-level shifts (PRs, issues, fixes) changed direction at key moments. The strongest themes were %s, so the story reads like steady execution with adaptive problem solving rather than isolated tasks.",
		primaryRepo,
		len(weekly.Fragments),
		len(weekly.Events),
		strings.Join(themes, ", "),
	)
}

func summarizeByKind(activities []domain.NormalizedActivity, messages map[domain.ActivityKind]string) []string {
	counts := map[domain.ActivityKind]int{}
	for _, a := range activities {
		counts[a.Kind]++
	}
	out := make([]string, 0, len(messages))
	for kind, msg := range messages {
		if counts[kind] > 0 {
			out = append(out, msg)
		}
	}
	if len(out) > 2 {
		out = out[:2]
	}
	return out
}

func frictionPointsFromMix(activities []domain.NormalizedActivity, themes []string) []string {
	hasIssue := false
	hasRefactor := false
	for _, a := range activities {
		if a.Kind == domain.ActivityIssue || a.Kind == domain.ActivityBugFix {
			hasIssue = true
		}
		if a.Kind == domain.ActivityRefactor {
			hasRefactor = true
		}
	}
	points := []string{}
	if hasIssue {
		points = append(points, "Intermittent defects required context-switching away from planned feature work.")
	}
	if hasRefactor {
		points = append(points, "Cleanup and refactors traded short-term speed for long-term maintainability.")
	}
	if len(points) == 0 {
		points = append(points, fmt.Sprintf("Balancing %s priorities across repositories required frequent reprioritization.", themes[0]))
	}
	return points
}

func learningsFromWorkstream(workstreams []string, themes []string) []string {
	learning := []string{
		fmt.Sprintf("Story quality improves when work is grouped by themes like %s instead of by raw event type.", themes[0]),
	}
	if len(workstreams) > 1 {
		learning = append(learning, "Cross-repo visibility made dependencies obvious earlier in the week.")
	} else {
		learning = append(learning, "Staying focused in one repository improved cycle time and reduced churn.")
	}
	return learning
}

func nextChapterFromThemes(themes []string) string {
	lead := themes[0]
	switch {
	case strings.Contains(lead, "stability") || strings.Contains(lead, "incident"):
		return "Shift from reactive fixes to preventative hardening with targeted guardrails."
	case strings.Contains(lead, "feature"):
		return "Turn shipped slices into a cohesive user-facing flow and tighten edge-case handling."
	case strings.Contains(lead, "architecture") || strings.Contains(lead, "cleanup"):
		return "Build on this cleanup pass by simplifying adjacent modules and shrinking cognitive load."
	default:
		return "Carry this momentum into a tighter chapter with clearer ownership and faster feedback loops."
	}
}

func titleize(value string) string {
	if value == "" {
		return value
	}
	runes := []rune(value)
	runes[0] = unicode.ToUpper(runes[0])
	return string(runes)
}

func topKeys(m map[string]int) []string {
	type pair struct {
		key string
		val int
	}
	pairs := make([]pair, 0, len(m))
	for key, val := range m {
		pairs = append(pairs, pair{key: key, val: val})
	}
	sort.Slice(pairs, func(i, j int) bool {
		return pairs[i].val > pairs[j].val
	})
	result := make([]string, 0, len(pairs))
	for _, p := range pairs {
		result = append(result, p.key)
	}
	return result
}

func nonEmptyOr[T any](items []T, fallback []T) []T {
	if len(items) == 0 {
		return fallback
	}
	return items
}

func buildTopProjects(workstreamStats map[string]int, themes []string) []domain.TopProject {
	repos := topKeys(workstreamStats)
	if len(repos) == 0 {
		return nil
	}
	limit := 3
	if len(repos) < limit {
		limit = len(repos)
	}
	topProjects := make([]domain.TopProject, 0, limit)
	for i := 0; i < limit; i++ {
		repo := repos[i]
		topProjects = append(topProjects, domain.TopProject{
			Repo:          repo,
			Summary:       fmt.Sprintf("%s had %d tracked activities in this chapter.", repo, workstreamStats[repo]),
			ActivityCount: workstreamStats[repo],
			Themes:        themes[:minInt(len(themes), 2)],
		})
	}
	return topProjects
}

func minInt(a int, b int) int {
	if a < b {
		return a
	}
	return b
}

// pickTimelineActivities keeps the drawer readable: highest impact first, then chronological.
func pickTimelineActivities(activities []domain.NormalizedActivity, max int) []domain.NormalizedActivity {
	if len(activities) <= max {
		out := make([]domain.NormalizedActivity, len(activities))
		copy(out, activities)
		return out
	}
	picked := append([]domain.NormalizedActivity(nil), activities...)
	sort.Slice(picked, func(i, j int) bool {
		if picked[i].ImpactScore != picked[j].ImpactScore {
			return picked[i].ImpactScore > picked[j].ImpactScore
		}
		return picked[i].OccurredAt.After(picked[j].OccurredAt)
	})
	if len(picked) > max {
		picked = picked[:max]
	}
	sort.Slice(picked, func(i, j int) bool {
		return picked[i].OccurredAt.Before(picked[j].OccurredAt)
	})
	return picked
}
