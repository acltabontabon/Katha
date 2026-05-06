// Package generation drives Katha's chapter writing against a local Ollama
// instance.
//
// Stateless contract:
//
//   - Ollama does not persist memory between HTTP calls. Every Katha request
//     to /api/generate is fully self-contained: each call carries its own
//     `system` and `prompt` payload, and Ollama returns a response that is
//     not retained on the server beyond loaded model weights.
//   - Katha never uses /api/chat. There is no message history, no chat
//     transcript, and no carry-over between requests.
//   - Any "continuity" the user perceives across runs would have to be
//     injected by Katha into the next prompt. Katha intentionally injects
//     none: prompts only describe the currently selected range's activity
//     (plus, during in-run repair, the current draft).
//
// Recent chapter titles, closing lines, narrative excerpts, and dedup
// metadata are NOT loaded from SQLite into prompts and are NOT consulted
// by validators. The repository methods that expose them remain available
// for the archive UI but are no longer wired into the generation path.
package generation

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/acltabontabon/katha/internal/domain"
	"github.com/acltabontabon/katha/internal/generation/modeljson"
	"github.com/acltabontabon/katha/internal/ollama"
)

// thinkingTraceRE strips Qwen-style reasoning wrappers that break naive {…} extraction.
var ThinkingTraceRE = regexp.MustCompile(
	`(?is)\x3cthink\x3e.*?\x3c/think\x3e|` +
		`\x3cthinking\x3e.*?\x3c/thinking\x3e|` +
		`\x3credacted\x5fthinking\x3e.*?\x3c/redacted\x5fthinking\x3e`,
)

func StripThinkingTraces(s string) string {
	s = strings.TrimSpace(s)
	s = ThinkingTraceRE.ReplaceAllString(s, "")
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
	Stage3TotalPromptMax           = 9600
	OllamaStage3Timeout            = 180 * time.Second
	OllamaMaxGenerateResponseBytes = 32 << 20
)

func OllamaCloneInferenceOptions() map[string]any {
	return map[string]any{
		"temperature":    0.5,
		"top_p":          0.85,
		"repeat_penalty": 1.1,
		"num_ctx":        8192,
	}
}

func OllamaInferenceOptions(modelName string, opts modeljson.OllamaCallOpts) map[string]any {
	o := OllamaCloneInferenceOptions()
	if !OllamaThinkFalseForModel(modelName) {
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

const Qwen3JSONHardInstructions = `Reason privately if needed, but do not reveal your reasoning. Return only the requested JSON object. No markdown, no code fences, no explanation, no prose outside JSON.

Return only valid JSON.
Do not include <think> blocks.
Do not include chain-of-thought in the output.
Do not wrap JSON in code fences.
Do not include prose before or after the JSON.

Your response must start with { and end with }.`

func QwenUserPromptOverhead() int {
	return len(Qwen3JSONHardInstructions) + 2
}

func WrapQwen3UserIfNeeded(modelName, user string) string {
	if !OllamaThinkFalseForModel(modelName) {
		return user
	}
	return Qwen3JSONHardInstructions + "\n" + strings.TrimSpace(user)
}

func WrapQwen3SystemIfNeeded(modelName, system string) string {
	if !OllamaThinkFalseForModel(modelName) {
		return strings.TrimSpace(system)
	}
	return strings.TrimSpace(system)
}

func OllamaThinkFalseForModel(modelName string) bool {
	m := strings.ToLower(strings.TrimSpace(modelName))
	return strings.HasPrefix(m, "qwen3") || strings.Contains(m, "qwen3:")
}

func OllamaFormatIsJSONObject(f any) bool {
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

func (g *OllamaJournalGenerator) Generate(ctx context.Context, rangeActivity domain.RangeActivity, weekly domain.WeeklyActivity, rawActivities []domain.RawActivity, req domain.GenerationRequest) (domain.Katha, error) {
	return domain.Katha{}, nil // Overwritten by pipeline
}

var _ domain.JournalGenerator = (*OllamaJournalGenerator)(nil)

// DefaultJournalModel returns the bundled default model name.
func DefaultJournalModel() string {
	return ollama.DefaultModel
}
