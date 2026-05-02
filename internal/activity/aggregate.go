package activity

import (
	"context"
	"sort"

	"github.com/acltabontabon/katha/internal/domain"
)

// SimpleAggregator groups normalized activities into range and weekly views.
type SimpleAggregator struct{}

func (s SimpleAggregator) Aggregate(_ context.Context, tr domain.TimeRange, activities []domain.NormalizedActivity) (domain.RangeActivity, domain.WeeklyActivity, error) {
	sort.Slice(activities, func(i, j int) bool {
		return activities[i].OccurredAt.Before(activities[j].OccurredAt)
	})

	themeCounts := map[string]int{}
	workstreams := map[string]int{}
	fragments := make([]domain.NormalizedActivity, 0)
	events := make([]domain.NormalizedActivity, 0)
	highlights := make([]string, 0)

	for _, act := range activities {
		themeCounts[act.Theme]++
		workstreams[act.Repo]++
		if act.Kind == domain.ActivityCommit {
			fragments = append(fragments, act)
		} else {
			events = append(events, act)
			highlights = append(highlights, act.Summary)
		}
	}

	return domain.RangeActivity{
			Range:           tr,
			Activities:      activities,
			ThemeCounts:     themeCounts,
			WorkstreamStats: workstreams,
		}, domain.WeeklyActivity{
			Range:      tr,
			Fragments:  fragments,
			Events:     events,
			Highlights: highlights,
			Themes:     topThemes(themeCounts),
		}, nil
}

func topThemes(counts map[string]int) []string {
	type pair struct {
		k string
		v int
	}
	items := make([]pair, 0, len(counts))
	for k, v := range counts {
		items = append(items, pair{k: k, v: v})
	}
	sort.Slice(items, func(i, j int) bool {
		return items[i].v > items[j].v
	})
	res := make([]string, 0, len(items))
	for _, item := range items {
		res = append(res, item.k)
	}
	return res
}
