package pipeline

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"
	"time"

	"Katha/internal/domain"
	"Katha/internal/ollama"
)

func (g *OllamaJournalGenerator) executeStage(ctx context.Context, modelName string, stageName string, systemPrompt string, userPrompt string, maxChars int, keepAlive any, ollamaTimeout time.Duration, repoCount int, evidenceCount int, callOpts ollamaCallOpts, validate func(string) error) (string, domain.GenerationStageDiagnostics, error) {
	if callOpts.Format == nil {
		callOpts.Format = "json"
	}
	if !callOpts.ThinkFalse {
		callOpts.ThinkFalse = true
	}
	budget := maxChars
	if ollamaThinkFalseForModel(modelName) && maxChars > qwenUserPromptOverhead()+256 {
		budget = maxChars - qwenUserPromptOverhead()
	}
	prompt := truncatePrompt(userPrompt, budget)
	if len(prompt) > maxChars {
		err := &GenerationError{Code: "prompt_too_large", Reason: "Prompt too large.", Cause: errors.New("prompt exceeds stage budget")}
		return "", domain.GenerationStageDiagnostics{Stage: stageName, StartedAt: time.Now().Format(time.RFC3339), PromptChars: len(prompt), ErrorType: err.Code, RawError: err.Cause.Error(), FinalResult: "failed"}, err
	}
	diag := domain.GenerationStageDiagnostics{
		Stage:                    stageName,
		StartedAt:                time.Now().Format(time.RFC3339),
		PromptChars:              len(prompt),
		PromptCharsBeforeCompact: len(userPrompt),
		PromptCharsAfterCompact:  len(prompt),
		FinalResult:              "failed",
		TimeoutMs:                int64(ollamaTimeout / time.Millisecond),
		RepoCount:                repoCount,
		EvidenceCount:            evidenceCount,
	}
	start := time.Now()
	result, err := g.callOllama(ctx, modelName, systemPrompt, prompt, keepAlive, ollamaTimeout, stageName, callOpts)
	diag.DurationMs = time.Since(start).Milliseconds()
	diag.ResponseStatus = result.status
	if err != nil {
		genErr := classifyGenerationError(err)
		if isTransientError(genErr.Code) && diag.RetryCount < transientRetryLimit {
			diag.Retried = true
			diag.RetryCount++
			retryStart := time.Now()
			result, err = g.callOllama(ctx, modelName, systemPrompt, prompt, keepAlive, ollamaTimeout, stageName, callOpts)
			diag.DurationMs += time.Since(retryStart).Milliseconds()
			diag.ResponseStatus = result.status
		}
		if err != nil {
			genErr = classifyGenerationError(err)
			diag.ErrorType = genErr.Code
			diag.RawError = sanitizeRawError(genErr.Cause)
			if len(result.rawBody) > 0 {
				diag.RawModelOutputPreview = previewRunes(string(result.rawBody), ollamaLogPreviewRunes)
			}
			return "", diag, genErr
		}
	}
	if parseErr := validate(result.text); parseErr != nil {
		structural := isStoryIncompleteError(parseErr)
		if structural {
			diag.ErrorType = "story_incomplete"
			if se := storyIncompleteContractFromError(parseErr); se != nil {
				diag.StoryIncompleteContract = se
			}
		} else {
			diag.ErrorType = "json_parse_failed"
		}
		diag.ParseError = sanitizeRawError(parseErr)
		logOllamaModelJSONFailure(stageName, result.status, result.text, parseErr)
		extJ, extDiag, _ := extractJSONFromModelOutput(result.text)
		ApplyJSONExtractionToStageDiagnostics(&diag, result.text, extDiag, extJ)
		if diag.RetryCount < parseRetryLimit {
			diag.Retried = true
			diag.RetryCount++
			var retrySuffix string
			if structural {
				retrySuffix = "\n\nYour previous response was valid JSON but missing a usable story body. Return one complete JSON object with non-empty title, storyType, and storyParagraphs (array of strings). Do not return opening, summary, narrativeSummary, storyHook, storyReflection, or storyMeaning. JSON only. No markdown or prose outside the object."
			} else if strings.HasPrefix(stageName, "stage1:") {
				retrySuffix = "\n\nYour previous response was not valid JSON. Return only the JSON object. No markdown. No explanation."
			} else {
				retrySuffix = "\n\nYour previous response was invalid JSON. Return the same content as valid JSON only. No comments. No markdown. No explanations. No prose before or after the JSON object."
			}
			retryPrompt := prompt + retrySuffix
			retryStart := time.Now()
			retryBudget := maxChars
			if ollamaThinkFalseForModel(modelName) && maxChars > qwenUserPromptOverhead()+256 {
				retryBudget = maxChars - qwenUserPromptOverhead()
			}
			retryPromptFinal := truncatePrompt(retryPrompt, retryBudget)
			retryResult, retryErr := g.callOllama(ctx, modelName, systemPrompt, retryPromptFinal, keepAlive, ollamaTimeout, stageName, callOpts)
			diag.DurationMs += time.Since(retryStart).Milliseconds()
			diag.ResponseStatus = retryResult.status
			if retryErr != nil {
				if len(retryResult.rawBody) > 0 {
					diag.RawModelOutputPreview = previewRunes(string(retryResult.rawBody), ollamaLogPreviewRunes)
				}
				return "", diag, classifyGenerationError(retryErr)
			}
			if retryParseErr := validate(retryResult.text); retryParseErr != nil {
				diag.ParseError = sanitizeRawError(retryParseErr)
				rj, rdiag, _ := extractJSONFromModelOutput(retryResult.text)
				ApplyJSONExtractionToStageDiagnostics(&diag, retryResult.text, rdiag, rj)
				logOllamaModelJSONFailure(stageName, retryResult.status, retryResult.text, retryParseErr)
				retryCode := "json_parse_failed"
				if isStoryIncompleteError(retryParseErr) {
					retryCode = "story_incomplete"
					if se := storyIncompleteContractFromError(retryParseErr); se != nil {
						diag.StoryIncompleteContract = se
					}
				}
				return "", diag, &GenerationError{Code: retryCode, Reason: "Response format invalid.", Cause: retryParseErr}
			}
			clearStageJSONParseDebug(&diag)
			diag.FinalResult = "success"
			return retryResult.text, diag, nil
		}
		failCode := "json_parse_failed"
		if structural {
			failCode = "story_incomplete"
		}
		return "", diag, &GenerationError{Code: failCode, Reason: "Response format invalid.", Cause: parseErr}
	}
	diag.FinalResult = "success"
	return result.text, diag, nil
}

func (g *OllamaJournalGenerator) callOllama(ctx context.Context, modelName string, systemPrompt string, userPrompt string, keepAlive any, requestTimeout time.Duration, stageName string, opts ollamaCallOpts) (stageResult, error) {
	systemPrompt = wrapQwen3SystemIfNeeded(modelName, systemPrompt)
	userPrompt = wrapQwen3UserIfNeeded(modelName, userPrompt)
	callCtx, cancel := context.WithTimeout(ctx, requestTimeout)
	defer cancel()

	format := opts.Format
	if format == nil {
		format = "json"
	}
	apiThinkFalse := opts.ThinkFalse && ollamaThinkFalseForModel(modelName) && !opts.QwenAllowPrivateReasoning
	useSchema := ollamaFormatIsJSONObject(format)

	type attempt struct {
		thinkFalseAPI bool
		fmt           any
	}
	var seq []attempt
	seq = append(seq, attempt{apiThinkFalse, format})
	if apiThinkFalse {
		seq = append(seq, attempt{false, format})
	}
	if useSchema {
		seq = append(seq, attempt{apiThinkFalse, "json"})
		if apiThinkFalse {
			seq = append(seq, attempt{false, "json"})
		}
	}

	var last stageResult
	var lastCode int
	var lastBody string
	inf := ollamaInferenceOptions(modelName, opts)
	for i, a := range seq {
		sr, code, body, err := g.postOllamaGenerate(callCtx, modelName, systemPrompt, userPrompt, keepAlive, a.thinkFalseAPI, a.fmt, inf, stageName)
		if err != nil {
			return sr, err
		}
		if code >= 200 && code < 300 {
			return sr, nil
		}
		last, lastCode, lastBody = sr, code, body
		if code != http.StatusBadRequest || i == len(seq)-1 {
			break
		}
		log.Printf("katha ollama: generate retry after HTTP %d", code)
	}
	return last, fmt.Errorf("ollama generate status %d: %s", lastCode, strings.TrimSpace(lastBody))
}

// ollamaNewGeneratePayload builds the JSON body for POST /api/generate (used by tests and postOllamaGenerate).
func ollamaNewGeneratePayload(modelName, systemPrompt, userPrompt string, keepAlive any, thinkFalse bool, format any, inference map[string]any) map[string]any {
	payload := map[string]any{
		"model":   modelName,
		"stream":  false,
		"system":  systemPrompt,
		"prompt":  userPrompt,
		"options": inference,
	}
	if keepAlive != nil {
		payload["keep_alive"] = keepAlive
	}
	if format != nil {
		payload["format"] = format
	}
	if thinkFalse && ollamaThinkFalseForModel(modelName) {
		payload["think"] = false
	}
	return payload
}

func logOllamaEnvelopeFailure(stage string, httpStatus int, rawBody []byte, parsed *ollamaGenerateResponse, modelText string, parseErr error) {
	bp := previewRunes(string(rawBody), ollamaLogPreviewRunes)
	ext := ""
	if parsed != nil {
		ext = fmt.Sprintf("response_field_len=%d response_preview=%q ", len(parsed.Response), previewRunes(parsed.Response, ollamaLogPreviewRunes))
	}
	mt := modelText
	if mt == "" && parsed != nil {
		mt = parsed.Response
	}
	log.Printf("katha ollama: parse_failure stage=%s http_status=%d body_len=%d raw_http_preview=%q %sredacted_thinking=%v markdown_fence=%v starts_json_delim=%v err=%v",
		stage, httpStatus, len(rawBody), bp, ext,
		modelTextHasRedactedThinking(mt), modelTextHasMarkdownFence(mt), modelTextStartsWithJSONDelim(mt), parseErr)
}

func logOllamaModelJSONFailure(stage string, httpStatus int, modelText string, parseErr error) {
	log.Printf("katha ollama: model_json_parse_failure stage=%s http_status=%d model_text_len=%d preview=%q redacted_thinking=%v markdown_fence=%v starts_json_delim=%v err=%v",
		stage, httpStatus, len(modelText), previewRunes(modelText, ollamaLogPreviewRunes),
		modelTextHasRedactedThinking(modelText), modelTextHasMarkdownFence(modelText), modelTextStartsWithJSONDelim(modelText), parseErr)
}

func clearStageJSONParseDebug(diag *domain.GenerationStageDiagnostics) {
	if diag == nil {
		return
	}
	diag.RawModelOutputPreview = ""
	diag.ExtractedJSONPreview = ""
	diag.DetectedThinkingBlock = ""
	diag.DetectedMarkdownFence = ""
	diag.DetectedJSONCandidate = ""
}

// postOllamaGenerate performs one non-streaming /api/generate request.
func (g *OllamaJournalGenerator) postOllamaGenerate(ctx context.Context, modelName, systemPrompt, userPrompt string, keepAlive any, thinkFalse bool, format any, inference map[string]any, stage string) (stageResult, int, string, error) {
	payload := ollamaNewGeneratePayload(modelName, systemPrompt, userPrompt, keepAlive, thinkFalse, format, inference)
	body, err := json.Marshal(payload)
	if err != nil {
		return stageResult{}, 0, "", err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, ollama.APIURL("/api/generate"), bytes.NewReader(body))
	if err != nil {
		return stageResult{}, 0, "", err
	}
	req.Header.Set("Content-Type", "application/json")
	started := time.Now()
	res, err := g.httpClient.Do(req)
	if err != nil {
		return stageResult{}, 0, "", err
	}
	defer res.Body.Close()
	httpStatus := res.StatusCode
	limited := http.MaxBytesReader(nil, res.Body, int64(ollamaMaxGenerateResponseBytes))
	responseBody, errRead := io.ReadAll(limited)
	bodyStr := string(responseBody)
	if errRead != nil {
		logOllamaEnvelopeFailure(stage, httpStatus, responseBody, nil, "", errRead)
		return stageResult{status: httpStatus, duration: time.Since(started), rawBody: responseBody}, httpStatus, bodyStr, errRead
	}
	if httpStatus < 200 || httpStatus > 299 {
		logOllamaEnvelopeFailure(stage, httpStatus, responseBody, nil, "", fmt.Errorf("http status %d", httpStatus))
		return stageResult{status: httpStatus, duration: time.Since(started), rawBody: responseBody}, httpStatus, bodyStr, nil
	}
	var parsed ollamaGenerateResponse
	if err := json.Unmarshal(responseBody, &parsed); err != nil {
		logOllamaEnvelopeFailure(stage, httpStatus, responseBody, nil, "", err)
		return stageResult{status: httpStatus, duration: time.Since(started), rawBody: responseBody}, httpStatus, bodyStr, err
	}
	outText := strings.TrimSpace(parsed.Response)
	rawModel := outText
	if outText == "" {
		e := errors.New("ollama returned an empty response")
		logOllamaEnvelopeFailure(stage, httpStatus, responseBody, &parsed, rawModel, e)
		return stageResult{status: httpStatus, duration: time.Since(started), rawBody: responseBody}, httpStatus, bodyStr, e
	}
	outText = stripThinkingTraces(outText)
	if outText == "" {
		e := errors.New("ollama returned an empty response")
		logOllamaEnvelopeFailure(stage, httpStatus, responseBody, &parsed, rawModel, e)
		return stageResult{status: httpStatus, duration: time.Since(started), rawBody: responseBody}, httpStatus, bodyStr, e
	}
	return stageResult{text: outText, status: httpStatus, duration: time.Since(started)}, httpStatus, "", nil
}

// UnloadJournalModel releases the Ollama model from memory (best-effort).
func (g *OllamaJournalGenerator) UnloadJournalModel(ctx context.Context, modelName string) (bool, string, error) {
	return g.unloadModel(ctx, modelName)
}

func (g *OllamaJournalGenerator) unloadModel(ctx context.Context, modelName string) (bool, string, error) {
	client := &http.Client{Timeout: 3 * time.Second}
	payload := map[string]any{
		"model":      modelName,
		"prompt":     "",
		"keep_alive": 0,
		"stream":     false,
	}
	body, _ := json.Marshal(payload)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, ollama.APIURL("/api/generate"), bytes.NewReader(body))
	if err != nil {
		return true, "failure", err
	}
	req.Header.Set("Content-Type", "application/json")
	res, err := client.Do(req)
	if err != nil {
		return true, "failure", err
	}
	defer res.Body.Close()
	if res.StatusCode < 200 || res.StatusCode > 299 {
		b, _ := io.ReadAll(io.LimitReader(res.Body, 512))
		return true, "failure", fmt.Errorf("unload status %d: %s", res.StatusCode, strings.TrimSpace(string(b)))
	}
	return true, "success", nil
}
