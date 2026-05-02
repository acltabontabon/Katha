package pipeline

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/acltabontabon/katha/internal/domain"
)

const repairTimeout = 60 * time.Second

func (g *OllamaJournalGenerator) repairTitle(ctx context.Context, model, current string, recent, recentHints []string, writingMode, materialJSON string) (string, domain.GenerationStageDiagnostics, error) {
	rt, _ := json.Marshal(recent)
	rh, _ := json.Marshal(recentHints)
	prompt := fmt.Sprintf(`Rewrite only chapter.title. Current: %q
Writing mode: %s
recentTitles: %s
recentArchiveHints (avoid same meaning as these): %s
Material context: %s
Rules: 3–8 words, specific to dominant work from fragments; no banned prefixes or overused words from the main chapter prompt; avoid prep/foundation cluster if hints show it often. Return JSON only: {"title":"..."}`, current, writingMode, string(rt), string(rh), materialJSON)
	raw, diag, err := g.callRepairJSON(ctx, model, "repair:title", prompt, ollamaRepairTitleJSONSchema)
	if err != nil {
		return "", diag, err
	}
	var v struct {
		Title string `json:"title"`
	}
	if err := json.Unmarshal(raw, &v); err != nil {
		return "", diag, err
	}
	return strings.TrimSpace(v.Title), diag, nil
}

func (g *OllamaJournalGenerator) repairOpening(ctx context.Context, model, current, writingMode, materialJSON string) (string, domain.GenerationStageDiagnostics, error) {
	prompt := fmt.Sprintf(`Rewrite only chapter.openingLine. Current: %q
Writing mode: %s
Material: %s
One sentence, ≤30 words, first person; avoid false creation claims and invented doubt. Return JSON only: {"openingLine":"..."}`, current, writingMode, materialJSON)
	raw, diag, err := g.callRepairJSON(ctx, model, "repair:opening", prompt, ollamaRepairOpeningJSONSchema)
	if err != nil {
		return "", diag, err
	}
	var v struct {
		Opening string `json:"openingLine"`
	}
	if err := json.Unmarshal(raw, &v); err != nil {
		return "", diag, err
	}
	return strings.TrimSpace(v.Opening), diag, nil
}

func (g *OllamaJournalGenerator) repairBody(
	ctx context.Context,
	model string,
	paras []string,
	issues, writingMode, materialJSON string,
	frags []domain.MaterialFragment,
) ([]string, domain.GenerationStageDiagnostics, error) {
	prompt := buildBodyRepairPrompt(paras, issues, writingMode, materialJSON, frags)
	schema := repairBodySchemaForMode(writingMode)
	raw, diag, err := g.callRepairJSON(ctx, model, "repair:body", prompt, schema)
	if err != nil {
		return nil, diag, err
	}
	var v struct {
		Body []string `json:"body"`
	}
	if err := json.Unmarshal(raw, &v); err != nil {
		return nil, diag, err
	}
	return v.Body, diag, nil
}

// repairBodySchemaForMode picks the YTD-tightened schema for year_to_date so the body repair LLM
// cannot return four paragraphs while the YTD generator wants 2–3; other modes keep the shared
// 2–4 schema.
func repairBodySchemaForMode(writingMode string) json.RawMessage {
	if writingMode == "year_to_date" {
		return ollamaRepairBodyYTDJSONSchema
	}
	return ollamaRepairBodyJSONSchema
}

// buildBodyRepairPrompt is the pure prompt-builder for the body repair stage. Extracted so it is
// unit-testable without a live LLM. The "Material anchors" line gives the model the exact
// ground-truth vocabulary so a returned paragraph does not fail the per-paragraph anchor check.
// year_to_date phrasing matches validateBodyYTD (whole-body 4–9 sentences, max 5 per paragraph,
// 1-sentence open/close acceptable); other modes keep the strict per-paragraph 2–4 sentence rule.
func buildBodyRepairPrompt(
	paras []string,
	issues, writingMode, materialJSON string,
	frags []domain.MaterialFragment,
) string {
	b, _ := json.Marshal(paras)
	anchors := strings.Join(MaterialAnchorListForPrompt(frags, 12), ", ")
	if anchors == "" {
		anchors = "(none — rely on materialJSON above)"
	}
	if writingMode == "year_to_date" {
		return fmt.Sprintf(`Rewrite only chapter.body into 2–3 compact paragraphs. Preserve the meaning of the current body. Use only the material below (the Year Brief themes/projects). Keep it grounded.
Total body sentence count 4–9. A 1-sentence paragraph is acceptable as an opening or closing; no paragraph longer than 5 sentences.
Current JSON body: %s
Validation issues to fix: %s
Material (Year Brief themes / projects; do not paste raw slips or commits): %s
Material anchors (each paragraph must reuse at least one of these terms verbatim or as a clear substring; do not invent new project names): %s
First person, no analyst phrases, no stock-phrase clusters, no false creation claims, no raw commits.
Return JSON only: {"body":["..."]}`, string(b), issues, materialJSON, anchors)
	}
	return fmt.Sprintf(`Rewrite chapter.body only (2–4 paragraphs, each paragraph 2–4 sentences). Current JSON body: %s
Writing mode: %s
Validation issues: %s
Material: %s
Material anchors (each paragraph must reuse at least one of these terms verbatim or as a clear substring): %s
First person, no analyst phrases; each paragraph must name a concrete anchor from fragments; avoid stock phrase clusters and false creation claims. Return JSON only: {"body":["..."]}`,
		string(b), writingMode, issues, materialJSON, anchors)
}

func (g *OllamaJournalGenerator) repairClosing(ctx context.Context, model, current string, recent []string) (*string, domain.GenerationStageDiagnostics, error) {
	rc, _ := json.Marshal(recent)
	prompt := fmt.Sprintf(`Set chapter.closingLine. Current: %q
recentClosingLines (forbidden to repeat or paraphrase): %s
Rules: max 8 words; memorable; not generic; never paraphrase any item in recentClosingLines. If you cannot produce one that satisfies all rules, return null.
Return JSON only: {"closingLine":...}`, current, string(rc))
	raw, diag, err := g.callRepairJSON(ctx, model, "repair:closing", prompt, ollamaRepairClosingJSONSchema)
	if err != nil {
		return nil, diag, err
	}
	var v struct {
		Closing *string `json:"closingLine"`
	}
	if err := json.Unmarshal(raw, &v); err != nil {
		return nil, diag, err
	}
	return v.Closing, diag, nil
}

// applyClosingRepairResult takes the value returned by repairClosing and re-runs validateClosingLine.
// If the repaired closing still fails validation, it returns nil so the chapter falls back to no
// closingLine (the schema permits null). This keeps the pipeline honest: a single targeted repair,
// then drop the optional flourish rather than fail the whole chapter.
func applyClosingRepairResult(repaired *string, recent []string) *string {
	if repaired == nil {
		return nil
	}
	v := strings.TrimSpace(*repaired)
	if v == "" {
		return nil
	}
	if iss := validateClosingLine(v, recent); len(iss) > 0 {
		return nil
	}
	return &v
}

func (g *OllamaJournalGenerator) repairTags(ctx context.Context, model string, tags []string, materialJSON string) ([]string, domain.GenerationStageDiagnostics, error) {
	b, _ := json.Marshal(tags)
	prompt := fmt.Sprintf(`Rewrite chapter.tags only. Current: %s
Material: %s
2–5 lowercase specific tags; ban github, test, fix, update, commit, refactor, work, repo. Return JSON only: {"tags":["..."]}`, string(b), materialJSON)
	raw, diag, err := g.callRepairJSON(ctx, model, "repair:tags", prompt, ollamaRepairTagsJSONSchema)
	if err != nil {
		return nil, diag, err
	}
	var v struct {
		Tags []string `json:"tags"`
	}
	if err := json.Unmarshal(raw, &v); err != nil {
		return nil, diag, err
	}
	return v.Tags, diag, nil
}

func (g *OllamaJournalGenerator) repairThread(ctx context.Context, model string, label, summary, chapterText string, recentHints []string, materialJSON string) (domain.MaterialThread, domain.GenerationStageDiagnostics, error) {
	rh, _ := json.Marshal(recentHints)
	prompt := fmt.Sprintf(`Rewrite material.thread only. Current label: %q summary: %q
Main chapter text (do not repeat phrasing; add distinct interpretation): %s
recentArchiveHints: %s
Material fragments: %s
label 2–5 words, specific, not generic slogans; summary 1–2 sentences with a concrete anchor from fragments or a clear cross-repo pattern; proper capitalization and ending punctuation. Return JSON only: {"label":"...","summary":"..."}`, label, summary, chapterText, string(rh), materialJSON)
	raw, diag, err := g.callRepairJSON(ctx, model, "repair:thread", prompt, ollamaRepairThreadJSONSchema)
	if err != nil {
		return domain.MaterialThread{}, diag, err
	}
	var v domain.MaterialThread
	if err := json.Unmarshal(raw, &v); err != nil {
		return domain.MaterialThread{}, diag, err
	}
	return v, diag, nil
}

func (g *OllamaJournalGenerator) repairCarryForward(
	ctx context.Context,
	model string,
	cf domain.ChapterCarryForward,
	chapterText, issues, writingMode, materialJSON string,
	frags []domain.MaterialFragment,
) (domain.ChapterCarryForward, domain.GenerationStageDiagnostics, error) {
	prompt := buildCarryForwardRepairPrompt(cf, chapterText, issues, writingMode, materialJSON, frags)
	schema := repairCarryForwardSchemaForMode(writingMode)
	raw, diag, err := g.callRepairJSON(ctx, model, "repair:carryForward", prompt, schema)
	if err != nil {
		return domain.ChapterCarryForward{}, diag, err
	}
	var wrap struct {
		CarryForward domain.ChapterCarryForward `json:"carryForward"`
	}
	if err := json.Unmarshal(raw, &wrap); err != nil {
		return domain.ChapterCarryForward{}, diag, err
	}
	wrap.CarryForward.Version = domain.CarryForwardVersionV2
	return wrap.CarryForward, diag, nil
}

// repairCarryForwardSchemaForMode picks the YTD-tightened schema for year_to_date so the repair LLM
// must emit required YTD carryForward fields (whatToContinue optional on repair); other modes keep the shared schema.
func repairCarryForwardSchemaForMode(writingMode string) json.RawMessage {
	if writingMode == "year_to_date" {
		return ollamaRepairCarryForwardYTDJSONSchema
	}
	return ollamaRepairCarryForwardJSONSchema
}

// buildCarryForwardRepairPrompt is the pure prompt-builder for the carryForward repair stage. Extracted
// so it is unit-testable without a live LLM. The "Material anchors" line gives the model the exact
// ground-truth vocabulary for whatMovedForwardLines so a returned bullet does not fail
// evidencePhraseGrounded for lacking material vocabulary.
func carryForwardWhatToContinueRepairHint(issues string) string {
	low := strings.ToLower(issues)
	if !strings.Contains(low, "whattocontinue") {
		return ""
	}
	return `Priority: fix carryForward.whatToContinue in 1–2 concrete sentences (name repos, paths, tickets, or files). Ban vague stakeholder phrasing like "continue improving the user experience", "enhance the workflow further", or "drive better outcomes". If you cannot write something specific and grounded, set whatToContinue to "" (empty string).`
}

func buildCarryForwardRepairPrompt(
	cf domain.ChapterCarryForward,
	chapterText, issues, writingMode, materialJSON string,
	frags []domain.MaterialFragment,
) string {
	cur, _ := json.Marshal(cf)
	anchors := strings.Join(MaterialAnchorListForPrompt(frags, 12), ", ")
	if anchors == "" {
		anchors = "(none — rely on materialJSON above)"
	}
	rules := carryForwardRepairRules(writingMode)
	if h := carryForwardWhatToContinueRepairHint(issues); h != "" {
		rules = h + "\n" + rules
	}
	return fmt.Sprintf(`Rewrite chapter.carryForward only (version 2 work memory). Current JSON: %s
Writing mode: %s
Validation issues: %s
Main chapter text (do not repeat phrasing in carryForward fields): %s
Material fragments (ground truth only; do not paste raw slips or commits): %s
Material anchors (each whatMovedForwardLines item must reuse at least one of these terms verbatim or as a clear substring; do not invent new project names): %s
%s
Return JSON only: {"carryForward":{"version":2,...}}`,
		string(cur), writingMode, issues, chapterText, materialJSON, anchors, rules)
}

func carryForwardRepairRules(writingMode string) string {
	switch writingMode {
	case "field_note":
		return `Rules: version must be 2. Fill only takeaway (1–2 sentences) and keepGoingWith (2–4 short phrases). Other carryForward strings empty; whatMovedForwardLines []. No corporate or HR filler; no commit lines.`
	case "monthly_arc":
		return `Rules: version must be 2. Fill only oneSentence, whatMovedForwardLines (3–5 strings), whatThisSays, whatToContinue. takeaway/whatMovedForward/whyItMattered empty; keepGoingWith []. Curated bullets; no exhaustive lists.`
	case "year_to_date":
		return `Rules: version must be 2. Fill only oneSentence, whatMovedForwardLines (2–4 strings), whatThisSays, whatToContinue. takeaway/whatMovedForward/whyItMattered empty; keepGoingWith []. Use 2 strong bullets when the material shows one dominant theme; use 3–4 only when the fragments list 3+ distinct themes—never pad with generic lines. Curated bullets; no exhaustive lists.`
	default:
		return `Rules: version must be 2. Fill only whatMovedForward, whyItMattered, whatToContinue (prose). takeaway/oneSentence/whatThisSays empty; keepGoingWith [] and whatMovedForwardLines [].`
	}
}

func (g *OllamaJournalGenerator) callRepairJSON(
	ctx context.Context,
	modelName, stage, userPrompt string,
	schema json.RawMessage,
) ([]byte, domain.GenerationStageDiagnostics, error) {
	diag := domain.GenerationStageDiagnostics{
		Stage:       stage,
		StartedAt:   time.Now().Format(time.RFC3339),
		FinalResult: "failed",
		TimeoutMs:   int64(repairTimeout / time.Millisecond),
	}
	system := kathaChapterSystemPrompt + "\n\nReturn only the single JSON object requested in the user message."
	start := time.Now()
	res, err := g.callOllama(ctx, modelName, system, userPrompt, nil, repairTimeout, stage, ollamaCallOpts{
		Format:     schema,
		ThinkFalse: true,
	})
	diag.DurationMs = time.Since(start).Milliseconds()
	diag.PromptChars = len(userPrompt) + len(system)
	diag.ResponseStatus = res.status
	if err != nil {
		diag.ErrorType = "http_error"
		diag.RawError = err.Error()
		return nil, diag, err
	}
	text := strings.TrimSpace(res.text)
	j, extDiag, jerr := extractJSONFromModelOutput(text)
	if jerr != nil {
		ApplyJSONExtractionToStageDiagnostics(&diag, text, extDiag, j)
		diag.ParseError = jerr.Error()
		return nil, diag, jerr
	}
	diag.FinalResult = "success"
	return []byte(j), diag, nil
}
