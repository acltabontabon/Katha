package pipeline

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"Katha/internal/domain"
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

func (g *OllamaJournalGenerator) repairBody(ctx context.Context, model string, paras []string, issues, writingMode, materialJSON string) ([]string, domain.GenerationStageDiagnostics, error) {
	b, _ := json.Marshal(paras)
	prompt := fmt.Sprintf(`Rewrite chapter.body only (2–4 paragraphs). Current JSON body: %s
Writing mode: %s
Validation issues: %s
Material: %s
First person, no analyst phrases; each paragraph must name a concrete anchor from fragments; avoid stock phrase clusters and false creation claims. Return JSON only: {"body":["..."]}`, string(b), writingMode, issues, materialJSON)
	raw, diag, err := g.callRepairJSON(ctx, model, "repair:body", prompt, ollamaRepairBodyJSONSchema)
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

func (g *OllamaJournalGenerator) repairClosing(ctx context.Context, model, current string, recent []string) (*string, domain.GenerationStageDiagnostics, error) {
	rc, _ := json.Marshal(recent)
	prompt := fmt.Sprintf(`Set chapter.closingLine. Current: %q
recentClosingLines: %s
Max 8 words, memorable, or null. Return JSON only: {"closingLine":...}`, current, string(rc))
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
) (domain.ChapterCarryForward, domain.GenerationStageDiagnostics, error) {
	cur, _ := json.Marshal(cf)
	prompt := fmt.Sprintf(`Rewrite chapter.carryForward only (version 2 work memory). Current JSON: %s
Writing mode: %s
Validation issues: %s
Main chapter text (do not repeat phrasing in carryForward fields): %s
Material fragments (ground truth only; do not paste raw slips or commits): %s
%s
Return JSON only: {"carryForward":{"version":2,...}}`,
		string(cur), writingMode, issues, chapterText, materialJSON, carryForwardRepairRules(writingMode))
	raw, diag, err := g.callRepairJSON(ctx, model, "repair:carryForward", prompt, ollamaRepairCarryForwardJSONSchema)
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

func carryForwardRepairRules(writingMode string) string {
	switch writingMode {
	case "field_note":
		return `Rules: version must be 2. Fill only takeaway (1–2 sentences) and keepGoingWith (2–4 short phrases). Other carryForward strings empty; whatMovedForwardLines []. No corporate or HR filler; no commit lines.`
	case "monthly_arc", "year_to_date":
		return `Rules: version must be 2. Fill only oneSentence, whatMovedForwardLines (3–5 strings), whatThisSays, whatToContinue. takeaway/whatMovedForward/whyItMattered empty; keepGoingWith []. Curated bullets; no exhaustive lists.`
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
