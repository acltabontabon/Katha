package com.katha.storage;

import java.time.Instant;
import java.util.List;
import org.springframework.jdbc.core.JdbcTemplate;
import org.springframework.transaction.support.TransactionTemplate;

/**
 * Applies the SQLite schema migrations in order, recording each in {@code schema_migrations}.
 * Mirrors the original Go {@code sqlite.RunMigrations} (v1 create, v2 add source_* columns,
 * v3 breaking drop of legacy columns) so an existing {@code katha.db} upgrades identically.
 */
public class MigrationRunner {

    private record Migration(int version, List<String> statements) {
    }

    private static final List<Migration> ORDERED = List.of(
            new Migration(1, List.of(
                    """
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
                    )""",
                    "CREATE INDEX IF NOT EXISTS idx_chapters_created_at ON chapters(created_at DESC)",
                    "CREATE INDEX IF NOT EXISTS idx_chapters_range ON chapters(range_start, range_end)",
                    "CREATE INDEX IF NOT EXISTS idx_chapters_range_type ON chapters(range_type)")),
            new Migration(2, List.of(
                    "ALTER TABLE chapters ADD COLUMN source_provider TEXT",
                    "ALTER TABLE chapters ADD COLUMN source_host TEXT",
                    "ALTER TABLE chapters ADD COLUMN source_scope TEXT",
                    "UPDATE chapters SET source_provider = 'github', source_host = 'github.com' WHERE source_provider IS NULL")),
            new Migration(3, List.of(
                    "DELETE FROM chapters",
                    "ALTER TABLE chapters DROP COLUMN story_type",
                    "ALTER TABLE chapters DROP COLUMN tags_json",
                    "ALTER TABLE chapters DROP COLUMN repo_mentions_json",
                    "ALTER TABLE chapters DROP COLUMN supporting_sections_json",
                    "ALTER TABLE chapters DROP COLUMN evidence_snapshot_json")));

    private final JdbcTemplate jdbc;
    private final TransactionTemplate tx;

    public MigrationRunner(JdbcTemplate jdbc, TransactionTemplate tx) {
        this.jdbc = jdbc;
        this.tx = tx;
    }

    public void run() {
        jdbc.execute("CREATE TABLE IF NOT EXISTS schema_migrations (version INTEGER PRIMARY KEY, applied_at TEXT NOT NULL)");
        for (Migration m : ORDERED) {
            Integer present = jdbc.query(
                    "SELECT 1 FROM schema_migrations WHERE version = ?",
                    rs -> rs.next() ? 1 : null, m.version());
            if (present != null) {
                continue;
            }
            tx.executeWithoutResult(status -> {
                for (String sql : m.statements()) {
                    jdbc.execute(sql);
                }
                jdbc.update("INSERT INTO schema_migrations(version, applied_at) VALUES(?, ?)",
                        m.version(), Instant.now().toString());
            });
        }
    }
}
