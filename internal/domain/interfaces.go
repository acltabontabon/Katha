package domain

import (
	"context"
	"time"
)

// SourceActivityCounts is persisted with a chapter (GitHub fetch summary, not secrets).
type SourceActivityCounts struct {
	Activity int
	Commits  int
	PRs      int
	Issues   int
	Repos    int
}

// SourceMetadata describes where chapter evidence came from (persisted, non-secret).
type SourceMetadata struct {
	Provider string `json:"provider"`
	Host     string `json:"host"`
	Scope    string `json:"scope,omitempty"`
}

// RepoInventoryHint carries provider-derived signals for repo_inventory merge (hybrid mode).
type RepoInventoryHint struct {
	RepoFullName     string
	DetectedThemes   []string
	StrongestSignals []string
	ActivityScore    int
}

// ChapterSummary is a lightweight row for chapter lists (SQLite source of truth).
type ChapterSummary struct {
	ID         string
	Title      string
	RangeType  string
	RangeStart string
	RangeEnd   string
	CreatedAt  time.Time
}

// ChapterRepository persists and loads canonical Katha chapters locally.
type ChapterRepository interface {
	Path() string
	Close() error
	SaveChapter(ctx context.Context, k *Katha, counts SourceActivityCounts) error
	ListRecentChapters(ctx context.Context, limit int) ([]ChapterSummary, error)
	GetChapter(ctx context.Context, id string) (Katha, error)
	DeleteChapter(ctx context.Context, id string) error
	RecentChapterTitles(ctx context.Context, limit int) ([]string, error)
}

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
