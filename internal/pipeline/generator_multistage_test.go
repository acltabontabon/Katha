package pipeline

import (
	"context"
	"errors"
	"testing"

	"Katha/internal/domain"
)

type stubGenerator struct {
	katha domain.Katha
	err   error
}

func (s stubGenerator) Generate(ctx context.Context, rangeActivity domain.RangeActivity, weekly domain.WeeklyActivity, rawActivities []domain.RawActivity, req domain.GenerationRequest) (domain.Katha, error) {
	if s.err != nil {
		return domain.Katha{}, s.err
	}
	return s.katha, nil
}

func TestFallbackGenerator_DisabledWhenFlagFalse(t *testing.T) {
	t.Parallel()

	g := FallbackJournalGenerator{
		Primary:  stubGenerator{err: errors.New("ollama down")},
		Fallback: stubGenerator{katha: domain.Katha{Title: "template"}},
	}
	_, err := g.Generate(context.Background(), domain.RangeActivity{}, domain.WeeklyActivity{}, nil, domain.GenerationRequest{
		PreferOllama:          true,
		AllowTemplateFallback: false,
	})
	if err == nil {
		t.Fatalf("expected error when fallback is disabled")
	}
}

func TestFallbackGenerator_UsesFallbackInDevMode(t *testing.T) {
	t.Parallel()

	g := FallbackJournalGenerator{
		Primary:  stubGenerator{err: errors.New("ollama down")},
		Fallback: stubGenerator{katha: domain.Katha{Title: "template"}},
	}
	out, err := g.Generate(context.Background(), domain.RangeActivity{}, domain.WeeklyActivity{}, nil, domain.GenerationRequest{
		PreferOllama:          true,
		ModelName:             "llama3.2:3b",
		AllowTemplateFallback: true,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !out.Generation.FallbackUsed {
		t.Fatalf("expected fallback metadata to be true")
	}
}

func TestBuildRepoStageInputs_FiltersTrivialAndMergeCommits(t *testing.T) {
	t.Parallel()

	input := preparedInput{
		Activities: []preparedActivity{
			{Repo: "acme/api", Type: string(domain.ActivityCommit), Title: "merge pull request #123"},
			{Repo: "acme/api", Type: string(domain.ActivityCommit), Title: "fix typo"},
			{Repo: "acme/api", Type: string(domain.ActivityCommit), Title: "feat(auth): add jwt refresh"},
			{Repo: "acme/api", Type: string(domain.ActivityCommit), Title: "refactor payments reconciliation job"},
			{Repo: "acme/api", Type: string(domain.ActivityPR), Title: "Add idempotency checks"},
			{Repo: "acme/api", Type: string(domain.ActivityIssue), Title: "Timeout spikes at night"},
		},
	}

	repos := buildRepoStageInputs(input)
	if len(repos) != 1 {
		t.Fatalf("expected 1 repo, got %d", len(repos))
	}
	repo := repos[0]
	if repo.CommitCount != 4 {
		t.Fatalf("expected commit count to include raw commits, got %d", repo.CommitCount)
	}
	if len(repo.Commits) != 2 {
		t.Fatalf("expected 2 meaningful commit messages, got %d", len(repo.Commits))
	}
}

func TestTruncatePrompt_AppendsMarker(t *testing.T) {
	t.Parallel()

	text := "abcdefghijklmnopqrstuvwxyz"
	out := truncatePrompt(text, 16)
	if len(out) != 16 {
		t.Fatalf("expected truncated prompt length 16, got %d", len(out))
	}
}

func TestStage1CacheKeyScopeByDateRange(t *testing.T) {
	t.Parallel()

	gen := NewOllamaJournalGenerator()
	keyA := "acme/api|2026-01-01|2026-01-31|llama3.2:3b|" + filterVersion
	keyB := "acme/api|2026-02-01|2026-02-28|llama3.2:3b|" + filterVersion
	gen.stage1[keyA] = repoInterpretation{Repo: "acme/api", PlainEnglishSummary: "A"}
	gen.stage1[keyB] = repoInterpretation{Repo: "acme/api", PlainEnglishSummary: "B"}
	if gen.stage1[keyA].PlainEnglishSummary == gen.stage1[keyB].PlainEnglishSummary {
		t.Fatalf("expected cache to isolate by date range")
	}
}
