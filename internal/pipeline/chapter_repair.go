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

func (g *OllamaJournalGenerator) repairTitle(ctx context.Context, model, current string, recent []string, materialJSON string) (string, domain.GenerationStageDiagnostics, error) {
	rt, _ := json.Marshal(recent)
	prompt := fmt.Sprintf(`Rewrite only chapter.title. Current: %q
recentTitles: %s
Material context: %s
Rules: 3–8 words, specific, no banned prefixes or overused words from the main chapter prompt. Return JSON only: {"title":"..."}`, current, string(rt), materialJSON)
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

func (g *OllamaJournalGenerator) repairOpening(ctx context.Context, model, current, materialJSON string) (string, domain.GenerationStageDiagnostics, error) {
	prompt := fmt.Sprintf(`Rewrite only chapter.openingLine. Current: %q
Material: %s
One sentence, ≤30 words, first person. Return JSON only: {"openingLine":"..."}`, current, materialJSON)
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

func (g *OllamaJournalGenerator) repairBody(ctx context.Context, model string, paras []string, issues string, materialJSON string) ([]string, domain.GenerationStageDiagnostics, error) {
	b, _ := json.Marshal(paras)
	prompt := fmt.Sprintf(`Rewrite chapter.body only (2–4 paragraphs). Current JSON body: %s
Validation issues: %s
Material: %s
First person, no analyst phrases. Return JSON only: {"body":["..."]}`, string(b), issues, materialJSON)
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

func (g *OllamaJournalGenerator) repairThread(ctx context.Context, model string, label, summary, materialJSON string) (domain.MaterialThread, domain.GenerationStageDiagnostics, error) {
	prompt := fmt.Sprintf(`Rewrite material.thread only. Current label: %q summary: %q
Material fragments: %s
label 2–5 words; summary 1–2 sentences; proper capitalization and ending punctuation. Return JSON only: {"label":"...","summary":"..."}`, label, summary, materialJSON)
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
