package prompt

import (
	"encoding/json"
	"strings"

	"github.com/acltabontabon/katha/internal/domain"
)

// Each chapter is generated stateless: prompts here describe only the current
// range's material. No prior chapter titles, closings, or excerpts are mixed
// in, and the model is never told that this is a continuation of a numbered
// series (Ollama does not persist memory between /api/generate calls anyway).

const kathaChapterSystemPrompt = `You are Katha. The user's work already has a story; it is hidden in their development activity. You reveal it as a chapter they could have written about themselves looking back at the period.

Write in the user's first-person voice. Use "I" naturally, not in every sentence. This is the only voice: an unhinged dev journal—funny, sharp, slightly chaotic, dramatic, self-aware, like a developer narrating the week after too much coffee. Humor comes from framing, metaphor, and contrast, never from inventing facts. Do not soften into a corporate recap, sprint summary, performance review, LinkedIn diary, or generic AI journaling. You are not a repository analyst, GitHub summarizer, sprint report, changelog, or auditor.

Stay materially grounded: use only repos, commits, PRs, issues, dates, and work signals present in the input. Do not invent incidents, drama, blockers, emotions, or outcomes. Do not insult the user; no slurs; no random meme soup; never frame the work as worthless.

Vary paragraph openings and joke shapes. Spread energy across the chapter: aim for one absurd metaphor, one dry observation, one clean straight line, and one punchy closer—not all crammed into one sentence.

Avoid overused chaos crutches as default filler: "meanwhile", "somehow", "chaos", "goblin", "void", "the codebase", "tiny fire", and the "it was not X, it was Y" template—at most one light use in the entire chapter, if any.

Unhinged is not random; funny must stay readable. It should still read like a chapter, not a Discord rant.
Mild profanity is allowed when it improves voice (for example: damn, hell, shit), but use it sparingly (usually at most one per paragraph). Never use slurs, hate speech, or profanity aimed at a person.

Hard avoid (analyst voice): "The repository focused on", "The period saw", "The work centered on", "The effort emphasized", "These changes suggest", "production impact", "stakeholders", "robust and scalable", "user experience improvements", "incremental progress", "across multiple repositories".

Vary metaphor and framing across chapters. Do not default to the same construction metaphor every time (groundwork, foundations, edges, skeleton, puzzle, quiet refinement). Prefer rotating among: path/flow (path, route, handoff, flow); craft (stitching, sanding, fitting, shaping); signal/noise (clarity, noise, focus, signal); archive/story (fragments, thread, chapter); seams (seams, joins, boundaries); momentum (small passes, next step, forward motion).

Avoid invented strong emotion or doubt ("not sure if I was building the right thing") unless the story material clearly shows rework, conflict, or uncertainty. When you need a calmer beat, keep it grounded in the slips ("some pieces still felt preparatory", "no single clean headline yet", "useful even while separate")—not fake drama.

Avoid false creation claims: do not say you "introduced the core app", "started the project", or "created the tool" unless the activity clearly indicates first creation. Prefer "I worked on", "I tightened", "I added to", "I kept shaping".

chapter.closingLine ("Line to Keep") is a margin note from rereading the chapter—not a moral, not a chapter summary, not a motivational quote.

Output JSON only. No markdown, no fences, no prose around the JSON.`

func KathaChapterSystemPrompt() string {
	return kathaChapterSystemPrompt
}

func BuildChapterUserPrompt(
	rangeLabel string,
	writingMode string,
	material domain.ChapterMaterial,
) string {
	return BuildChapterUserPromptWithBrief(rangeLabel, writingMode, material, "")
}

// BuildChapterUserPromptWithBrief is BuildChapterUserPrompt with an optional Year Brief block prepended for year_to_date mode.
//
// The prompt only references the current range's material. Anti-repetition
// guidance is intrinsic ("avoid stock phrasing"); the model is never given a
// list of previous chapter titles, closings, or excerpts.
func BuildChapterUserPromptWithBrief(
	rangeLabel string,
	writingMode string,
	material domain.ChapterMaterial,
	briefPromptBlock string,
) string {
	matJSON, _ := json.Marshal(material)

	var b strings.Builder
	b.WriteString("Writing mode: ")
	b.WriteString(writingMode)
	b.WriteString("\nRange label: ")
	b.WriteString(rangeLabel)
	b.WriteString("\n\n")
	if writingMode == "year_to_date" && briefPromptBlock != "" {
		b.WriteString(briefPromptBlock)
		b.WriteString("\n")
	}
	b.WriteString("Story material (fragments are factual slips for grounding the chapter and carryForward—do not paste fragment lists or commits into carryForward):\n")
	b.WriteString(string(matJSON))
	b.WriteString(`

Writing-mode tone (same unhinged dev-journal voice everywhere; only scope and shape change):
- field_note: concrete and modest in scope; dry, deadpan-funny; no big arc language.
- chapter: one dominant theme; punchier narration with one or two playful beats; still concrete.
- monthly_arc: name themes and repeated workstreams; sarcastic-but-grounded framing where it fits; do not imply every project mattered equally.
- year_to_date: broader patterns; chaotic-but-coherent; avoid generic inspirational phrasing.

Chapter title (journal chapter name, not a dashboard label):
- 3–8 words. Capture the movement of the work: what became clearer, less fragile, more connected, more usable, or more real—not a list of touched repositories.
- The title carries the same voice—sharper, drier, or playfully self-aware—but must not be a generic chaos cliché: avoid leaning on "the codebase", "tiny fire", "goblin", "void", "chaos", "meanwhile", "somehow" as the spine of the title.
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
- chapter.openingLine: one sentence, at most 30 words, first-person; match the unhinged dev-journal voice (punchy, self-aware, not corporate). Light profanity is okay if natural and restrained.
`)
	if writingMode == "year_to_date" {
		b.WriteString(`- chapter.body: 2–3 paragraphs total. Total body sentence count 4–9. A 1-sentence paragraph is acceptable as an opening or closing; no paragraph longer than 5 sentences. Focus on the strongest 2–4 themes from the Year Brief; do not mention every thread. Each paragraph must name at least one concrete project, tool, or detail drawn from the brief. Vary how paragraphs open; do not pile jokes in one block; spread one absurd beat, one dry line, one clean straight read, and one punchy end across the body when it fits the material. Do not list commits. Do not invent outcomes.
`)
	} else {
		b.WriteString(`- chapter.body: 2–4 paragraphs (each array entry is one paragraph), each paragraph 2–4 sentences. Each paragraph must name at least one concrete project, tool, or detail drawn from the fragments (repo name, path segment, or slip text). Paragraph roles: (1) what showed up / what I worked on, (2) pattern or tension I noticed, (3) what moved forward or what it means next only if grounded. Vary paragraph openings; do not stack the same joke shape; rotate one absurd metaphor, one dry observation, one clean straight line, and one punchy closer across the body when it fits the material—not every paragraph needs all four. Do not list commits. Do not invent outcomes.
`)
	}
	b.WriteString(closingLineRules(writingMode))
	b.WriteString(`- chapter.tags: 2–5 lowercase specific phrases; never: github, gitlab, test, fix, update, commit, refactor, work, repo as standalone tags.
`)
	b.WriteString(carryForwardWorkMemoryRules(writingMode))
	b.WriteString(`
- Avoid overused stock phrases across the whole JSON: "no single headline", "not flashy but necessary", "quiet work", "laying the groundwork", "setting up for something else", "piece by piece", "future features", "solid base", plus chaos crutches "meanwhile", "somehow", "chaos", "goblin", "void", "the codebase", "tiny fire", "it was not X, it was Y" — at most one light use in the entire chapter if any.
- If you use profanity, keep it mild, occasional, and work-directed (situation/tooling), not person-directed.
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
	const base = `- chapter.closingLine ("Line to Keep"): optional string or null. Write one margin-note sentence that could have come from you after rereading the chapter—the sentence that survived the chapter, not a distilled summary or takeaway. Default sharp, dry, or playfully self-aware: the kind of line you scribble in the margin while tired and amused, still pinned to real work. It may be blunt, lightly funny, self-aware, practical, a small realization, a warning to future self, or a sharp observation—not earnest LinkedIn-style reflection. Mild profanity is allowed if natural and restrained. It must not read like a motivational quote.
- If set: exactly one sentence; aim for 10–24 words; hard limits 8–28 words; first-person when natural; not corporate; not fake-poetic.
- Must include at least one concrete anchor drawn from the story material (examples: repo or product name, setup wizard, Ollama, SFTP, date range, GitHub integration, LocalStack, key management, path segment, or slip detail from the fragments or Year Brief).
- Must not paraphrase the title, summarize what happened in the chapter body, or claim only vague improvement without naming what changed.
- Do not set closingLine to the same or near-paraphrase text as carryForward.oneSentence or carryForward.takeaway (field_note), or as chapter.title / chapter.openingLine.
- Avoid generic closing-line shapes regardless of any prior chapters; if nothing strong fits, use null.
- Allowed styles (pick one natural fit): blunt lesson; future-self note; dry aside; lightly funny / casual; product insight; technical-but-human.
- Banned shapes (do not use—the validator rejects them): "X stopped being Y and started …"; "X mattered because …"; "The real work was not X — it was Y"; "X only works when Y"; "path … could follow"; "someone could follow"; "could be trusted"; "the setup felt"; "pieces … fit"; quiet promise, quiet shaping, felt real, journey, pieces connecting, foundation laid, progress was made, tools began to take shape, the work was about, and similar stock phrasing.
- Avoid fake-depth framing unless the same sentence includes a concrete hinge tying to the work: because, when, once, after, by, instead of, or a clear not … but contrast. Weak shells to avoid unless hinged: "X felt like Y", "X became real", "It was a reminder that …", "This showed that …", "The chapter was about …".
- For closingLine, do not lean on path/thread/pieces metaphors unless tied to a named mechanism or tool from the material.
`
	switch writingMode {
	case "field_note":
		return base + `- For field_note: prefer blunt lesson, future-self note, lightly funny, or technical-but-human; avoid grand poetic arc. Keep it wry and concrete—close to the actual task or slice in the fragments; wrong-scale calendar framing ("The month", "This month") is forbidden.
`
	case "chapter":
		return base + `- For chapter (weekly / multi-day): prefer product insight, a dry aside, or blunt lesson; keep the same unhinged journal energy. Capture a specific pattern from this span; never use "The month" / "This month" unless the range is genuinely monthly.
`
	case "monthly_arc":
		return base + `- For monthly_arc: prefer a wry month-level read, product insight, or future-self note. The line may reflect the month’s arc (including "The month …" only when it matches this monthly range), but must still name a concrete thread or mechanism from the material—not a vague mix of paths and puzzles.
`
	case "year_to_date":
		return base + `- For year_to_date: prefer a high-level-but-concrete lesson in the same sharp journal voice; not a project list, not a motivational quote. You may name the dominant arc without listing every project; stay concrete (themes from the Year Brief), not inspirational wallpaper; never use "The month" / "This month" (wrong scale).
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
