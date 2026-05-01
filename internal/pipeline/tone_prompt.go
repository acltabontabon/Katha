package pipeline

import "strings"

// KathaFinalWritingToneInstruction is appended to Stage 3 final user prompts (verbatim product copy).
const KathaFinalWritingToneInstruction = `Write in Katha's fixed reflective tone. The entry should feel like a thoughtful engineer writing a private journal: grounded, human, lightly expressive, and readable. Explain what changed and why it mattered; connect related work when the evidence supports it, like a developer looking back on the period—not like a raw GitHub changelog or a generic corporate summary. Add personality only when it naturally supports the story. Do not force jokes, memes, or casual slang. Do not sound corporate or robotic.`

// narrativeSystemPrompt builds the Stage 3 (and narrative repair) system string with Katha's single reflective voice.
func narrativeSystemPrompt(base string, stageInstruction string) string {
	out := strings.TrimSpace(base)
	if stageInstruction != "" {
		out += "\n" + strings.TrimSpace(stageInstruction)
	}
	out += "\n" + fixedReflectiveToneDirective()
	return out
}

func fixedReflectiveToneDirective() string {
	return "Voice: Katha uses one fixed reflective journal tone—thoughtful, grounded in evidence, readable like a private engineering journal, lightly human, calm and intentional. Not corporate, not overly technical, not meme-heavy, not forced-funny. Subtle warmth and dry restrained humor are fine only when natural; prefer honest reflection and gentle self-awareness. Avoid slang piles, insults or blame, exaggerated drama, generic corporate summaries, robotic wording, and stiff performance-review prose.\n" +
		"Hard limits: no insults, slurs, or blaming people; no forced memes; personality must never bury facts. Prefer clarity over cleverness."
}
