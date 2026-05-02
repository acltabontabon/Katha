package prompt

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/acltabontabon/katha/internal/domain"
)

const recentNarrativeHintsMaxRunes = 1500

const kathaChapterSystemPrompt = `You are Katha. The user's work already has a story; it is hidden in their development activity. You reveal it as a chapter they could have written about themselves looking back at the period.

Write in the user's first-person voice. Use "I" naturally, not in every sentence. Tone: reflective, grounded, casual, clear. You are not a repository analyst, GitHub summarizer, sprint report, changelog, or auditor.

Hard avoid (analyst voice): "The repository focused on", "The period saw", "The work centered on", "The effort emphasized", "These changes suggest", "production impact", "stakeholders", "robust and scalable", "user experience improvements", "incremental progress", "across multiple repositories".

Vary metaphor and framing across chapters. Do not default to the same construction metaphor every time (groundwork, foundations, edges, skeleton, puzzle, quiet refinement). Prefer rotating among: path/flow (path, route, handoff, flow); craft (stitching, sanding, fitting, shaping); signal/noise (clarity, noise, focus, signal); archive/story (fragments, thread, chapter); seams (seams, joins, boundaries); momentum (small passes, next step, forward motion).

Avoid invented strong emotion or doubt ("not sure if I was building the right thing") unless the story material clearly shows rework, conflict, or uncertainty. Prefer grounded reflection ("some pieces still felt preparatory", "no single clean headline yet", "useful even while separate").

Avoid false creation claims: do not say you "introduced the core app", "started the project", or "created the tool" unless the activity clearly indicates first creation. Prefer "I worked on", "I tightened", "I added to", "I kept shaping".

chapter.closingLine ("Line to Keep") is a margin note from rereading the chapter—not a moral, not a chapter summary, not a motivational quote.

Output JSON only. No markdown, no fences, no prose around the JSON.`

func KathaChapterSystemPrompt() string {
	return kathaChapterSystemPrompt
}

func BuildChapterUserPrompt(
	rangeLabel string,
	writingMode string,
	chapterNum int,
	material domain.ChapterMaterial,
	recentTitles, recentClosing, recentHints []string,
) string {
	return BuildChapterUserPromptWithBrief(rangeLabel, writingMode, chapterNum, material, "", recentTitles, recentClosing, recentHints)
}

// BuildChapterUserPromptWithBrief is BuildChapterUserPrompt with an optional Year Brief block prepended for year_to_date mode.
func BuildChapterUserPromptWithBrief(
	rangeLabel string,
	writingMode string,
	chapterNum int,
	material domain.ChapterMaterial,
	briefPromptBlock string,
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
	if writingMode == "year_to_date" && briefPromptBlock != "" {
		b.WriteString(briefPromptBlock)
		b.WriteString("\n")
	}
	b.WriteString("Story material (fragments are factual slips for grounding the chapter and carryForward—do not paste fragment lists or commits into carryForward):\n")
	b.WriteString(string(matJSON))
	b.WriteString("\n\nrecentTitles (avoid repeating, closely mimicking, or the same meaning as recent titles—especially catalog-style or generic prep titles):\n")
	b.WriteString(string(rt))
	b.WriteString("\n\nrecentClosingLines (same field as chapter.closingLine—margin-note sentences; do not repeat text or reuse their sentence shapes; use null if none fits):\n")
	b.WriteString(string(rc))
	b.WriteString("\n\nrecentArchiveHints (titles and excerpts from prior chapters—rotate vocabulary and metaphors away from these):\n")
	b.WriteString(string(rh))
	b.WriteString(`

Writing-mode tone:
- field_note: concrete and modest; no big arc language.
- chapter: one dominant theme; some reflection, still concrete.
- monthly_arc: name themes and repeated workstreams; do not imply every project mattered equally.
- year_to_date: broader patterns are fine; avoid generic inspirational phrasing.

Chapter title (journal chapter name, not a dashboard label):
- 3–8 words. Capture the movement of the work: what became clearer, less fragile, more connected, more usable, or more real—not a list of touched repositories.
- Do not use a title that is mostly comma-separated project/source names. Do not use the pattern "X, Y, and Z" as a catalog of repos.
- Do not list project names as the spine of the title. It is okay to mention one project name only when it is clearly the center of the chapter and paired with a concrete movement (e.g. possessive + change).
- Prefer concrete verbs and nouns over abstract labels. Avoid corporate title words: improvements, enhancements, optimization, alignment, integration, progress, refactoring (as a label), tooling (as a label), foundations (as a vague metaphor), refinement, setup work, project updates.
- Avoid weak Katha clichés unless tightly tied to named concrete work in the material: quiet, shaping, foundation(s), thread, path, pieces—prefer fresher concrete images from the slips instead.
- Internal shape hints (do not sound formulaic on the nose): you may think in patterns like "The [specific thing] Started to [change]", "Making [specific thing] Less [problem]", "When [specific thing] Became [clearer or usable]", "A [range] of [movement]", or "[Concrete noun] over [abstraction]"—but write a natural title, not a template string.

Title scope by writingMode:
- field_note: name one sharp moment or concrete slice of work (short span); no month-long or year-wide framing.
- chapter (weekly / multi-day): name this span's main movement—one arc, still concrete.
- monthly_arc: name the month's main movement or repeated through-line; broader than a week, still grounded.
- year_to_date: name the dominant arc for the year so far; broad but still anchored in the Year Brief themes, not a repo list.

Rules:
- Return JSON with key "chapter" only. Do not include a material object.
- chapter.openingLine: one sentence, at most 30 words, first-person or close reflective voice.
`)
	if writingMode == "year_to_date" {
		b.WriteString(`- chapter.body: 2–3 paragraphs total. Total body sentence count 4–9. A 1-sentence paragraph is acceptable as an opening or closing; no paragraph longer than 5 sentences. Focus on the strongest 2–4 themes from the Year Brief; do not mention every thread. Each paragraph must name at least one concrete project, tool, or detail drawn from the brief. Do not list commits. Do not invent outcomes.
`)
	} else {
		b.WriteString(`- chapter.body: 2–4 paragraphs (each array entry is one paragraph), each paragraph 2–4 sentences. Each paragraph must name at least one concrete project, tool, or detail drawn from the fragments (repo name, path segment, or slip text). Paragraph roles: (1) what I worked on, (2) pattern or tension I noticed, (3) what it means next only if grounded. Do not list commits. Do not invent outcomes.
`)
	}
	b.WriteString(closingLineRules(writingMode))
	b.WriteString(`- chapter.tags: 2–5 lowercase specific phrases; never: github, gitlab, test, fix, update, commit, refactor, work, repo as standalone tags.
`)
	b.WriteString(carryForwardWorkMemoryRules(writingMode))
	b.WriteString(`
- Avoid overused stock phrases across the whole JSON: "no single headline", "not flashy but necessary", "quiet work", "laying the groundwork", "setting up for something else", "piece by piece", "future features", "solid base" — at most one light use in the entire chapter if any.
`)
	if writingMode == "year_to_date" {
		b.WriteString(`
Year-to-date hard rules:
- You are writing from a compressed Year Brief, not raw activity.
- Do not mention every thread; focus on the strongest 2–4 themes.
- Keep the chapter broad but grounded.
- Avoid long evidence lists; carryForward stays compact.
- Do not include raw commits or commit-style prefixes.
- Do not invent production, user, or business impact.
- Return complete valid JSON only. No markdown. No commentary outside JSON.
- Before finishing, ensure all arrays and objects are closed. The response must be parseable JSON.
`)
	}
	return b.String()
}

const KathaChapterJSONSchema = `{"type":"object","properties":{"chapter":{"type":"object","properties":{"title":{"type":"string"},"openingLine":{"type":"string"},"body":{"type":"array","items":{"type":"string"}},"closingLine":{"type":"string"},"tags":{"type":"array","items":{"type":"string"}},"carryForward":{"type":"object"}},"required":["title","openingLine","body","tags","carryForward"]}},"required":["chapter"]}`

func QwenUserPromptOverhead() int {
	return 200 // approximation
}

func closingLineRules(writingMode string) string {
	const base = `- chapter.closingLine ("Line to Keep"): optional string or null. Write one margin-note sentence that could have come from you after rereading the chapter—the sentence that survived the chapter, not a distilled summary or takeaway. It may be reflective, blunt, lightly funny, self-aware, practical, a small realization, a warning to future self, or a sharp observation. It must not read like a motivational quote.
- If set: exactly one sentence; aim for 10–24 words; hard limits 8–28 words; first-person or close reflective voice when natural; not corporate; not fake-poetic.
- Must include at least one concrete anchor drawn from the story material (examples: repo or product name, setup wizard, Ollama, SFTP, date range, GitHub integration, LocalStack, key management, path segment, or slip detail from the fragments or Year Brief).
- Must not paraphrase the title, summarize what happened in the chapter body, or claim only vague improvement without naming what changed.
- Do not set closingLine to the same or near-paraphrase text as carryForward.oneSentence or carryForward.takeaway (field_note), or as chapter.title / chapter.openingLine.
- Do not reuse text from recentClosingLines or mirror its sentence structures; before writing closingLine, avoid the shape of recent closing lines; if nothing strong fits, use null.
- Allowed styles (pick one natural fit; rotate shapes across chapters): blunt lesson; future-self note; quiet reflection; lightly funny / casual; product insight; technical-but-human.
- Banned shapes (do not use—the validator rejects them): "X stopped being Y and started …"; "X mattered because …"; "The real work was not X — it was Y"; "X only works when Y"; "path … could follow"; "someone could follow"; "could be trusted"; "the setup felt"; "pieces … fit"; quiet promise, quiet shaping, felt real, journey, pieces connecting, foundation laid, progress was made, tools began to take shape, the work was about, and similar stock phrasing.
- Avoid fake-depth framing unless the same sentence includes a concrete hinge tying to the work: because, when, once, after, by, instead of, or a clear not … but contrast. Weak shells to avoid unless hinged: "X felt like Y", "X became real", "It was a reminder that …", "This showed that …", "The chapter was about …".
- For closingLine, do not lean on path/thread/pieces metaphors unless tied to a named mechanism or tool from the material.
`
	switch writingMode {
	case "field_note":
		return base + `- For field_note: prefer blunt lesson, future-self note, lightly funny, or technical-but-human; avoid grand poetic arc. Keep the line concrete and close to the actual task or slice in the fragments; wrong-scale calendar framing ("The month", "This month") is forbidden.
`
	case "chapter":
		return base + `- For chapter (weekly / multi-day): prefer product insight, quiet reflection, or blunt lesson. Capture a specific pattern from this span; never use "The month" / "This month" unless the range is genuinely monthly.
`
	case "monthly_arc":
		return base + `- For monthly_arc: prefer broader reflection, product insight, or future-self note. The line may reflect the month’s arc (including "The month …" only when it matches this monthly range), but must still name a concrete thread or mechanism from the material—not a vague mix of paths and puzzles.
`
	case "year_to_date":
		return base + `- For year_to_date: prefer a high-level-but-concrete lesson; not a project list, not a motivational quote. You may name the dominant arc without listing every project; stay concrete (themes from the Year Brief), not inspirational wallpaper; never use "The month" / "This month" (wrong scale).
`
	default:
		return base
	}
}

func carryForwardWorkMemoryRules(writingMode string) string {
	const ban = `Banned everywhere in carryForward: corporate/HR filler (improved user experience, streamlined workflows, robust and scalable, significant impact, stakeholder value, productivity improvements, manager summary, performance review, status-ready, achievement summary, proof points); raw commit lines; invented impact not supported by the chapter; labels like "feat:" or "fix:". Prefer grounded verbs: tightened, added, cleaned up, started, connected, clarified, shaped, reduced guessing, made easier to continue. Preserve proper names: GitHub, GitLab, Ollama, SFTP, S3, JSON, LocalStack, Katha; preserve code identifiers when clearly code (WritingToneType, TimeRangeTabs).`

	switch writingMode {
	case "field_note":
		return `- chapter.carryForward: set "version": 2 only (work memory). In field_note mode fill ONLY takeaway and keepGoingWith; set whatMovedForward, whyItMattered, whatToContinue, oneSentence, whatThisSays to "" and whatMovedForwardLines to [].
- takeaway: 1–2 sentences; start with a capital letter; end with . ? or ! ; answers "what can I carry from this short stretch?"—practical, not decorative; do not repeat phrasing from chapter.title, openingLine, or body.
- keepGoingWith: 2–4 short strings; each a compact phrase (often 2–5 words); concrete threads or areas to continue; not full sentences; not a proof list.
` + ban
	case "monthly_arc":
		return `- chapter.carryForward: set "version": 2 only. In monthly_arc mode fill ONLY oneSentence, whatMovedForwardLines, whatThisSays, whatToContinue; set takeaway, whatMovedForward, whyItMattered to ""; keepGoingWith to [].
- oneSentence: one sentence; panoramic recall for the span; start uppercase; end . ? or !
- whatMovedForwardLines: 3–5 strings; each names a workstream or repo and what moved (e.g. "Katha: local writer setup and chapter flow"); curated not exhaustive; no commit hashes; optional "Project: detail" form.
- whatThisSays: 1–3 sentences; reflective synthesis—patterns, not a dashboard; no stakeholder language.
- whatToContinue: 1–2 sentences; what to pick up next; specific enough to be useful later.
` + ban
	case "year_to_date":
		return `- chapter.carryForward: set "version": 2 only. In year_to_date mode fill ONLY oneSentence, whatMovedForwardLines, whatThisSays, whatToContinue; set takeaway, whatMovedForward, whyItMattered to ""; keepGoingWith to [].
- oneSentence: one sentence; panoramic recall for the span; start uppercase; end . ? or !
- whatMovedForwardLines: 2–4 strings; each names a concrete theme or repo and what moved (e.g. "Katha: local writer setup and chapter flow"). Prefer 2 strong bullets when the brief centers one dominant arc; use 3–4 only when the Year Brief clearly has several strong themes—never pad with vague filler to hit a count. No commit hashes; optional "Project: detail" form.
- whatThisSays: 1–3 sentences; reflective synthesis—patterns, not a dashboard; no stakeholder language.
- whatToContinue: 1–2 sentences; what to pick up next; specific enough to be useful later.
` + ban
	default: // chapter
		return `- chapter.carryForward: set "version": 2 only. In chapter mode fill ONLY whatMovedForward, whyItMattered, whatToContinue; set takeaway, oneSentence, whatThisSays to ""; keepGoingWith and whatMovedForwardLines to [].
- whatMovedForward: 1–3 sentences; concrete what progressed this period; first person where natural; do not repeat chapter.title/openingLine/body phrasing.
- whyItMattered: 1–2 sentences; why that movement was worth the time—practical stakes, not hype.
- whatToContinue: 1–2 sentences; the next useful thread to carry—not vague "keep improving" phrasing.
` + ban
	}
}
