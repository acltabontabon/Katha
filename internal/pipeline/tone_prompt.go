package pipeline

import (
	"strings"

	"Katha/internal/domain"
)

// narrativeSystemPrompt builds the Stage 3 (and narrative repair) system string:
// base writer brief, stage-specific instruction, then a compact tone directive.
func narrativeSystemPrompt(base string, stageInstruction string, tone domain.ToneMode) string {
	t := domain.NormalizeTone(string(tone))
	out := strings.TrimSpace(base)
	if stageInstruction != "" {
		out += "\n" + strings.TrimSpace(stageInstruction)
	}
	out += "\n" + toneDirective(t)
	return out
}

func toneDirective(t domain.ToneMode) string {
	shared := "Hard limits: no insults, slurs, or blaming people; no forced memes or slang piles; personality must never bury facts. Prefer clarity over cleverness."
	switch t {
	case domain.ToneReflective:
		return "Tone reflective: allow a slightly more introspective voice—honest about time spent understanding vs fixing, tensions, surprises—while staying evidence-led and professional.\n" + shared
	case domain.ToneCasual:
		return "Tone casual: relaxed professional—natural phrasing, mild self-awareness where it fits; still crisp and readable, not chatty.\n" + shared
	case domain.TonePlayful:
		return "Tone playful: dry wit or a gentle honest aside is fine when effortless; stay respectful and grounded; at most one light touch per paragraph if it fits the beat.\n" + shared
	default:
		return "Tone clear: default. Plain, readable, professional; a touch of human warmth is fine; skip wit unless it comes naturally.\n" + shared
	}
}
