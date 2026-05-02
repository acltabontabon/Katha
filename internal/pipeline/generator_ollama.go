package pipeline

import (
	"bytes"
	"encoding/json"
	"net/http"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/acltabontabon/katha/internal/domain"
	"github.com/acltabontabon/katha/internal/ollama"
)

// thinkingTraceRE strips Qwen-style reasoning wrappers that break naive {…} extraction.
var thinkingTraceRE = regexp.MustCompile(
	`(?is)\x3cthink\x3e.*?\x3c/think\x3e|` +
		`\x3cthinking\x3e.*?\x3c/thinking\x3e|` +
		`\x3credacted\x5fthinking\x3e.*?\x3c/redacted\x5fthinking\x3e`,
)

func stripThinkingTraces(s string) string {
	s = strings.TrimSpace(s)
	s = thinkingTraceRE.ReplaceAllString(s, "")
	s = strings.TrimSpace(s)
	low := strings.ToLower(s)
	for _, key := range []string{"```thinking", "```reasoning"} {
		idx := strings.Index(low, key)
		if idx < 0 {
			continue
		}
		rest := s[idx+len(key):]
		closeIdx := strings.Index(rest, "```")
		if closeIdx < 0 {
			continue
		}
		s = strings.TrimSpace(rest[closeIdx+3:])
		low = strings.ToLower(s)
	}
	return strings.TrimSpace(s)
}

const (
	stage3TotalPromptMax           = 9600
	ollamaStage3Timeout            = 180 * time.Second
	ollamaMaxGenerateResponseBytes = 32 << 20
)

func ollamaCloneInferenceOptions() map[string]any {
	return map[string]any{
		"temperature":    0.5,
		"top_p":          0.85,
		"repeat_penalty": 1.1,
		"num_ctx":        8192,
	}
}

func ollamaInferenceOptions(modelName string, opts ollamaCallOpts) map[string]any {
	o := ollamaCloneInferenceOptions()
	if !ollamaThinkFalseForModel(modelName) {
		return o
	}
	if opts.Stage3Narrative {
		o["temperature"] = 0.52
		o["top_p"] = 0.88
		o["repeat_penalty"] = 1.1
		o["num_predict"] = 1200
		return o
	}
	o["temperature"] = 0.35
	o["top_p"] = 0.82
	return o
}

type ollamaCallOpts struct {
	Format                    any
	ThinkFalse                bool
	Stage3Narrative           bool
	QwenAllowPrivateReasoning bool
}

const qwen3JSONHardInstructions = `Reason privately if needed, but do not reveal your reasoning. Return only the requested JSON object. No markdown, no code fences, no explanation, no prose outside JSON.

Return only valid JSON.
Do not include <think> blocks.
Do not include chain-of-thought in the output.
Do not wrap JSON in code fences.
Do not include prose before or after the JSON.

Your response must start with { and end with }.`

func qwenUserPromptOverhead() int {
	return len(qwen3JSONHardInstructions) + 2
}

func wrapQwen3UserIfNeeded(modelName, user string) string {
	if !ollamaThinkFalseForModel(modelName) {
		return user
	}
	return qwen3JSONHardInstructions + "\n" + strings.TrimSpace(user)
}

func wrapQwen3SystemIfNeeded(modelName, system string) string {
	if !ollamaThinkFalseForModel(modelName) {
		return strings.TrimSpace(system)
	}
	return strings.TrimSpace(system)
}

func ollamaThinkFalseForModel(modelName string) bool {
	m := strings.ToLower(strings.TrimSpace(modelName))
	return strings.HasPrefix(m, "qwen3") || strings.Contains(m, "qwen3:")
}

func ollamaFormatIsJSONObject(f any) bool {
	switch x := f.(type) {
	case json.RawMessage:
		s := bytes.TrimSpace(x)
		return len(s) > 0 && s[0] == '{'
	default:
		return false
	}
}

// OllamaJournalGenerator calls the local Ollama HTTP API for chapter generation.
type OllamaJournalGenerator struct {
	httpClient *http.Client
	cacheMu    sync.RWMutex
}

func NewOllamaJournalGenerator() *OllamaJournalGenerator {
	return &OllamaJournalGenerator{
		httpClient: &http.Client{Timeout: 0},
	}
}

var _ domain.JournalGenerator = (*OllamaJournalGenerator)(nil)

// DefaultJournalModel returns the bundled default model name.
func DefaultJournalModel() string {
	return ollama.DefaultModel
}
