package sqlite

import (
	"context"
	"database/sql"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"Katha/internal/domain"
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
	if v != 2 {
		t.Fatalf("expected 2 migrations, got %d", v)
	}
	if err := RunMigrations(ctx, db.Conn()); err != nil {
		t.Fatal(err)
	}
	if err := db.Conn().QueryRowContext(ctx, `SELECT COUNT(*) FROM schema_migrations`).Scan(&v); err != nil {
		t.Fatal(err)
	}
	if v != 2 {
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
		ID:        "katha-from-generator",
		Title:     "Refactoring and Benchmarking Effort",
		Range:     tr,
		StoryType: "focused_chapter",
		Summary:   "s", Opening: "o",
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
	if err != nil || got.Title != k.Title {
		t.Fatalf("get by k.ID: err=%v title=%q", err, got.Title)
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
		Title:           "Hello",
		Range:           tr,
		StoryType:       "focused_chapter",
		StoryParagraphs: []string{"p1"},
		Tags:            []string{"a"},
		Summary:         "s",
		Opening:         "o",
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
	if err != nil || got.Title != "Hello" || len(got.StoryParagraphs) != 1 {
		t.Fatalf("get: %v %+v", err, got)
	}
	titles, err := repo.RecentChapterTitles(ctx, 5)
	if err != nil || len(titles) != 1 || titles[0] != "Hello" {
		t.Fatalf("titles: %v %v", err, titles)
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
		Title: "T", Range: tr, StoryType: "short_note", Summary: "s", Opening: "o",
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
		Title: "Empty opts", Range: tr, StoryType: "short_note",
		Summary: "s", Opening: "o",
		Tags: nil, RepoMentions: nil, Highlights: nil,
		ProblemsSolved: nil, Learnings: nil, FrictionPoints: nil,
		NextChapter: nil, NotesForLater: nil, PerformanceReviewNotes: nil,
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
	if got.Tags != nil && len(got.Tags) > 0 {
		t.Fatal("expected empty tags")
	}
}

func TestEvidenceSnapshotNoSecrets(t *testing.T) {
	dir := t.TempDir()
	db, err := OpenKathaDB(filepath.Join(dir, "sec.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	ctx := context.Background()
	if err := RunMigrations(ctx, db.Conn()); err != nil {
		t.Fatal(err)
	}
	repo := NewRepository(db)
	tr := domain.TimeRange{Preset: domain.RangeWeekly, From: time.Now(), To: time.Now()}
	k := domain.Katha{
		Title: "x", Range: tr, StoryType: "short_note", Summary: "s", Opening: "o",
		Evidence: []domain.EvidenceItem{
			{Label: "c1", Repo: "r/a", Type: "commit", URL: "https://github.com/r/a/commit/abc"},
		},
		TopProjects: []domain.TopProject{{Repo: "r/a"}},
		Generation: domain.GenerationInfo{
			Provider: "ollama", ModelName: "m",
			Diagnostics: domain.GenerationDiagnostics{},
		},
	}
	if err := repo.SaveChapter(ctx, &k, domain.SourceActivityCounts{}); err != nil {
		t.Fatal(err)
	}
	var ej sql.NullString
	row := db.Conn().QueryRowContext(ctx, `SELECT evidence_snapshot_json FROM chapters LIMIT 1`)
	if err := row.Scan(&ej); err != nil {
		t.Fatal(err)
	}
	s := ej.String
	for _, bad := range []string{"github_pat", "ghp_", "token", "Bearer "} {
		if strings.Contains(strings.ToLower(s), strings.ToLower(bad)) {
			t.Fatalf("unexpected secret marker %q in %s", bad, s)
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
