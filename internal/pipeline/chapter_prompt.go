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
	b.WriteString("Story material (fragments are factual slips; chapter.carryForward is a short grounded note after the chapter—plain language, evidence, optional next thread and takeaway—see rules):\n")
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
- Return JSON with key "chapter" only. Do not include a material object.
- chapter.title: 3–8 words; specific to the dominant work (repos, flows, tools from fragments); avoid prefixes "A chapter of", "Refactoring and", "Improvements to", "Updates and"; avoid overused words: quiet, refinement, improvements, construction, alignment, tooling.
- chapter.openingLine: one sentence, at most 30 words, first-person or close reflective voice.
- chapter.body: 2–4 paragraphs (each array entry is one paragraph), each paragraph 2–4 sentences. Each paragraph must name at least one concrete project, tool, or detail drawn from the fragments (repo name, path segment, or slip text). Paragraph roles: (1) what I worked on, (2) pattern or tension I noticed, (3) what it means next only if grounded. Do not list commits. Do not invent outcomes.
- chapter.closingLine: optional string or null; if set, at most 8 words, memorable, not generic; otherwise null.
- chapter.tags: 2–5 lowercase specific phrases; never: github, gitlab, test, fix, update, commit, refactor, work, repo as standalone tags.
- chapter.carryForward.summary (required): exactly 1–2 sentences; prefer 1; start with a capital letter; end with . ? or ! ; plain reusable description of what happened in this period; name concrete work from fragments; do not repeat phrasing from chapter.title, openingLine, or body; avoid generic lines like "I worked on improvements."; do NOT put reflection or caveats here (move those to takeaway)—avoid hedging like "some pieces still felt preparatory", "but the structure was solid enough", "it kept moving forward", "no single clean headline yet"; avoid corporate filler (improved user experience, streamlined workflows, robust and scalable, stakeholder impact, enhanced productivity, significant improvements, overall usability, reusable summary, continuous improvement, vague "enhanced usability" phrasing). Good: "I extended the Litmus graph view modes and aligned the dependencies needed for the service-based approach."
- chapter.carryForward.talkingPoints (optional): `)
	b.WriteString(carryForwardTalkingPointsRule(writingMode))
	b.WriteString(`; omit the array or use [] unless each line adds something clearly beyond carryForward.summary. Prefer []. If present: one short sentence each; concrete; no padding; no fake production or business impact unless the chapter body clearly supports it; prefer grounded verbs (reviewed, tightened, added, started, cleaned up, made clearer) over vague uplift.
- chapter.carryForward.evidence (optional): omit or [] if none. When present, each label and item must come from material.fragments only—group, merge, or lightly rephrase slip text; do not invent work or repos; items are not raw commit messages; preserve identifiers and proper names (WritingToneType, TimeRangeTabs, GitHub, GitLab, Ollama, SFTP, S3, JSON, LocalStack, Katha). Labels: exactly 2–4 words; clean noun phrase; natural casing (not title-case soup); reject malformed labels like "Team service-based", "Functionality implementation", "Components update", "Work changes"; prefer "Graph view modes", "Service-based structure", "Local/service boundary", "Dependency alignment", "Setup flow", "Source connection". Items: exactly 2–5 words each; prefer nouns over verbs; do not begin items with Added, Ensured, Checked, Aligned, Updated, Made, Implemented, Refactored, Introduced, Created; never sentence fragments or commit prose; prefer "new graph modes", "dependency alignment", "local/service interaction", "component boundaries", "setup cleanup".
- chapter.carryForward.takeaway (optional): omit or "" if none. When set: one sentence; what became clearer; grounded, not motivational; avoid empty abstractions like "shared signal", "careful separation", or "pattern of setup-heavy tasks" unless tied to a concrete outcome from the chapter.
- chapter.carryForward.nextThread (optional): omit or "" if none. When set: one sentence; specific and concrete; name the actual next focus (boundary, alignment, mode, gap); not Jira-speak ("Continue improving the system"); ban vague phrases like "local enhancements", "improve the system", "continue refinement". Good: "Tighten the local/service boundary and finish the dependency alignment."
- Avoid overused stock phrases across the whole JSON: "no single headline", "not flashy but necessary", "quiet work", "laying the groundwork", "setting up for something else", "piece by piece", "future features", "solid base" — at most one light use in the entire chapter if any.
`)
	return b.String()
}

func carryForwardTalkingPointsRule(writingMode string) string {
	switch writingMode {
	case "field_note":
		return "at most 2 strings"
	case "monthly_arc", "year_to_date":
		return "at most 4 strings"
	default:
		return "at most 3 strings (chapter mode)"
	}
}
