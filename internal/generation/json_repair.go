package generation

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/acltabontabon/katha/internal/domain"
)

const jsonRepairTimeout = 60 * time.Second

const kathaJSONRepairSystemPrompt = `You repair malformed JSON. Return only the corrected JSON object matching the requested schema. Do not invent new content. Preserve meaning. No markdown. No code fences. No commentary outside JSON. Your response must start with { and end with }.`

func RepairJSON(
	ctx context.Context,
	caller ModelCaller,
	modelName string,
	rawText string,
	schema json.RawMessage,
	extractJSON func(string) (string, JSONExtractionDiagnostics, error),
	applyJSONDiag func(*domain.GenerationStageDiagnostics, string, JSONExtractionDiagnostics, string),
) (string, domain.GenerationStageDiagnostics, error) {
	diag := domain.GenerationStageDiagnostics{
		Stage:       "repair:chapter_json",
		StartedAt:   time.Now().Format(time.RFC3339),
		FinalResult: "failed",
		TimeoutMs:   int64(jsonRepairTimeout / time.Millisecond),
	}

	candidate, _ := ExtractJSONCandidateAllowIncomplete(rawText)
	if strings.TrimSpace(candidate) == "" {
		candidate = strings.TrimSpace(rawText)
	}
	if candidate == "" {
		diag.ErrorType = "empty_candidate"
		diag.ParseError = "no JSON candidate to repair"
		return "", diag, fmt.Errorf("no JSON candidate to repair")
	}

	user := fmt.Sprintf(`Fix this malformed JSON so it becomes a complete valid object matching the Katha chapter schema. Preserve meaning. Do not invent new content. Return JSON only.

Malformed JSON:
%s`, candidate)

	start := time.Now()
	res, err := caller(ctx, modelName, kathaJSONRepairSystemPrompt, user, nil, jsonRepairTimeout, diag.Stage, OllamaCallOpts{
		Format:     schema,
		ThinkFalse: true,
	})
	diag.DurationMs = time.Since(start).Milliseconds()
	diag.PromptChars = len(user) + len(kathaJSONRepairSystemPrompt)
	diag.ResponseStatus = res.Status
	if err != nil {
		diag.ErrorType = "http_error"
		diag.RawError = SanitizeRawError(err)
		return "", diag, err
	}

	text := strings.TrimSpace(res.Text)
	out, extDiag, jerr := extractJSON(text)
	if jerr != nil {
		applyJSONDiag(&diag, text, extDiag, out)
		diag.ParseError = jerr.Error()
		return "", diag, jerr
	}
	applyJSONDiag(&diag, text, extDiag, out)
	diag.FinalResult = "success"
	return out, diag, nil
}
