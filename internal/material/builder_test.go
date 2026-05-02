package material

import (
	"strings"
	"testing"
	"time"

	"github.com/acltabontabon/katha/internal/domain"
)

func TestBuildChapterMaterial_GroupsByRepoAndCountsSources(t *testing.T) {
	now := time.Now().UTC()
	ra := domain.RangeActivity{
		Range: domain.TimeRange{
			Preset: domain.RangeWeekly,
			From:   now.Add(-7 * 24 * time.Hour),
			To:     now,
		},
		Activities: []domain.NormalizedActivity{
			{Repo: "acme/api", Kind: domain.ActivityCommit, Summary: "ship rate limiting for public endpoints"},
			{Repo: "acme/api", Kind: domain.ActivityCommit, Summary: "tighten validation on checkout session"},
			{Repo: "acme/web", Kind: domain.ActivityPR, Summary: "dashboard shows usage trends clearly"},
		},
	}
	mat, src := BuildChapterMaterial(ra, "github")
	if src.Provider != "github" {
		t.Fatalf("provider %q", src.Provider)
	}
	if src.ScannedSources != 2 {
		t.Fatalf("ScannedSources=%d want 2", src.ScannedSources)
	}
	if len(mat.Fragments) < 1 {
		t.Fatalf("expected at least one fragment, got %d", len(mat.Fragments))
	}
	if mat.Thread.Label == "" || mat.Thread.Summary == "" {
		t.Fatalf("thread should be populated: %#v", mat.Thread)
	}
}

func TestNormalizeFragmentPhrase(t *testing.T) {
	cases := []struct {
		in, want string
	}{
		{"add setup wizard with", "Setup Wizard"},
		{"add github integration with", "GitHub Integration"},
		{"introduce core katha app", "Core Katha App"},
		{"add bootstrapper for ollama", "Bootstrapper For Ollama"},
		{"add readme and placeholders", "README Placeholders"},
		{"add sftp service and", "SFTP Service"},
		{"add key management encryption", "Key Management Encryption"},
	}
	for _, tc := range cases {
		got := normalizeFragmentPhrase(tc.in)
		if got != tc.want {
			t.Fatalf("normalizeFragmentPhrase(%q)=%q want %q", tc.in, got, tc.want)
		}
	}
	if normalizeFragmentPhrase("add x") != "" {
		t.Fatal("expected empty for too-short remainder")
	}
	if strings.Contains(normalizeFragmentPhrase("add thing with"), "with") {
		t.Fatal("trailing with should be stripped")
	}
}
