package quality

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/acltabontabon/katha/internal/domain"
	"github.com/acltabontabon/katha/internal/generation"
)

const titleRepairTimeout = 45 * time.Second

const titleRepairSystem = `You rewrite only the Katha chapter title. Output a single JSON object with key "title" (string). No markdown, no fences, no other keys.
The title must read like a human journal chapter name: grounded, specific, not corporate, not a comma-separated list of repositories or projects.
Do not list project names. Capture movement: what became clearer, less fragile, more connected, more usable, or more real. Prefer concrete verbs and nouns.
Use the same full-send hostile dev-journal voice—nasty hooks, bleak comedy, petty indictment of the WEEK—never a placid diary label nor a repo roll-call; never generic chaos cliché spine ("the codebase", "tiny fire", "goblin", "void", "chaos", "meanwhile", "somehow").`

// RepairChapterTitle calls the model once to replace an invalid title. Body and carryForward are unchanged.
//
// In-run only: the prompt below contains exclusively the current draft's
// title, body, and material-derived brief. No prior chapter titles are sent.
func RepairChapterTitle(
	ctx context.Context,
	caller generation.ModelCaller,
	model string,
	ch domain.ChapterNarrative,
	titleIssues []string,
	writingMode string,
	rangeLabel string,
	currentRange domain.TimeRange,
	briefBlock string,
	extractJSON func(string) (string, generation.JSONExtractionDiagnostics, error),
	applyJSONDiag func(*domain.GenerationStageDiagnostics, string, generation.JSONExtractionDiagnostics, string),
) (domain.ChapterNarrative, []domain.GenerationStageDiagnostics, error) {
	if len(titleIssues) == 0 {
		return ch, nil, nil
	}
	var body strings.Builder
	for i, p := range ch.Body {
		if i > 0 {
			body.WriteString("\n\n")
		}
		body.WriteString(strings.TrimSpace(p))
	}
	bodyStr := strings.TrimSpace(body.String())
	if len(bodyStr) > 4500 {
		bodyStr = bodyStr[:4500] + "…"
	}
	iss, _ := json.Marshal(titleIssues)
	bb := strings.TrimSpace(briefBlock)
	if len(bb) > 3500 {
		bb = bb[:3500] + "…"
	}
	user := fmt.Sprintf(`Rewrite only the title. Do not list project names. Capture the chapter's movement in 3–8 words. Keep it grounded in the material. Return JSON: { "title": "..." }

writingMode: %s
rangeLabel: %s
rangeStartUTC: %s
rangeEndUTC: %s
validationIssues JSON: %s
currentTitle: %q
yearBriefOrEmpty: %s
chapterBody (for grounding only; do not rewrite):
%s`,
		writingMode,
		rangeLabel,
		currentRange.From.UTC().Format(time.RFC3339Nano),
		currentRange.To.UTC().Format(time.RFC3339Nano),
		string(iss),
		strings.TrimSpace(ch.Title),
		bb,
		bodyStr,
	)

	diag := domain.GenerationStageDiagnostics{
		Stage:       "repair:title",
		StartedAt:   time.Now().Format(time.RFC3339),
		FinalResult: "failed",
		TimeoutMs:   int64(titleRepairTimeout / time.Millisecond),
	}
	start := time.Now()
	res, err := caller(ctx, model, titleRepairSystem, user, nil, titleRepairTimeout, diag.Stage, generation.OllamaCallOpts{
		Format:          generation.RepairTitleSchema(),
		ThinkFalse:      true,
		Stage3Narrative: true,
	})
	diag.DurationMs = time.Since(start).Milliseconds()
	diag.PromptChars = len(user) + len(titleRepairSystem)
	diag.ResponseStatus = res.Status
	if err != nil {
		diag.ErrorType = "http_error"
		diag.RawError = generation.SanitizeRawError(err)
		return ch, []domain.GenerationStageDiagnostics{diag}, err
	}

	extJ, extDiag, jerr := extractJSON(strings.TrimSpace(res.Text))
	generation.ApplyJSONExtractionToStageDiagnostics(&diag, res.Text, extDiag, extJ)
	if jerr != nil {
		diag.ParseError = jerr.Error()
		return ch, []domain.GenerationStageDiagnostics{diag}, jerr
	}

	var env struct {
		Title string `json:"title"`
	}
	if err := json.Unmarshal([]byte(extJ), &env); err != nil {
		diag.ParseError = "repair_title_unmarshal: " + err.Error()
		return ch, []domain.GenerationStageDiagnostics{diag}, err
	}

	out := ch
	out.Title = strings.TrimSpace(env.Title)
	if out.Title == "" {
		diag.ParseError = "repair_title_empty"
		return ch, []domain.GenerationStageDiagnostics{diag}, fmt.Errorf("empty title from repair")
	}
	diag.FinalResult = "success"
	applyJSONDiag(&diag, res.Text, extDiag, extJ)
	return out, []domain.GenerationStageDiagnostics{diag}, nil
}
