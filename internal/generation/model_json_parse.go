package generation

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
)

const jsonParsePreviewRunes = 500

// JSONParseError wraps json.Unmarshal failures with safe previews for debugging.
type JSONParseError struct {
	Cause                error
	RawModelPreview      string // first N runes of original model text
	SanitizedPreview     string // first N runes after SanitizeModelOutput
	JSONCandidatePreview string // first N runes of extracted JSON substring
}

func (e *JSONParseError) Error() string {
	if e == nil {
		return "json parse error"
	}
	msg := "json parse failed"
	if e.Cause != nil {
		msg = e.Cause.Error()
	}
	return fmt.Sprintf("%s (raw_model_preview=%q sanitized_preview=%q json_candidate_preview=%q)",
		msg, e.RawModelPreview, e.SanitizedPreview, e.JSONCandidatePreview)
}

func (e *JSONParseError) Unwrap() error {
	if e == nil {
		return nil
	}
	return e.Cause
}

// SanitizeModelOutput trims, removes thinking blocks and markdown fences, preparing text for JSON scan.
func SanitizeModelOutput(text string) string {
	s := strings.TrimSpace(text)
	s = StripThinkingTraces(s)
	s = StripMarkdownCodeFences(s)
	return strings.TrimSpace(s)
}

// ExtractJSON returns the first complete balanced JSON object or array substring from sanitized text.
func ExtractJSON(text string) (string, error) {
	s := strings.TrimSpace(text)
	firstObj := strings.IndexByte(s, '{')
	firstArr := strings.IndexByte(s, '[')
	var start int
	switch {
	case firstObj >= 0 && (firstArr < 0 || firstObj <= firstArr):
		start = firstObj
	case firstArr >= 0:
		start = firstArr
	default:
		return "", errors.New("no JSON object or array found in model output")
	}
	sub := s[start:]
	end, err := extractBalancedJSONValue(sub, 0)
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(sub[:end+1]), nil
}

// ParseModelJSONFromOllamaHTTPBody parses the Ollama /api/generate JSON body, reads response string, then parses model JSON.
func ParseModelJSONFromOllamaHTTPBody(body []byte) (map[string]interface{}, error) {
	var top map[string]json.RawMessage
	if err := json.Unmarshal(body, &top); err != nil {
		return nil, &JSONParseError{
			Cause:                fmt.Errorf("ollama envelope invalid JSON: %w", err),
			RawModelPreview:      PreviewRunes(string(body), jsonParsePreviewRunes),
			SanitizedPreview:     "",
			JSONCandidatePreview: "",
		}
	}
	rawResp, ok := top["response"]
	if !ok {
		return nil, errors.New(`ollama envelope: missing "response" field`)
	}
	var respStr string
	if err := json.Unmarshal(rawResp, &respStr); err != nil {
		return nil, fmt.Errorf(`ollama envelope: "response" must be a JSON string: %w`, err)
	}
	respStr = strings.TrimSpace(respStr)
	if respStr == "" {
		return nil, errors.New(`ollama envelope: "response" is empty`)
	}
	return ParseModelJSONFromModelText(respStr)
}

// ParseModelJSONFromModelText sanitizes model text, extracts balanced JSON, unmarshals to a map (object root required).
func ParseModelJSONFromModelText(modelText string) (map[string]interface{}, error) {
	m, _, err := ParseModelJSONObjectFromModelText(modelText)
	return m, err
}

// ParseModelJSONObjectFromModelText is like ParseModelJSONFromModelText but returns JSON extraction diagnostics.
func ParseModelJSONObjectFromModelText(modelText string) (map[string]interface{}, JSONExtractionDiagnostics, error) {
	rawTrim := strings.TrimSpace(modelText)
	diag := JSONExtractionDiagnostics{
		DetectedThinkingBlock: ThinkingTraceRE.MatchString(rawTrim) || ModelTextHasRedactedThinking(rawTrim),
		DetectedMarkdownFence: ModelTextHasMarkdownFence(rawTrim),
	}
	sanitized := SanitizeModelOutput(modelText)
	jsonStr, err := ExtractJSON(sanitized)
	if err != nil {
		return nil, diag, err
	}
	if len(jsonStr) == 0 || jsonStr[0] != '{' {
		return nil, diag, errors.New("expected JSON object in model response")
	}
	diag.DetectedJSONCandidate = true
	diag.ExtractedJSONPreview = PreviewRunes(jsonStr, OllamaLogPreviewRunes)

	m, err := unmarshalModelJSONMap(jsonStr, rawTrim, sanitized)
	if err != nil {
		return nil, diag, err
	}
	return m, diag, nil
}

func repairLooseJSON(jsonBlock string) string {
	// Legacy multi-stage pipeline had aggressive JSON repairs; chapter JSON uses strict schema + extract.
	return jsonBlock
}

func unmarshalModelJSONMap(jsonBlock, rawModel, sanitized string) (map[string]interface{}, error) {
	var m map[string]interface{}
	if err := json.Unmarshal([]byte(jsonBlock), &m); err != nil {
		fixed := repairLooseJSON(jsonBlock)
		if err2 := json.Unmarshal([]byte(fixed), &m); err2 != nil {
			return nil, &JSONParseError{
				Cause:                err2,
				RawModelPreview:      PreviewRunes(rawModel, jsonParsePreviewRunes),
				SanitizedPreview:     PreviewRunes(sanitized, jsonParsePreviewRunes),
				JSONCandidatePreview: PreviewRunes(jsonBlock, jsonParsePreviewRunes),
			}
		}
		return m, nil
	}
	return m, nil
}
