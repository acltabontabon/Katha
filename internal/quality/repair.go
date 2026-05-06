package quality

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/acltabontabon/katha/internal/domain"
	"github.com/acltabontabon/katha/internal/generation/modeljson"
)

const repairTimeout = 60 * time.Second

// ClosingRepairEligible is true when the only validation failures are on chapter.closingLine
// (the targeted closing-line repair pass can address them).
func ClosingRepairEligible(issues ChapterValidationIssues) bool {
	if len(issues.ClosingLine) == 0 {
		return false
	}
	return len(issues.Title) == 0 && len(issues.OpeningLine) == 0 && len(issues.Body) == 0 &&
		len(issues.Tags) == 0 && len(issues.ThreadLabel) == 0 && len(issues.ThreadSummary) == 0 &&
		len(issues.MaterialFragments) == 0 && len(issues.CarryForward) == 0
}

const closingRepairSystem = `You fix only the Katha field chapter.closingLine ("Line to Keep"). Match Katha's single voice: full-send hostile dev journal—bleak, melodramatic, savage ABOUT the slipped work/repos/tools/process, never sanitized corporate calm or LinkedIn fluff. Roast diffs/log reality with teeth; bleak self-own only when tethered to material. Never: slurs, hate, sexual degradation, gratuitous punching at coworkers or named third parties. Strong profanity is allowed when earned (including damn, hell, shit, fuck, bullshit, etc.). It is one margin-note sentence that could have come from the author after rereading the chapter—the sentence that survived the chapter—not a chapter summary, not a takeaway, not a motivational quote.

Output a single JSON object with key "closingLine" (one string, or null). No markdown, no fences, no other keys.

Allowed styles (pick one that fits the material and differs from the rejected line's shape): blunt lesson; future-self note; dry aside; lightly funny / casual; product insight; technical-but-human.

Banned shapes (never use—the validator rejects them): "X stopped being Y and started …"; "X mattered because …"; "The real work was not X — it was Y"; "X only works when Y"; "path … could follow"; "someone could follow"; "could be trusted"; "the setup felt"; "pieces … fit"; quiet promise, quiet shaping, felt real, journey, pieces connecting, foundation laid, progress was made, tools began to take shape, the work was about, and similar stock phrasing.

Rules for closingLine when non-null:
- Exactly one sentence; 8–28 words (aim 10–24).
- First-person when natural; not corporate; not fake-poetic. Profanity welcomed for sting; vicious toward work/evidence lines, never slurs/abusive digs at coworkers or non-you people beyond grounded self-own.
- Must name a concrete anchor from the supplied material or chapter body (tool, repo, flow, slip detail).
- Must read like a margin note (sharp, blunt, lightly funny, practical, or wry)—not a title echo, not a near-paraphrase of carryForward.oneSentence or carryForward.takeaway, not vague "things improved".
- No fake-depth shells (felt like, became real, it was a reminder that, this showed that, the chapter was about) unless the same sentence also uses a concrete hinge: because, when, once, after, by, instead of, or not … but.
- Do not reuse the same sentence structure as currentClosingLine.
- Do not use "The month" / "This month" unless writingMode is monthly_arc.

Do not reuse the same sentence structure. Pick a different style from the rejected one: blunt lesson, future-self note, dry aside, lightly funny, product insight, or technical-but-human.

Return only: {"closingLine": "..."} or {"closingLine": null}.`

// RepairChapter targets the current draft's closing line. The prompt below
// contains exclusively the current draft (title, opening, body, material) —
// no prior chapter content is sent. Anti-repetition relies on the intrinsic
// banned-shape rules in closingRepairSystem.
func RepairChapter(
	ctx context.Context,
	caller modeljson.ModelCaller,
	model string,
	ch domain.ChapterNarrative,
	issues ChapterValidationIssues,
	writingMode string,
	rangeLabel string,
	currentRange domain.TimeRange,
	materialJSON string,
	frags []domain.MaterialFragment,
	chapterTitle, openingLine, bodyJoined, yearBriefPromptBlock string,
	extractJSON func(string) (string, modeljson.JSONExtractionDiagnostics, error),
	applyJSONDiag func(*domain.GenerationStageDiagnostics, string, modeljson.JSONExtractionDiagnostics, string),
) (domain.ChapterNarrative, []string, []domain.GenerationStageDiagnostics, error) {
	if !ClosingRepairEligible(issues) {
		return ch, nil, nil, nil
	}
	if len(issues.ClosingLine) == 0 {
		return ch, nil, nil, nil
	}

	var hints []string
	for _, f := range frags {
		if s := strings.TrimSpace(f.Source); s != "" {
			hints = append(hints, s)
		}
	}
	iss, _ := json.Marshal(issues.ClosingLine)
	cfOne := ""
	cfTakeaway := ""
	if ch.CarryForward != nil {
		cfOne = strings.TrimSpace(ch.CarryForward.OneSentence)
		cfTakeaway = strings.TrimSpace(ch.CarryForward.Takeaway)
	}
	cur := ""
	if ch.ClosingLine != nil {
		cur = strings.TrimSpace(*ch.ClosingLine)
	}
	mj := domain.TruncateRunes(strings.TrimSpace(materialJSON), 8000)
	body := domain.TruncateRunes(strings.TrimSpace(bodyJoined), 8000)
	yb := domain.TruncateRunes(strings.TrimSpace(yearBriefPromptBlock), 6000)
	user := fmt.Sprintf(`writingMode: %s
rangeLabel: %s
rangeStartUTC: %s
rangeEndUTC: %s
chapterTitle: %q
openingLine: %q
chapterBody (paragraphs joined; for grounding only): %s
yearBriefPromptBlock (may be empty): %s
materialJSON (trimmed): %s
materialRepoHints: %s
carryForward.oneSentence (do not copy or near-paraphrase as closingLine): %q
carryForward.takeaway (field_note; do not copy or near-paraphrase): %q
validationIssues JSON: %s
currentClosingLine: %q

Return JSON only: {"closingLine": "<one sentence, 8–28 words, or null>"}`,
		writingMode,
		rangeLabel,
		currentRange.From.UTC().Format(time.RFC3339Nano),
		currentRange.To.UTC().Format(time.RFC3339Nano),
		chapterTitle,
		openingLine,
		body,
		yb,
		mj,
		strings.Join(hints, ", "),
		cfOne,
		cfTakeaway,
		string(iss),
		cur,
	)

	diag := domain.GenerationStageDiagnostics{
		Stage:       "repair:closing_line",
		StartedAt:   time.Now().Format(time.RFC3339),
		FinalResult: "failed",
		TimeoutMs:   int64(repairTimeout / time.Millisecond),
	}
	start := time.Now()
	res, err := caller(ctx, model, closingRepairSystem, user, nil, repairTimeout, diag.Stage, modeljson.OllamaCallOpts{
		Format:          modeljson.RepairClosingJSONSchema,
		ThinkFalse:      true,
		Stage3Narrative: true,
	})
	diag.DurationMs = time.Since(start).Milliseconds()
	diag.PromptChars = len(user) + len(closingRepairSystem)
	diag.ResponseStatus = res.Status
	if err != nil {
		diag.ErrorType = "http_error"
		diag.RawError = modeljson.SanitizeRawError(err)
		return ch, nil, []domain.GenerationStageDiagnostics{diag}, err
	}

	extJ, extDiag, jerr := extractJSON(strings.TrimSpace(res.Text))
	modeljson.ApplyJSONExtractionToStageDiagnostics(&diag, res.Text, extDiag, extJ)
	if jerr != nil {
		diag.ParseError = jerr.Error()
		return ch, nil, []domain.GenerationStageDiagnostics{diag}, jerr
	}

	var envelope struct {
		ClosingLine *string `json:"closingLine"`
	}
	if err := json.Unmarshal([]byte(extJ), &envelope); err != nil {
		diag.ParseError = "repair_closing_unmarshal: " + err.Error()
		return ch, nil, []domain.GenerationStageDiagnostics{diag}, err
	}

	out := ch
	if envelope.ClosingLine != nil {
		s := strings.TrimSpace(*envelope.ClosingLine)
		if s == "" {
			out.ClosingLine = nil
		} else {
			out.ClosingLine = &s
		}
	} else {
		out.ClosingLine = nil
	}
	diag.FinalResult = "success"
	applyJSONDiag(&diag, res.Text, extDiag, extJ)
	return out, []string{"closingLine"}, []domain.GenerationStageDiagnostics{diag}, nil
}
