package domain

import "context"

type ActivityProvider interface {
	Fetch(ctx context.Context, tr TimeRange, opts FetchOptions) ([]RawActivity, error)
}

type ActivityNormalizer interface {
	Normalize(ctx context.Context, activities []RawActivity) ([]NormalizedActivity, error)
}

type ActivityAggregator interface {
	Aggregate(ctx context.Context, tr TimeRange, activities []NormalizedActivity) (RangeActivity, WeeklyActivity, error)
}

type JournalGenerator interface {
	Generate(ctx context.Context, rangeActivity RangeActivity, weekly WeeklyActivity, rawActivities []RawActivity, req GenerationRequest) (Katha, error)
}

type ModelProvider interface {
	Name() string
}

type JournalStore interface {
	Save(ctx context.Context, story Katha) error
	List(ctx context.Context) ([]Katha, error)
}
