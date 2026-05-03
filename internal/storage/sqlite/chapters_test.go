package sqlite

import (
	"context"
	"database/sql"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/acltabontabon/katha/internal/domain"
)

func TestOpenKathaDBCreatesFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "katha.db")
	db, err := OpenKathaDB(path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err := db.Conn().Ping(); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(path); err != nil {
		t.Fatal(err)
	}
}

func TestRunMigrationsAppliesOnce(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "t.db")
	db, err := OpenKathaDB(path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	ctx := context.Background()
	if err := RunMigrations(ctx, db.Conn()); err != nil {
		t.Fatal(err)
	}
	var v int
	if err := db.Conn().QueryRowContext(ctx, `SELECT COUNT(*) FROM schema_migrations`).Scan(&v); err != nil {
		t.Fatal(err)
	}
	if v != 3 {
		t.Fatalf("expected 3 migrations, got %d", v)
	}
	if err := RunMigrations(ctx, db.Conn()); err != nil {
		t.Fatal(err)
	}
	if err := db.Conn().QueryRowContext(ctx, `SELECT COUNT(*) FROM schema_migrations`).Scan(&v); err != nil {
		t.Fatal(err)
	}
	if v != 3 {
		t.Fatalf("re-run should not duplicate, got %d", v)
	}
}

func TestSaveChapterMutatesKathaIDToMatchDatabase(t *testing.T) {
	dir := t.TempDir()
	db, err := OpenKathaDB(filepath.Join(dir, "idmatch.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	ctx := context.Background()
	if err := RunMigrations(ctx, db.Conn()); err != nil {
		t.Fatal(err)
	}
	repo := NewRepository(db)
	tr := domain.TimeRange{
		Preset: domain.RangeWeekly,
		From:   time.Date(2026, 4, 19, 0, 0, 0, 0, time.UTC),
		To:     time.Date(2026, 4, 25, 0, 0, 0, 0, time.UTC),
	}
	k := domain.Katha{
		ID:     "katha-from-generator",
		Range:  tr,
		Source: domain.ChapterSourceTouched{Provider: "github", MainSources: 1, SmallerTouches: 0, ScannedSources: 1},
		Chapter: domain.ChapterNarrative{
			Title: "Refactoring and Benchmarking Effort", OpeningLine: "o", Body: []string{"p1. Two.", "p2. Two."}, Tags: []string{"tag", "beta"},
		},
		Material: domain.ChapterMaterial{
			Fragments: []domain.MaterialFragment{{Source: "r/a", Label: "a", Details: []string{"d"}}},
			Thread:    domain.MaterialThread{Label: "shape", Summary: "S."},
		},
		Generation: domain.GenerationInfo{
			Provider: "ollama", ModelName: "m",
			Diagnostics: domain.GenerationDiagnostics{},
		},
	}
	if err := repo.SaveChapter(ctx, &k, domain.SourceActivityCounts{}); err != nil {
		t.Fatal(err)
	}
	if k.ID == "katha-from-generator" {
		t.Fatal("SaveChapter should replace generator id with persisted UUID")
	}
	got, err := repo.GetChapter(ctx, k.ID)
	if err != nil || got.ChapterTitle() != k.ChapterTitle() {
		t.Fatalf("get by k.ID: err=%v title=%q", err, got.ChapterTitle())
	}
}

func TestSaveGetListRecentTitles(t *testing.T) {
	dir := t.TempDir()
	db, err := OpenKathaDB(filepath.Join(dir, "x.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	ctx := context.Background()
	if err := RunMigrations(ctx, db.Conn()); err != nil {
		t.Fatal(err)
	}
	repo := NewRepository(db)

	tr := domain.TimeRange{
		Preset: domain.RangeWeekly,
		From:   time.Date(2025, 4, 1, 0, 0, 0, 0, time.UTC),
		To:     time.Date(2025, 4, 8, 0, 0, 0, 0, time.UTC),
	}
	k := domain.Katha{
		Range:  tr,
		Source: domain.ChapterSourceTouched{Provider: "github", MainSources: 1, SmallerTouches: 0, ScannedSources: 1},
		Chapter: domain.ChapterNarrative{
			Title: "Hello", OpeningLine: "o", Body: []string{"p1. Two.", "p2. Two."}, Tags: []string{"a", "b"},
		},
		Material: domain.ChapterMaterial{
			Fragments: []domain.MaterialFragment{{Source: "r/x", Label: "x", Details: []string{"d"}}},
			Thread:    domain.MaterialThread{Label: "shape", Summary: "S."},
		},
		Generation: domain.GenerationInfo{
			Provider:  "ollama",
			ModelName: "m",
			Diagnostics: domain.GenerationDiagnostics{
				Endpoint:        "http://127.0.0.1:11434",
				ActivityCount:   3,
				RepoCount:       1,
				SelectedCommits: 2,
				DurationMs:      100,
			},
		},
	}
	counts := domain.SourceActivityCounts{Activity: 3, Commits: 1, PRs: 0, Issues: 0, Repos: 1}
	if err := repo.SaveChapter(ctx, &k, counts); err != nil {
		t.Fatal(err)
	}
	list, err := repo.ListRecentChapters(ctx, 10)
	if err != nil || len(list) != 1 {
		t.Fatalf("list: %v %#v", err, list)
	}
	got, err := repo.GetChapter(ctx, list[0].ID)
	if err != nil || got.ChapterTitle() != "Hello" || len(got.Chapter.Body) != 2 {
		t.Fatalf("get: %v %+v", err, got)
	}
	titles, err := repo.RecentChapterTitles(ctx, 5)
	if err != nil || len(titles) != 1 || titles[0] != "Hello" {
		t.Fatalf("titles: %v %v", err, titles)
	}

	dedup, err := repo.RecentChaptersForDedup(ctx, 5)
	if err != nil || len(dedup) != 1 {
		t.Fatalf("RecentChaptersForDedup: err=%v n=%d", err, len(dedup))
	}
	if dedup[0].Title != "Hello" || dedup[0].ClosingLine != "" {
		t.Fatalf("dedup row: %+v", dedup[0])
	}
	if len(dedup[0].MaterialSources) != 1 || dedup[0].MaterialSources[0] != "r/x" {
		t.Fatalf("material sources: %+v", dedup[0].MaterialSources)
	}
	if dedup[0].RangePreset != domain.RangeWeekly {
		t.Fatalf("RangePreset: got %q want weekly", dedup[0].RangePreset)
	}
}

func TestDeleteAllChaptersClearsRows(t *testing.T) {
	dir := t.TempDir()
	db, err := OpenKathaDB(filepath.Join(dir, "delall.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	ctx := context.Background()
	if err := RunMigrations(ctx, db.Conn()); err != nil {
		t.Fatal(err)
	}
	repo := NewRepository(db)
	tr := domain.TimeRange{
		Preset: domain.RangeWeekly,
		From:   time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC),
		To:     time.Date(2026, 1, 7, 0, 0, 0, 0, time.UTC),
	}
	for i := 0; i < 3; i++ {
		k := domain.Katha{
			Range:  tr,
			Source: domain.ChapterSourceTouched{Provider: "github", MainSources: 1, SmallerTouches: 0, ScannedSources: 1},
			Chapter: domain.ChapterNarrative{
				Title: "T", OpeningLine: "o", Body: []string{"p"}, Tags: nil,
			},
			Material: domain.ChapterMaterial{
				Fragments: []domain.MaterialFragment{{Source: "r/x", Label: "x", Details: []string{"d"}}},
				Thread:    domain.MaterialThread{Label: "shape", Summary: "S."},
			},
			Generation: domain.GenerationInfo{Provider: "ollama", ModelName: "m"},
		}
		if err := repo.SaveChapter(ctx, &k, domain.SourceActivityCounts{}); err != nil {
			t.Fatal(err)
		}
	}
	list, err := repo.ListRecentChapters(ctx, 10)
	if err != nil || len(list) != 3 {
		t.Fatalf("before delete all: err=%v n=%d", err, len(list))
	}
	if err := repo.DeleteAllChapters(ctx); err != nil {
		t.Fatal(err)
	}
	after, err := repo.ListRecentChapters(ctx, 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(after) != 0 {
		t.Fatalf("after DeleteAllChapters want 0 rows, got %d", len(after))
	}
	var n int
	if err := db.Conn().QueryRowContext(ctx, `SELECT COUNT(*) FROM chapters`).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 0 {
		t.Fatalf("chapters table count want 0 got %d", n)
	}
}

func TestRecentChapterClosingLines(t *testing.T) {
	dir := t.TempDir()
	db, err := OpenKathaDB(filepath.Join(dir, "lines.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	ctx := context.Background()
	if err := RunMigrations(ctx, db.Conn()); err != nil {
		t.Fatal(err)
	}
	repo := NewRepository(db)
	tr := domain.TimeRange{
		Preset: domain.RangeWeekly,
		From:   time.Date(2025, 4, 1, 0, 0, 0, 0, time.UTC),
		To:     time.Date(2025, 4, 8, 0, 0, 0, 0, time.UTC),
	}
	cl := "Keep this line in mind."
	k := domain.Katha{
		Range:  tr,
		Source: domain.ChapterSourceTouched{Provider: "github", MainSources: 1, SmallerTouches: 0, ScannedSources: 1},
		Chapter: domain.ChapterNarrative{
			Title: "Chap", OpeningLine: "o", Body: []string{"p1. Two.", "p2. Two."}, ClosingLine: &cl, Tags: []string{"a", "b"},
		},
		Material: domain.ChapterMaterial{
			Fragments: []domain.MaterialFragment{{Source: "r/x", Label: "x", Details: []string{"d"}}},
			Thread:    domain.MaterialThread{Label: "shape", Summary: "S."},
		},
		Generation: domain.GenerationInfo{
			Provider: "ollama", ModelName: "m",
			Diagnostics: domain.GenerationDiagnostics{
				Endpoint: "http://127.0.0.1:11434", DurationMs: 1,
			},
		},
	}
	if err := repo.SaveChapter(ctx, &k, domain.SourceActivityCounts{}); err != nil {
		t.Fatal(err)
	}
	lines, err := repo.RecentChapterClosingLines(ctx, 5)
	if err != nil || len(lines) != 1 || lines[0] != "Keep this line in mind." {
		t.Fatalf("RecentChapterClosingLines: err=%v lines=%v", err, lines)
	}
}

func TestRecentChapterNarrativeHints(t *testing.T) {
	dir := t.TempDir()
	db, err := OpenKathaDB(filepath.Join(dir, "hints.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	ctx := context.Background()
	if err := RunMigrations(ctx, db.Conn()); err != nil {
		t.Fatal(err)
	}
	repo := NewRepository(db)
	tr := domain.TimeRange{
		Preset: domain.RangeWeekly,
		From:   time.Date(2025, 4, 1, 0, 0, 0, 0, time.UTC),
		To:     time.Date(2025, 4, 8, 0, 0, 0, 0, time.UTC),
	}
	k := domain.Katha{
		Range:  tr,
		Source: domain.ChapterSourceTouched{Provider: "github", MainSources: 1, SmallerTouches: 0, ScannedSources: 1},
		Chapter: domain.ChapterNarrative{
			Title:       "Alpha chapter",
			OpeningLine: "I opened with context here.",
			Body:        []string{"First body sentence about work.", "Second paragraph continues."},
			Tags:        []string{"a", "b"},
		},
		Material: domain.ChapterMaterial{
			Fragments: []domain.MaterialFragment{{Source: "r/x", Label: "x", Details: []string{"d"}}},
			Thread:    domain.MaterialThread{Label: "Thread eyebrow", Summary: "Summary line."},
		},
		Generation: domain.GenerationInfo{
			Provider: "ollama", ModelName: "m",
			Diagnostics: domain.GenerationDiagnostics{Endpoint: "http://127.0.0.1:11434", DurationMs: 1},
		},
	}
	if err := repo.SaveChapter(ctx, &k, domain.SourceActivityCounts{}); err != nil {
		t.Fatal(err)
	}
	hints, err := repo.RecentChapterNarrativeHints(ctx, 3)
	if err != nil || len(hints) != 1 {
		t.Fatalf("RecentChapterNarrativeHints: err=%v hints=%v", err, hints)
	}
	if !strings.Contains(hints[0], "Alpha chapter") || !strings.Contains(hints[0], "Thread eyebrow") {
		t.Fatalf("unexpected hint line: %q", hints[0])
	}
}

func TestMultipleSameRangeKeepsBoth(t *testing.T) {
	dir := t.TempDir()
	db, err := OpenKathaDB(filepath.Join(dir, "y.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	ctx := context.Background()
	if err := RunMigrations(ctx, db.Conn()); err != nil {
		t.Fatal(err)
	}
	repo := NewRepository(db)
	tr := domain.TimeRange{
		Preset: domain.RangeWeekly,
		From:   time.Date(2025, 4, 1, 0, 0, 0, 0, time.UTC),
		To:     time.Date(2025, 4, 8, 0, 0, 0, 0, time.UTC),
	}
	base := domain.Katha{
		Range:   tr,
		Source:  domain.ChapterSourceTouched{Provider: "github", MainSources: 1, SmallerTouches: 0, ScannedSources: 1},
		Chapter: domain.ChapterNarrative{Title: "T", OpeningLine: "o", Body: []string{"b1. Two.", "b2. Two."}, Tags: []string{"t", "u"}},
		Material: domain.ChapterMaterial{
			Fragments: []domain.MaterialFragment{{Source: "r/x", Label: "x", Details: []string{"d"}}},
			Thread:    domain.MaterialThread{Label: "shape", Summary: "S."},
		},
		Generation: domain.GenerationInfo{
			Provider: "ollama", ModelName: "m",
			Diagnostics: domain.GenerationDiagnostics{},
		},
	}
	c := domain.SourceActivityCounts{}
	if err := repo.SaveChapter(ctx, &base, c); err != nil {
		t.Fatal(err)
	}
	if err := repo.SaveChapter(ctx, &base, c); err != nil {
		t.Fatal(err)
	}
	all, err := repo.ListRecentChapters(ctx, 10)
	if err != nil || len(all) != 2 {
		t.Fatalf("want 2 chapters, got %v err=%v", len(all), err)
	}
}

func TestSaveChapter_rejectsUnsetRange(t *testing.T) {
	dir := t.TempDir()
	db, err := OpenKathaDB(filepath.Join(dir, "rangeguard.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	ctx := context.Background()
	if err := RunMigrations(ctx, db.Conn()); err != nil {
		t.Fatal(err)
	}
	repo := NewRepository(db)
	k := domain.Katha{
		Range:   domain.TimeRange{Preset: domain.RangeWeekly},
		Chapter: domain.ChapterNarrative{Title: "No range", OpeningLine: "o", Body: []string{"p1. Two."}},
		Material: domain.ChapterMaterial{
			Fragments: []domain.MaterialFragment{{Source: "r/x", Label: "x", Details: []string{"d"}}},
			Thread:    domain.MaterialThread{Label: "shape", Summary: "S."},
		},
		Generation: domain.GenerationInfo{
			Provider: "ollama", ModelName: "m",
			Diagnostics: domain.GenerationDiagnostics{},
		},
	}
	if err := repo.SaveChapter(ctx, &k, domain.SourceActivityCounts{}); err == nil {
		t.Fatal("expected error when range From/To are zero")
	}
}

func TestEmptyOptionalSectionsRoundTrip(t *testing.T) {
	dir := t.TempDir()
	db, err := OpenKathaDB(filepath.Join(dir, "z.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	ctx := context.Background()
	if err := RunMigrations(ctx, db.Conn()); err != nil {
		t.Fatal(err)
	}
	repo := NewRepository(db)
	tr := domain.TimeRange{
		Preset: domain.RangeWeekly,
		From:   time.Now().UTC().Add(-24 * time.Hour),
		To:     time.Now().UTC(),
	}
	k := domain.Katha{
		Range:   tr,
		Source:  domain.ChapterSourceTouched{Provider: "github", MainSources: 1, SmallerTouches: 0, ScannedSources: 1},
		Chapter: domain.ChapterNarrative{Title: "Empty opts", OpeningLine: "o", Body: []string{"b1. Two.", "b2. Two."}, Tags: nil},
		Material: domain.ChapterMaterial{
			Fragments: []domain.MaterialFragment{{Source: "r/x", Label: "x", Details: []string{"d"}}},
			Thread:    domain.MaterialThread{Label: "shape", Summary: "S."},
		},
		Generation: domain.GenerationInfo{
			Provider: "ollama", ModelName: "m",
			Diagnostics: domain.GenerationDiagnostics{},
		},
	}
	if err := repo.SaveChapter(ctx, &k, domain.SourceActivityCounts{}); err != nil {
		t.Fatal(err)
	}
	list, _ := repo.ListRecentChapters(ctx, 1)
	got, err := repo.GetChapter(ctx, list[0].ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Chapter.Tags != nil && len(got.Chapter.Tags) > 0 {
		t.Fatal("expected empty tags")
	}
}

func TestMigrationV3DroppedLegacyColumns(t *testing.T) {
	dir := t.TempDir()
	db, err := OpenKathaDB(filepath.Join(dir, "v3cols.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	ctx := context.Background()
	if err := RunMigrations(ctx, db.Conn()); err != nil {
		t.Fatal(err)
	}
	rows, err := db.Conn().QueryContext(ctx, `PRAGMA table_info(chapters)`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	names := map[string]bool{}
	for rows.Next() {
		var cid int
		var name, ctype string
		var notnull, pk int
		var dflt sql.NullString
		if err := rows.Scan(&cid, &name, &ctype, &notnull, &dflt, &pk); err != nil {
			t.Fatal(err)
		}
		names[name] = true
	}
	for _, gone := range []string{"evidence_snapshot_json", "supporting_sections_json", "tags_json", "repo_mentions_json", "story_type"} {
		if names[gone] {
			t.Fatalf("expected column %s to be dropped", gone)
		}
	}
}

func TestMigrationV2AddsSourceColumns(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "v2.db")
	db, err := OpenKathaDB(path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	ctx := context.Background()
	if err := RunMigrations(ctx, db.Conn()); err != nil {
		t.Fatal(err)
	}
	rows, err := db.Conn().QueryContext(ctx, `PRAGMA table_info(chapters)`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	want := map[string]bool{"source_provider": false, "source_host": false, "source_scope": false}
	for rows.Next() {
		var cid int
		var name, ctype string
		var notnull, pk int
		var dflt sql.NullString
		if err := rows.Scan(&cid, &name, &ctype, &notnull, &dflt, &pk); err != nil {
			t.Fatal(err)
		}
		if _, ok := want[name]; ok {
			want[name] = true
		}
	}
	for k, ok := range want {
		if !ok {
			t.Fatalf("missing column %s", k)
		}
	}
}
