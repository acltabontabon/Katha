package pipeline

import (
	"strings"
	"testing"
)

func TestDeterministicTitleFromSeed_twoThemes(t *testing.T) {
	t.Parallel()
	got := DeterministicTitleFromSeed(Stage3TitleSeed{
		TopRepo: "acltabontabon/Katha",
		Themes:  []string{"GitHub integration", "local AI generation"},
		Outcome: "moving from mock data to real GitHub-backed journal entries",
	})
	if !strings.HasPrefix(got, "Improving ") {
		t.Fatalf("expected theme-based title, got %q", got)
	}
	if !strings.Contains(strings.ToLower(got), "github") || !strings.Contains(strings.ToLower(got), "local") {
		t.Fatalf("expected both themes reflected, got %q", got)
	}
}

func TestDeterministicTitleFromSeed_repoAndTheme(t *testing.T) {
	t.Parallel()
	got := DeterministicTitleFromSeed(Stage3TitleSeed{
		TopRepo: "org/api",
		Themes:  []string{"auth hardening"},
		Outcome: "",
	})
	want := "api: Auth hardening"
	if got != want {
		t.Fatalf("got %q want %q", got, want)
	}
}

func TestStage3TitleSeed_hasMaterial(t *testing.T) {
	t.Parallel()
	if (Stage3TitleSeed{}).hasMaterial() {
		t.Fatal("empty seed should not have material")
	}
	if !(Stage3TitleSeed{Outcome: "x"}.hasMaterial()) {
		t.Fatal("outcome alone is material")
	}
}
