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

	"github.com/acltabontabon/katha/internal/ollama"
)

type ollamaGenerateResponse struct {
	Response string `json:"response"`
}

type stageResult struct {
	text     string
	status   int
	duration time.Duration
	rawBody  []byte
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
		sr, code, body, err := g.doPostGenerate(callCtx, modelName, systemPrompt, userPrompt, keepAlive, a.thinkFalseAPI, a.fmt, inf, stageName)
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

func doPostGenerate(ctx context.Context, client *http.Client, modelName, systemPrompt, userPrompt string, keepAlive any, thinkFalse bool, format any, inference map[string]any, stage string) (stageResult, int, string, error) {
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
	res, err := client.Do(req)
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

func (g *OllamaJournalGenerator) doPostGenerate(ctx context.Context, modelName, systemPrompt, userPrompt string, keepAlive any, thinkFalse bool, format any, inference map[string]any, stage string) (stageResult, int, string, error) {
	return doPostGenerate(ctx, g.httpClient, modelName, systemPrompt, userPrompt, keepAlive, thinkFalse, format, inference, stage)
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
