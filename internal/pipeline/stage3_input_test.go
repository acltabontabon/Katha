package pipeline

import (
	"encoding/json"
	"strings"
	"testing"

	"Katha/internal/domain"
)

func TestCompactStage3PayloadForBudget(t *testing.T) {
	var prep preparedInput
	prep.DateRange.From = "2026-01-01"
	prep.DateRange.To = "2026-01-31"
	prep.ActivitySummary.Total = 120
	prep.ActivitySummary.Commits = 100
	prep.ActivitySummary.PRs = 5
	prep.ActivitySummary.Issues = 10
	prep.ActivitySummary.RepoSize = 12
	for i := 0; i < 8; i++ {
		prep.TopRepositories = append(prep.TopRepositories, struct {
			Repo          string `json:"repo"`
			ActivityCount int    `json:"activityCount"`
		}{
			Repo:          "org/repo-" + string(rune('A'+i)),
			ActivityCount: 50 - i,
		})
	}
	var stage1 []repoInterpretation
	for i := 0; i < 8; i++ {
		ev := make([]string, 12)
		for j := range ev {
			ev[j] = strings.Repeat("x", 120) + " commit " + string(rune('0'+j%10))
		}
		stage1 = append(stage1, repoInterpretation{
			Repo:                prep.TopRepositories[i].Repo,
			PlainEnglishSummary: strings.Repeat("summary ", 200),
			Themes:              []string{"t1", "t2"},
			Evidence:            ev,
		})
	}
	var stage2 crossRepoSynthesis
	stage2.PeriodSummary = strings.Repeat("period ", 2000)
	stage2.DominantThemes = []string{"a", "b", "c", "d", "e", "f", "g", "h", "i", "j"}
	for i := 0; i < 6; i++ {
		for j := 0; j < 8; j++ {
			stage2.KeyMoments = append(stage2.KeyMoments, strings.Repeat("m", 80))
		}
	}
	jsonBudget := 800
	raw, ev, topN, before, after := compactStage3PayloadForBudget(prep, stage1, stage2, jsonBudget)
	if len(raw) > jsonBudget {
		t.Fatalf("payload len=%d want <= %d", len(raw), jsonBudget)
	}
	if topN > 5 {
		t.Fatalf("topN=%d want <=5", topN)
	}
	if ev > 6 {
		t.Fatalf("evidence lines=%d want <=6", ev)
	}
	if before <= after {
		t.Fatalf("expected compaction shrink: before=%d after=%d", before, after)
	}
}

func TestBuildStoryHookSeed_ReposByActivityAndSignals(t *testing.T) {
	t.Parallel()
	var prep preparedInput
	prep.TopRepositories = []struct {
		Repo          string `json:"repo"`
		ActivityCount int    `json:"activityCount"`
	}{
		{Repo: "low/activity", ActivityCount: 3},
		{Repo: "high/activity", ActivityCount: 40},
	}
	prep.Activities = []preparedActivity{
		{Type: string(domain.ActivityCommit), Title: "feat: add GenerationLoadingCard for slow paths"},
		{Type: string(domain.ActivityCommit), Title: "refactor: tidy imports across pipeline"},
		{Type: string(domain.ActivityIssue), Title: "noise"},
	}
	var stage2 crossRepoSynthesis
	stage2.DominantThemes = []string{"UI improvements", "initial setup"}
	seed := BuildStoryHookSeed(prep, stage2, nil)
	if seed.PrimaryRepo != "high/activity" {
		t.Fatalf("primaryRepo=%q want high/activity", seed.PrimaryRepo)
	}
	if seed.SecondaryRepo != "low/activity" {
		t.Fatalf("secondaryRepo=%q want low/activity", seed.SecondaryRepo)
	}
	if len(seed.Themes) == 0 {
		t.Fatal("expected themes from stage2")
	}
	if len(seed.Signals) < 1 {
		t.Fatal("expected at least one commit signal")
	}
}

func TestStoryHookSeedJSON_Bounded(t *testing.T) {
	t.Parallel()
	seed := StoryHookSeed{
		PrimaryRepo:   strings.Repeat("a/", 30) + "repo",
		SecondaryRepo: "b/secondary",
		Themes:        []string{strings.Repeat("theme ", 20), "t2"},
		Signals:       []string{"one", "two", "three"},
	}
	j := seed.StoryHookSeedJSON()
	if len(j) > storyHookSeedMaxJSONChars {
		t.Fatalf("seed JSON len=%d want <= %d", len(j), storyHookSeedMaxJSONChars)
	}
	var m map[string]interface{}
	if err := json.Unmarshal([]byte(j), &m); err != nil {
		t.Fatalf("invalid JSON: %v", err)
	}
}

func TestFormatStoryHookPromptBlock_IncludesRepoAndThemes(t *testing.T) {
	t.Parallel()
	seed := StoryHookSeed{
		PrimaryRepo: "acltabontabon/litmus-project",
		Themes:      []string{"UI improvements", "initial setup"},
		Signals:     []string{"refactored imports"},
	}
	block := FormatStoryHookPromptBlock(seed)
	if !strings.Contains(block, "acltabontabon/litmus-project") {
		t.Fatalf("missing exact repo in block: %q", block)
	}
	if !strings.Contains(block, "UI improvements") {
		t.Fatalf("missing theme in constraint: %q", block)
	}
	if len(block) > storyHookPromptBlockMax+4 { // allow ellipsis rune + …
		t.Fatalf("block len=%d want <= %d+ellipsis", len(block), storyHookPromptBlockMax)
	}
}

func TestFormatStoryHookPromptBlock_EmptyPrimary(t *testing.T) {
	t.Parallel()
	if s := FormatStoryHookPromptBlock(StoryHookSeed{Themes: []string{"x"}}); s != "" {
		t.Fatalf("expected empty block without primary repo, got %q", s)
	}
}
