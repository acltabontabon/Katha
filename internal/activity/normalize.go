package activity

import (
	"context"
	"strings"

	"github.com/acltabontabon/katha/internal/domain"
)

type ActivityProvider interface {
	Fetch(ctx context.Context, tr domain.TimeRange, opts domain.FetchOptions) ([]domain.RawActivity, error)
}

type ActivityNormalizer interface {
	Normalize(ctx context.Context, activities []domain.RawActivity) ([]domain.NormalizedActivity, error)
}

type ActivityAggregator interface {
	Aggregate(ctx context.Context, tr domain.TimeRange, activities []domain.NormalizedActivity) (domain.RangeActivity, domain.WeeklyActivity, error)
}

// SimpleNormalizer maps raw activities into normalized records for aggregation.
type SimpleNormalizer struct{}

func (s SimpleNormalizer) Normalize(_ context.Context, activities []domain.RawActivity) ([]domain.NormalizedActivity, error) {
	result := make([]domain.NormalizedActivity, 0, len(activities))
	for _, a := range activities {
		theme := "delivery"
		if len(a.Tags) > 0 {
			theme = a.Tags[0]
		}
		result = append(result, domain.NormalizedActivity{
			ID:          a.ID,
			Kind:        a.Type,
			Summary:     strings.TrimSpace(a.Title + ": " + a.Description),
			Repo:        a.Repo,
			OccurredAt:  a.Timestamp,
			Theme:       theme,
			ImpactScore: impactForKind(a.Type),
		})
	}
	return result, nil
}

func impactForKind(kind domain.ActivityKind) int {
	switch kind {
	case domain.ActivityPR:
		return 5
	case domain.ActivityIssue:
		return 4
	case domain.ActivityBugFix:
		return 5
	case domain.ActivityFeature:
		return 4
	case domain.ActivityRefactor:
		return 3
	default:
		return 3
	}
}
