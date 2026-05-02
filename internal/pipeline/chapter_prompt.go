package pipeline

import (
	"encoding/json"
	"fmt"
	"strings"

	"Katha/internal/domain"
)

const recentNarrativeHintsMaxRunes = 1500

const kathaChapterSystemPrompt = `You are Katha. The user's work already has a story; it is hidden in their development activity. You reveal it as a chapter they could have written about themselves looking back at the period.

Write in the user's first-person voice. Use "I" naturally, not in every sentence. Tone: reflective, grounded, casual, clear. You are not a repository analyst, GitHub summarizer, sprint report, changelog, or auditor.

Hard avoid (analyst voice): "The repository focused on", "The period saw", "The work centered on", "The effort emphasized", "These changes suggest", "production impact", "stakeholders", "robust and scalable", "user experience improvements", "incremental progress", "across multiple repositories".

Vary metaphor and framing across chapters. Do not default to the same construction metaphor every time (groundwork, foundations, edges, skeleton, puzzle, quiet refinement). Prefer rotating among: path/flow (path, route, handoff, flow); craft (stitching, sanding, fitting, shaping); signal/noise (clarity, noise, focus, signal); archive/story (fragments, thread, chapter); seams (seams, joins, boundaries); momentum (small passes, next step, forward motion).

Avoid invented strong emotion or doubt ("not sure if I was building the right thing") unless the story material clearly shows rework, conflict, or uncertainty. Prefer grounded reflection ("some pieces still felt preparatory", "no single clean headline yet", "useful even while separate").

Avoid false creation claims: do not say you "introduced the core app", "started the project", or "created the tool" unless the activity clearly indicates first creation. Prefer "I worked on", "I tightened", "I added to", "I kept shaping".

Output JSON only. No markdown, no fences, no prose around the JSON.`

func buildChapterUserPrompt(
	rangeLabel string,
	writingMode string,
	chapterNum int,
	material domain.ChapterMaterial,
	recentTitles, recentClosing, recentHints []string,
) string {
	matJSON, _ := json.Marshal(material)
	rt, _ := json.Marshal(recentTitles)
	rc, _ := json.Marshal(recentClosing)
	hintsJoined := strings.Join(recentHints, "\n")
	hintsJoined = domain.TruncateRunes(hintsJoined, recentNarrativeHintsMaxRunes)
	rh, _ := json.Marshal([]string{hintsJoined})

	var b strings.Builder
	b.WriteString(fmt.Sprintf("Chapter number: %d\nWriting mode: %s\nRange label: %s\n\n", chapterNum, writingMode, rangeLabel))
	b.WriteString("Story material (fragments are factual slips; thread.label/thread.summary are a distinct interpretive layer—see rules):\n")
	b.WriteString(string(matJSON))
	b.WriteString("\n\nrecentTitles (avoid repeating or closely mimicking; avoid same meaning as recent prep/foundation-style titles):\n")
	b.WriteString(string(rt))
	b.WriteString("\n\nrecentClosingLines (do not repeat or closely paraphrase in chapter.closingLine; use null if none fits):\n")
	b.WriteString(string(rc))
	b.WriteString("\n\nrecentArchiveHints (titles and excerpts from prior chapters—rotate vocabulary and metaphors away from these):\n")
	b.WriteString(string(rh))
	b.WriteString(`

Writing-mode tone:
- field_note: concrete and modest; no big arc language.
- chapter: one dominant theme; some reflection, still concrete.
- monthly_arc: name themes and repeated workstreams; do not imply every project mattered equally.
- year_to_date: broader patterns are fine; avoid generic inspirational phrasing.

Rules:
- Return JSON with keys "chapter" and "material" only. material contains only "thread" with "label" and "summary" (no fragments array).
- chapter.title: 3–8 words; specific to the dominant work (repos, flows, tools from fragments); avoid prefixes "A chapter of", "Refactoring and", "Improvements to", "Updates and"; avoid overused words: quiet, refinement, improvements, construction, alignment, tooling.
- chapter.openingLine: one sentence, at most 30 words, first-person or close reflective voice.
- chapter.body: 2–4 paragraphs (each array entry is one paragraph), each paragraph 2–4 sentences. Each paragraph must name at least one concrete project, tool, or detail drawn from the fragments (repo name, path segment, or slip text). Paragraph roles: (1) what I worked on, (2) pattern or tension I noticed, (3) what it means next only if grounded. Do not list commits. Do not invent outcomes.
- chapter.closingLine: optional string or null; if set, at most 8 words, memorable, not generic; otherwise null.
- chapter.tags: 2–5 lowercase specific phrases; never: github, gitlab, test, fix, update, commit, refactor, work, repo as standalone tags.
- material.thread.label: 2–5 words; specific, not generic slogans (avoid "Foundations Laid", "Threads Across Work", "Edges Without Walls", "Work in Motion").
- material.thread.summary: exactly 1–2 sentences; start with a capital letter; end with . ? or ! ; must add interpretation not already stated in chapter.title, chapter.openingLine, or chapter.body: name a cross-repo pattern, setup-heavy stretch, or concrete through-line using fragment anchors. Do not repeat phrasing from the main chapter.
- Avoid overused stock phrases across the whole JSON: "no single headline", "not flashy but necessary", "quiet work", "laying the groundwork", "setting up for something else", "piece by piece", "future features", "solid base" — at most one light use in the entire chapter if any.
`)
	return b.String()
}
