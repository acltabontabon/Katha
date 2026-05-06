package sqlite

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/acltabontabon/katha/internal/domain"
)

type ChapterRepository interface {
	SaveChapter(ctx context.Context, k *domain.Katha, counts domain.SourceActivityCounts) error
	GetChapter(ctx context.Context, id string) (domain.Katha, error)
	ListRecentChapters(ctx context.Context, limit int) ([]domain.ChapterSummary, error)
	DeleteChapter(ctx context.Context, id string) error
	DeleteAllChapters(ctx context.Context) error

	RecentChapterTitles(ctx context.Context, limit int) ([]string, error)
	RecentChapterClosingLines(ctx context.Context, limit int) ([]string, error)
	RecentChapterNarrativeHints(ctx context.Context, limit int) ([]string, error)
	RecentChaptersForDedup(ctx context.Context, limit int) ([]domain.RecentChapterDedup, error)

	Close() error
}

// Repository implements ChapterRepository against SQLite.
type Repository struct {
	*DB
}

// NewRepository wraps an opened DB.
func NewRepository(d *DB) *Repository {
	return &Repository{DB: d}
}

// Path implements domain.ChapterRepository.
func (r *Repository) Path() string {
	return r.DB.Path()
}

// Close closes the SQLite connection.
func (r *Repository) Close() error {
	return r.DB.Close()
}

// SaveChapter persists a canonical Katha chapter (assigns a new UUID id).
func (r *Repository) SaveChapter(ctx context.Context, k *domain.Katha, counts domain.SourceActivityCounts) error {
	if k == nil {
		return fmt.Errorf("sqlite: nil katha")
	}
	if k.Range.From.IsZero() || k.Range.To.IsZero() {
		return fmt.Errorf("sqlite: chapter range start/end must be set")
	}
	domain.AssignChapterID(k)

	story, err := buildStoryJSON(*k)
	if err != nil {
		return err
	}

	now := time.Now().UTC().Format(time.RFC3339Nano)
	created := k.CreatedAt.UTC().Format(time.RFC3339Nano)

	q := `INSERT INTO chapters (
 id, range_type, range_start, range_end, title,
 story_json,
 model_provider, model_name, model_endpoint, generation_duration_ms,
 source_activity_count, source_commit_count, source_pr_count, source_issue_count, source_repo_count,
 source_provider, source_host, source_scope,
 created_at, updated_at
) VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`

	db := r.Conn()
	_, execErr := db.ExecContext(ctx, q,
		k.ID,
		string(k.Range.Preset),
		k.Range.From.UTC().Format(time.RFC3339),
		k.Range.To.UTC().Format(time.RFC3339),
		k.Chapter.Title,
		string(story),
		k.Generation.Provider,
		k.Generation.ModelName,
		k.Generation.Diagnostics.Endpoint,
		k.Generation.Diagnostics.DurationMs,
		counts.Activity,
		counts.Commits,
		counts.PRs,
		counts.Issues,
		counts.Repos,
		nullOrStr(k.SourceMetadata.Provider),
		nullOrStr(k.SourceMetadata.Host),
		nullOrStr(k.SourceMetadata.Scope),
		created,
		now,
	)
	return execErr
}

func nullOrStr(s string) interface{} {
	if strings.TrimSpace(s) == "" {
		return nil
	}
	return strings.TrimSpace(s)
}

// ListRecentChapters returns recent chapter summary rows (newest first).
func (r *Repository) ListRecentChapters(ctx context.Context, limit int) ([]domain.ChapterSummary, error) {
	if limit <= 0 {
		limit = 10
	}
	db := r.Conn()
	rows, err := db.QueryContext(ctx,
		`SELECT id, title, range_start, range_end, range_type, created_at
		 FROM chapters ORDER BY created_at DESC LIMIT ?`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []domain.ChapterSummary
	for rows.Next() {
		var (
			id, title, rs, re, rt, cat string
		)
		if err := rows.Scan(&id, &title, &rs, &re, &rt, &cat); err != nil {
			return nil, err
		}
		ts, err := parseSQLiteTime(cat)
		if err != nil {
			return nil, err
		}
		out = append(out, domain.ChapterSummary{
			ID: id, Title: title,
			RangeStart: rs, RangeEnd: re, RangeType: rt,
			CreatedAt: ts,
		})
	}
	return out, rows.Err()
}

func parseSQLiteTime(s string) (time.Time, error) {
	t, err := time.Parse(time.RFC3339Nano, s)
	if err == nil {
		return t, nil
	}
	return time.Parse(time.RFC3339, s)
}

// GetChapter loads a full chapter by id.
func (r *Repository) GetChapter(ctx context.Context, id string) (domain.Katha, error) {
	db := r.Conn()
	row := db.QueryRowContext(ctx,
		`SELECT id, range_type, range_start, range_end, title,
 story_json,
 source_provider, source_host, source_scope,
 created_at, updated_at
 FROM chapters WHERE id = ?`, id)

	var (
		rid, rangeType, rangeStart, rangeEnd, title string
		storyJSON                                   string
		srcProv, srcHost, srcScope                  sql.NullString
		createdAt, updatedAt                        string
	)
	err := row.Scan(
		&rid, &rangeType, &rangeStart, &rangeEnd, &title,
		&storyJSON,
		&srcProv, &srcHost, &srcScope,
		&createdAt, &updatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.Katha{}, fmt.Errorf("chapter not found: %s", id)
	}
	if err != nil {
		return domain.Katha{}, err
	}
	return kathaFromRow(
		storyJSON,
		rangeType, rangeStart, rangeEnd,
		rid,
		createdAt, updatedAt,
		nullSQLString(srcProv),
		nullSQLString(srcHost),
		nullSQLString(srcScope),
	)
}

// DeleteChapter removes a chapter by id.
func (r *Repository) DeleteChapter(ctx context.Context, id string) error {
	db := r.Conn()
	_, err := db.ExecContext(ctx, `DELETE FROM chapters WHERE id = ?`, id)
	return err
}

// DeleteAllChapters removes every saved chapter row.
func (r *Repository) DeleteAllChapters(ctx context.Context) error {
	db := r.Conn()
	_, err := db.ExecContext(ctx, `DELETE FROM chapters`)
	return err
}

// RecentChapterTitles returns titles from recent chapters (newest first).
//
// As of the stateless-generation change, this is no longer consulted by the
// generation pipeline (prompts and validators do not see prior chapters).
// It is retained for the archive UI and potential future, opt-in consumers.
func (r *Repository) RecentChapterTitles(ctx context.Context, limit int) ([]string, error) {
	if limit <= 0 {
		limit = 5
	}
	db := r.Conn()
	rows, err := db.QueryContext(ctx,
		`SELECT title FROM chapters ORDER BY created_at DESC LIMIT ?`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var titles []string
	for rows.Next() {
		var t string
		if err := rows.Scan(&t); err != nil {
			return nil, err
		}
		if t != "" {
			titles = append(titles, t)
		}
	}
	return titles, rows.Err()
}

// RecentChapterClosingLines returns closingLine from recent chapters (newest first).
//
// As of the stateless-generation change, this is no longer consulted by the
// generation pipeline. It remains available for the archive UI and future,
// opt-in consumers.
func (r *Repository) RecentChapterClosingLines(ctx context.Context, limit int) ([]string, error) {
	if limit <= 0 {
		limit = 10
	}
	db := r.Conn()
	rows, err := db.QueryContext(ctx,
		`SELECT nullif(trim(json_extract(story_json, '$.chapter.closingLine')), '') AS lk FROM chapters ORDER BY created_at DESC LIMIT ?`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var ns sql.NullString
		if err := rows.Scan(&ns); err != nil {
			return nil, err
		}
		s := strings.TrimSpace(nullStringToEmpty(ns))
		if s != "" {
			out = append(out, s)
		}
	}
	return out, rows.Err()
}

type chapterJSONNarrativeHints struct {
	Chapter struct {
		Title       string   `json:"title"`
		OpeningLine string   `json:"openingLine"`
		Body        []string `json:"body"`
	} `json:"chapter"`
	Material struct {
		Thread struct {
			Label string `json:"label"`
		} `json:"thread"`
	} `json:"material"`
}

// RecentChapterNarrativeHints returns compact lines from recent chapters (newest first).
//
// As of the stateless-generation change, this is no longer consulted by the
// generation pipeline. It remains available for archive/UI use.
func (r *Repository) RecentChapterNarrativeHints(ctx context.Context, limit int) ([]string, error) {
	if limit <= 0 {
		limit = 5
	}
	db := r.Conn()
	rows, err := db.QueryContext(ctx,
		`SELECT story_json FROM chapters ORDER BY created_at DESC LIMIT ?`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var raw string
		if err := rows.Scan(&raw); err != nil {
			return nil, err
		}
		var doc chapterJSONNarrativeHints
		if err := json.Unmarshal([]byte(raw), &doc); err != nil {
			continue
		}
		line := domain.NarrativeExcerptHint(
			doc.Chapter.Title,
			doc.Material.Thread.Label,
			doc.Chapter.OpeningLine,
			doc.Chapter.Body,
		)
		if line != "" {
			out = append(out, line)
		}
	}
	return out, rows.Err()
}

type chapterJSONDedup struct {
	Chapter struct {
		Title       string  `json:"title"`
		OpeningLine string  `json:"openingLine"`
		ClosingLine *string `json:"closingLine"`
	} `json:"chapter"`
	Material struct {
		Thread struct {
			Summary string `json:"summary"`
		} `json:"thread"`
		Fragments []struct {
			Source string `json:"source"`
		} `json:"fragments"`
	} `json:"material"`
}

// RecentChaptersForDedup returns recent chapters with range and material keys for overlap scoring (newest first).
//
// As of the stateless-generation change, this is no longer consulted by the
// generation pipeline (validators no longer compare against prior chapters).
// Retained for archive UI and potential future, opt-in consumers.
func (r *Repository) RecentChaptersForDedup(ctx context.Context, limit int) ([]domain.RecentChapterDedup, error) {
	if limit <= 0 {
		limit = 10
	}
	db := r.Conn()
	rows, err := db.QueryContext(ctx,
		`SELECT range_type, title, range_start, range_end, story_json FROM chapters ORDER BY created_at DESC LIMIT ?`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []domain.RecentChapterDedup
	for rows.Next() {
		var rt, title, rs, re, raw string
		if err := rows.Scan(&rt, &title, &rs, &re, &raw); err != nil {
			return nil, err
		}
		var doc chapterJSONDedup
		_ = json.Unmarshal([]byte(raw), &doc)
		if strings.TrimSpace(title) == "" {
			title = doc.Chapter.Title
		}
		closing := ""
		if doc.Chapter.ClosingLine != nil {
			closing = strings.TrimSpace(*doc.Chapter.ClosingLine)
		}
		srcSeen := map[string]struct{}{}
		var sources []string
		for _, fr := range doc.Material.Fragments {
			s := strings.ToLower(strings.TrimSpace(fr.Source))
			if s == "" {
				continue
			}
			if _, ok := srcSeen[s]; ok {
				continue
			}
			srcSeen[s] = struct{}{}
			sources = append(sources, s)
		}
		out = append(out, domain.RecentChapterDedup{
			Title:           strings.TrimSpace(title),
			ClosingLine:     closing,
			RangePreset:     domain.RangePreset(strings.TrimSpace(rt)),
			RangeStart:      rs,
			RangeEnd:        re,
			MaterialSources: sources,
			OpeningLine:     strings.TrimSpace(doc.Chapter.OpeningLine),
			ThreadSummary:   strings.TrimSpace(doc.Material.Thread.Summary),
		})
	}
	return out, rows.Err()
}

func nullStringToEmpty(ns sql.NullString) string {
	if !ns.Valid {
		return ""
	}
	return ns.String
}

func nullSQLString(ns sql.NullString) string {
	if !ns.Valid {
		return ""
	}
	return ns.String
}

// var _ domain.ChapterRepository = (*Repository)(nil)
