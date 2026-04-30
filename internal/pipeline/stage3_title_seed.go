package pipeline

import (
	"encoding/json"
	"fmt"
	"strings"
	"unicode"
)

// Stage3TitleSeed is compact evidence for a theme-based title (from Stage 2 + top repo).
type Stage3TitleSeed struct {
	TopRepo string   `json:"topRepo"`
	Themes  []string `json:"themes"`
	Outcome string   `json:"outcome"`
}

func (s Stage3TitleSeed) hasMaterial() bool {
	if strings.TrimSpace(s.TopRepo) != "" {
		return true
	}
	for _, t := range s.Themes {
		if strings.TrimSpace(t) != "" {
			return true
		}
	}
	return strings.TrimSpace(s.Outcome) != ""
}

// BuildStage3TitleSeed derives a small JSON-friendly seed before Stage 3.
func BuildStage3TitleSeed(stage2 crossRepoSynthesis, prepared preparedInput) Stage3TitleSeed {
	var out Stage3TitleSeed
	if len(prepared.TopRepositories) > 0 {
		out.TopRepo = strings.TrimSpace(prepared.TopRepositories[0].Repo)
	}
	out.Themes = capStrings(stage2.DominantThemes, 2, 72)
	out.Outcome = strings.TrimSpace(extractOutcomeSnippet(stage2.PeriodSummary))
	if out.Outcome == "" {
		out.Outcome = strings.TrimSpace(truncateRunes(stage2.PeriodSummary, 140))
	}
	return out
}

// TitleSeedJSON returns compact JSON for the Stage 3 user prompt.
func (s Stage3TitleSeed) TitleSeedJSON() string {
	b, err := json.Marshal(s)
	if err != nil {
		return "{}"
	}
	return string(b)
}

// DeterministicTitleFromSeed builds a concrete, theme-based title from known signals.
// This is post-processing from evidence, not a canned story template.
func DeterministicTitleFromSeed(seed Stage3TitleSeed) string {
	themes := make([]string, 0, 2)
	for _, t := range seed.Themes {
		t = strings.TrimSpace(t)
		if t == "" {
			continue
		}
		themes = append(themes, sentenceCaseTheme(t))
		if len(themes) >= 2 {
			break
		}
	}
	repoShort := shortRepoDisplayName(seed.TopRepo)
	outcome := strings.TrimSpace(seed.Outcome)
	outcome = truncateRunes(outcome, 72)

	switch {
	case len(themes) >= 2:
		return fmt.Sprintf("Improving %s and %s", themes[0], themes[1])
	case len(themes) == 1 && repoShort != "":
		return fmt.Sprintf("%s: %s", repoShort, themes[0])
	case len(themes) == 1:
		return fmt.Sprintf("Refining %s", themes[0])
	case repoShort != "" && outcome != "":
		return fmt.Sprintf("%s — %s", repoShort, outcome)
	case repoShort != "":
		return fmt.Sprintf("Work in %s this period", repoShort)
	case outcome != "":
		return sentenceCaseTheme(outcome)
	default:
		return ""
	}
}

func shortRepoDisplayName(full string) string {
	full = strings.TrimSpace(full)
	if full == "" {
		return ""
	}
	if i := strings.LastIndex(full, "/"); i >= 0 && i+1 < len(full) {
		return strings.TrimSpace(full[i+1:])
	}
	return full
}

func sentenceCaseTheme(s string) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return ""
	}
	runes := []rune(s)
	runes[0] = unicode.ToUpper(runes[0])
	return string(runes)
}
