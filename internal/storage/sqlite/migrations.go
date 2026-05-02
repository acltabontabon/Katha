package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"
)

const migrationV1 = `
CREATE TABLE IF NOT EXISTS chapters (
  id TEXT PRIMARY KEY,
  range_type TEXT NOT NULL,
  range_start TEXT NOT NULL,
  range_end TEXT NOT NULL,
  title TEXT NOT NULL,
  story_type TEXT NOT NULL,
  story_json TEXT NOT NULL,
  tags_json TEXT,
  repo_mentions_json TEXT,
  supporting_sections_json TEXT,
  evidence_snapshot_json TEXT,
  model_provider TEXT,
  model_name TEXT,
  model_endpoint TEXT,
  generation_duration_ms INTEGER,
  source_activity_count INTEGER,
  source_commit_count INTEGER,
  source_pr_count INTEGER,
  source_issue_count INTEGER,
  source_repo_count INTEGER,
  created_at TEXT NOT NULL,
  updated_at TEXT NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_chapters_created_at ON chapters(created_at DESC);
CREATE INDEX IF NOT EXISTS idx_chapters_range ON chapters(range_start, range_end);
CREATE INDEX IF NOT EXISTS idx_chapters_range_type ON chapters(range_type);
`

const migrationV2 = `
ALTER TABLE chapters ADD COLUMN source_provider TEXT;
ALTER TABLE chapters ADD COLUMN source_host TEXT;
ALTER TABLE chapters ADD COLUMN source_scope TEXT;
UPDATE chapters SET source_provider = 'github', source_host = 'github.com'
  WHERE source_provider IS NULL;
`

// migrationV3 drops legacy columns and wipes rows (early-stage breaking change).
const migrationV3 = `
DELETE FROM chapters;
ALTER TABLE chapters DROP COLUMN story_type;
ALTER TABLE chapters DROP COLUMN tags_json;
ALTER TABLE chapters DROP COLUMN repo_mentions_json;
ALTER TABLE chapters DROP COLUMN supporting_sections_json;
ALTER TABLE chapters DROP COLUMN evidence_snapshot_json;
`

var orderedMigrations = []struct {
	version int
	sql     string
}{
	{1, migrationV1},
	{2, migrationV2},
	{3, migrationV3},
}

// RunMigrations applies pending migrations in order.
func RunMigrations(ctx context.Context, db *sql.DB) error {
	if _, err := db.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS schema_migrations (
  version INTEGER PRIMARY KEY,
  applied_at TEXT NOT NULL
);`); err != nil {
		return fmt.Errorf("sqlite migrations: init schema_migrations: %w", err)
	}

	for _, m := range orderedMigrations {
		var dummy int
		err := db.QueryRowContext(ctx, `SELECT 1 FROM schema_migrations WHERE version = ?`, m.version).Scan(&dummy)
		if err == nil {
			continue
		}
		if !errors.Is(err, sql.ErrNoRows) {
			return fmt.Errorf("sqlite migrations: check v%d: %w", m.version, err)
		}

		tx, err := db.BeginTx(ctx, nil)
		if err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, m.sql); err != nil {
			_ = tx.Rollback()
			return fmt.Errorf("sqlite migrations: apply v%d: %w", m.version, err)
		}
		if _, err := tx.ExecContext(ctx,
			`INSERT INTO schema_migrations(version, applied_at) VALUES(?, ?)`,
			m.version, time.Now().UTC().Format(time.RFC3339Nano),
		); err != nil {
			_ = tx.Rollback()
			return fmt.Errorf("sqlite migrations: record v%d: %w", m.version, err)
		}
		if err := tx.Commit(); err != nil {
			return err
		}
	}
	return nil
}
