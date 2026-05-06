package store

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/acltabontabon/katha/internal/domain"
)

type ChapterRepository interface {
	Path() string
	Close() error
	SaveChapter(ctx context.Context, k *domain.Katha, counts domain.SourceActivityCounts) error
	ListRecentChapters(ctx context.Context, limit int) ([]domain.ChapterSummary, error)
	GetChapter(ctx context.Context, id string) (domain.Katha, error)
	DeleteChapter(ctx context.Context, id string) error
	DeleteAllChapters(ctx context.Context) error
	RecentChapterTitles(ctx context.Context, limit int) ([]string, error)
	// RecentChapterClosingLines returns non-null chapter.closingLine values from recent saved chapters (newest first).
	RecentChapterClosingLines(ctx context.Context, limit int) ([]string, error)
	// RecentChapterNarrativeHints returns compact excerpt lines for writer deduplication (newest first).
	RecentChapterNarrativeHints(ctx context.Context, limit int) ([]string, error)
	// RecentChaptersForDedup returns recent chapters with range and material keys for overlap scoring (newest first).
	RecentChaptersForDedup(ctx context.Context, limit int) ([]domain.RecentChapterDedup, error)
}

// MemoryChapterRepository implements ChapterRepository in-process (fallback when SQLite fails).
type MemoryChapterRepository struct {
	store *MemoryJournalStore
}

// NewMemoryChapterRepository builds an in-memory chapter store.
func NewMemoryChapterRepository() *MemoryChapterRepository {
	return &MemoryChapterRepository{store: NewMemoryJournalStore()}
}

func (m *MemoryChapterRepository) Path() string { return ":memory:" }

func (m *MemoryChapterRepository) Close() error { return nil }

func (m *MemoryChapterRepository) SaveChapter(ctx context.Context, k *domain.Katha, _ domain.SourceActivityCounts) error {
	if k == nil {
		return fmt.Errorf("store: nil katha")
	}
	if k.Range.From.IsZero() || k.Range.To.IsZero() {
		return fmt.Errorf("store: chapter range start/end must be set")
	}
	domain.AssignChapterID(k)
	return m.store.Save(ctx, *k)
}

func (m *MemoryChapterRepository) ListRecentChapters(ctx context.Context, limit int) ([]domain.ChapterSummary, error) {
	if limit <= 0 {
		limit = 10
	}
	stories, err := m.store.List(ctx)
	if err != nil {
		return nil, err
	}
	var out []domain.ChapterSummary
	for i, s := range stories {
		if i >= limit {
			break
		}
		out = append(out, domain.ChapterSummary{
			ID:         s.ID,
			Title:      s.ChapterTitle(),
			RangeType:  string(s.Range.Preset),
			RangeStart: s.Range.From.UTC().Format(time.RFC3339),
			RangeEnd:   s.Range.To.UTC().Format(time.RFC3339),
			CreatedAt:  s.CreatedAt,
		})
	}
	return out, nil
}

func (m *MemoryChapterRepository) GetChapter(ctx context.Context, id string) (domain.Katha, error) {
	return m.store.GetByID(ctx, id)
}

func (m *MemoryChapterRepository) DeleteChapter(ctx context.Context, id string) error {
	return m.store.Delete(ctx, id)
}

func (m *MemoryChapterRepository) DeleteAllChapters(ctx context.Context) error {
	return m.store.DeleteAll(ctx)
}

func (m *MemoryChapterRepository) RecentChapterTitles(ctx context.Context, limit int) ([]string, error) {
	if limit <= 0 {
		limit = 5
	}
	stories, err := m.store.List(ctx)
	if err != nil {
		return nil, err
	}
	var titles []string
	for i, s := range stories {
		if i >= limit {
			break
		}
		if t := s.ChapterTitle(); t != "" {
			titles = append(titles, t)
		}
	}
	return titles, nil
}

func (m *MemoryChapterRepository) RecentChapterClosingLines(ctx context.Context, limit int) ([]string, error) {
	if limit <= 0 {
		limit = 10
	}
	stories, err := m.store.List(ctx)
	if err != nil {
		return nil, err
	}
	var out []string
	for i, s := range stories {
		if i >= limit {
			break
		}
		if s.Chapter.ClosingLine == nil {
			continue
		}
		line := strings.TrimSpace(*s.Chapter.ClosingLine)
		if line != "" {
			out = append(out, line)
		}
	}
	return out, nil
}

func (m *MemoryChapterRepository) RecentChapterNarrativeHints(ctx context.Context, limit int) ([]string, error) {
	if limit <= 0 {
		limit = 5
	}
	stories, err := m.store.List(ctx)
	if err != nil {
		return nil, err
	}
	var out []string
	for i, s := range stories {
		if i >= limit {
			break
		}
		line := domain.NarrativeExcerptHint(
			s.Chapter.Title,
			s.Material.Thread.Label,
			s.Chapter.OpeningLine,
			s.Chapter.Body,
		)
		if line != "" {
			out = append(out, line)
		}
	}
	return out, nil
}

func (m *MemoryChapterRepository) RecentChaptersForDedup(ctx context.Context, limit int) ([]domain.RecentChapterDedup, error) {
	if limit <= 0 {
		limit = 10
	}
	stories, err := m.store.List(ctx)
	if err != nil {
		return nil, err
	}
	var out []domain.RecentChapterDedup
	for i, s := range stories {
		if i >= limit {
			break
		}
		closing := ""
		if s.Chapter.ClosingLine != nil {
			closing = strings.TrimSpace(*s.Chapter.ClosingLine)
		}
		srcSeen := map[string]struct{}{}
		var sources []string
		for _, fr := range s.Material.Fragments {
			key := strings.ToLower(strings.TrimSpace(fr.Source))
			if key == "" {
				continue
			}
			if _, ok := srcSeen[key]; ok {
				continue
			}
			srcSeen[key] = struct{}{}
			sources = append(sources, key)
		}
		out = append(out, domain.RecentChapterDedup{
			Title:           strings.TrimSpace(s.Chapter.Title),
			ClosingLine:     closing,
			RangePreset:     s.Range.Preset,
			RangeStart:      s.Range.From.UTC().Format(time.RFC3339Nano),
			RangeEnd:        s.Range.To.UTC().Format(time.RFC3339Nano),
			MaterialSources: sources,
			OpeningLine:     strings.TrimSpace(s.Chapter.OpeningLine),
			ThreadSummary:   strings.TrimSpace(s.Material.Thread.Summary),
		})
	}
	return out, nil
}

// Ensure MemoryChapterRepository satisfies ChapterRepository.
var _ ChapterRepository = (*MemoryChapterRepository)(nil)
