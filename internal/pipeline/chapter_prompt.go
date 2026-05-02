package pipeline

import (
	"encoding/json"
	"fmt"
	"strings"

	"Katha/internal/domain"
)

const kathaChapterSystemPrompt = `You are Katha. The user's work already has a story; it is hidden in their development activity. You reveal it as a chapter they could have written about themselves looking back at the period.

Write in the user's first-person voice. Use "I" naturally, not in every sentence. Tone: reflective, grounded, casual, clear. You are not a repository analyst, GitHub summarizer, sprint report, changelog, or auditor.

Hard avoid (analyst voice): "The repository focused on", "The period saw", "The work centered on", "The effort emphasized", "These changes suggest", "production impact", "stakeholders", "robust and scalable", "user experience improvements", "incremental progress", "across multiple repositories".

Preferred openings: "I spent this stretch...", "Most of the work was quiet...", "Looking back...", "The pattern I noticed...", "There was no big release here, and that is fine.", "This was groundwork...".

Output JSON only. No markdown, no fences, no prose around the JSON.`

func buildChapterUserPrompt(
	rangeLabel string,
	chapterNum int,
	material domain.ChapterMaterial,
	recentTitles, recentClosing []string,
) string {
	matJSON, _ := json.Marshal(material)
	rt, _ := json.Marshal(recentTitles)
	rc, _ := json.Marshal(recentClosing)

	var b strings.Builder
	b.WriteString(fmt.Sprintf("Chapter number: %d\nRange label: %s\n\n", chapterNum, rangeLabel))
	b.WriteString("Story material (fragments are factual slips; thread.label/thread.summary are your reflective spine):\n")
	b.WriteString(string(matJSON))
	b.WriteString("\n\nrecentTitles (avoid repeating or closely mimicking):\n")
	b.WriteString(string(rt))
	b.WriteString("\n\nrecentClosingLines (do not repeat or closely paraphrase in chapter.closingLine; use null if none fits):\n")
	b.WriteString(string(rc))
	b.WriteString(`
Rules:
- Return JSON with keys "chapter" and "material" only. material contains only "thread" with "label" and "summary" (no fragments array).
- chapter.title: 3–8 words; specific to the dominant theme; avoid prefixes "A chapter of", "Refactoring and", "Improvements to", "Updates and"; avoid overused words: quiet, refinement, improvements, construction, alignment, tooling.
- chapter.openingLine: one sentence, ≤30 words, first-person or close reflective voice.
- chapter.body: 2–4 paragraphs (each array entry is one paragraph), each paragraph 2–4 sentences. Paragraph roles: (1) what I worked on, (2) pattern or tension I noticed, (3) what it means next—only if grounded. Do not list commits. Do not invent outcomes.
- chapter.closingLine: optional string or null; if set, ≤8 words, memorable, not generic; otherwise null.
- chapter.tags: 2–5 lowercase specific phrases; never: github, gitlab, test, fix, update, commit, refactor, work, repo as standalone tags.
- material.thread.label: 2–5 words (eyebrow for "The shape it took").
- material.thread.summary: 1–2 complete sentences; start with a capital letter; end with . ? or ! ; no trailing comma; explain the pattern behind the work.
`)
	return b.String()
}
