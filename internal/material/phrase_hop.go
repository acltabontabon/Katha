package material

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/acltabontabon/katha/internal/domain"
)

const PhraseHopTimeout = 45 * time.Second

func RefineFragmentPhrases(
	ctx context.Context,
	caller ModelCaller,
	modelName string,
	repo string,
	rawSummaries []string,
	extractJSON func(string) (string, domain.GenerationStageDiagnostics, error),
	applyJSONDiag func(*domain.GenerationStageDiagnostics, string, any, string),
) ([]string, domain.GenerationStageDiagnostics, error) {
	diag := domain.GenerationStageDiagnostics{
		Stage:       "phrase_hop:" + repo,
		StartedAt:   time.Now().Format(time.RFC3339),
		FinalResult: "failed",
		TimeoutMs:   int64(PhraseHopTimeout / time.Millisecond),
	}
	lines := rawSummaries
	if len(lines) > 12 {
		lines = lines[:12]
	}
	payload, _ := json.Marshal(map[string][]string{"lines": lines})
	user := fmt.Sprintf(`Repository: %s
You receive commit/PR summary lines as JSON "lines". Return JSON {"phrases":["..."]} with 1–4 items. Each phrase must be exactly 2–4 lowercase words (no proper nouns required). No ellipses. No generic lone words like fix, update, merge, bump, chore. No commit hashes. JSON only.`, repo) + "\n" + string(payload)

	system := `You compress noisy development lines into short neutral phrases for a personal journal "before it became a chapter" section. JSON only.`
	start := time.Now()
	res, err := caller(ctx, modelName, system, user, PhraseHopTimeout, diag.Stage, OllamaCallOpts{
		Format:     json.RawMessage(`{"type":"object","properties":{"phrases":{"type":"array","items":{"type":"string"}}},"required":["phrases"]}`), // Simplified for now, or use a constant
		ThinkFalse: true,
	})
	diag.DurationMs = time.Since(start).Milliseconds()
	diag.PromptChars = len(user) + len(system)
	diag.ResponseStatus = res.Status
	if err != nil {
		diag.ErrorType = "http_error"
		diag.RawError = err.Error()
		return nil, diag, err
	}
	text := strings.TrimSpace(res.Text)
	extJ, extDiag, extErr := extractJSON(text)
	if extErr != nil {
		applyJSONDiag(&diag, text, extDiag, extJ)
		diag.ParseError = extErr.Error()
		return nil, diag, extErr
	}
	var out struct {
		Phrases []string `json:"phrases"`
	}
	if err := json.Unmarshal([]byte(extJ), &out); err != nil {
		diag.ParseError = err.Error()
		return nil, diag, err
	}
	var phrases []string
	seen := map[string]struct{}{}
	for _, p := range out.Phrases {
		p = strings.TrimSpace(strings.ToLower(p))
		p = strings.Join(strings.Fields(p), " ")
		if p == "" || strings.Contains(p, "…") || strings.Contains(p, "...") {
			continue
		}
		wc := len(strings.Fields(p))
		if wc < 2 || wc > 4 {
			continue
		}
		if _, ok := seen[p]; ok {
			continue
		}
		seen[p] = struct{}{}
		phrases = append(phrases, p)
		if len(phrases) >= 4 {
			break
		}
	}
	diag.FinalResult = "success"
	return phrases, diag, nil
}
