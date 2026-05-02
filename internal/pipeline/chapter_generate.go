package pipeline

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/acltabontabon/katha/internal/domain"
	"github.com/acltabontabon/katha/internal/generation"
	"github.com/acltabontabon/katha/internal/material"
	"github.com/acltabontabon/katha/internal/ollama"
	"github.com/acltabontabon/katha/internal/prompt"
	"github.com/acltabontabon/katha/internal/quality"
	"github.com/acltabontabon/katha/internal/yearbrief"
)

type Pipeline struct {
	Generator domain.JournalGenerator
}

func (p *Pipeline) Generate(ctx context.Context, rangeActivity domain.RangeActivity, _ domain.WeeklyActivity, rawActivities []domain.RawActivity, req domain.GenerationRequest) (domain.Katha, error) {
	g, ok := p.Generator.(*generation.OllamaJournalGenerator)
	if !ok {
		return domain.Katha{}, fmt.Errorf("pipeline only supports OllamaJournalGenerator currently")
	}
	modelName := strings.TrimSpace(req.ModelName)
	if modelName == "" {
		modelName = ollama.DefaultModel
	}
	startedAt := time.Now()
	diag := domain.GenerationDiagnostics{
		Provider:      "ollama",
		ModelName:     modelName,
		Endpoint:      ollama.APIURL(""),
		StartedAt:     startedAt.Format(time.RFC3339),
		ActivityCount: len(rangeActivity.Activities),
	}
	emit := req.OnGenerationProgress
	if emit != nil {
		emit(domain.GenerationProgress{Stage: "material_prep", Label: "Analyzing development activity..."})
	}
	writingMode := string(domain.WritingModeForChapterPrompt(rangeActivity.Range))
	provider := inferProviderFromRaw(rawActivities)
	_, _, rangeLabel := domain.ChapterRangePresentation(rangeActivity.Range)

	var (
		mat   domain.ChapterMaterial
		src   domain.ChapterSourceTouched
		brief *yearbrief.YearBrief
	)
	if writingMode == "year_to_date" {
		yb, ybSrc, ybDiag := yearbrief.BuildYearBrief(rangeActivity, provider)
		brief = &yb
		src = ybSrc
		mat = yb.ToChapterMaterial()
		diag.CompressedThemeCount = ybDiag.ThemeCount
		diag.FinalPromptMaterialCount = ybDiag.FinalMaterialCount
	} else {
		mat, src = material.BuildChapterMaterial(rangeActivity, provider)
		// Optional phrase hop for noisy fragment groups (skipped for YTD: Year Brief is already deterministic).
		var phraseDiags []domain.GenerationStageDiagnostics
		for i := range mat.Fragments {
			if material.FragmentGroupNeedsPhraseHop(mat.Fragments[i]) {
				raws := rawSummariesForRepo(rangeActivity, mat.Fragments[i].Source)
				phrases, d, err := material.RefineFragmentPhrases(ctx, func(ctx context.Context, modelName string, systemPrompt string, userPrompt string, timeout time.Duration, stageName string, opts material.OllamaCallOpts) (material.StageResult, error) {
					res, err := g.CallOllama(ctx, modelName, systemPrompt, userPrompt, nil, timeout, stageName, generation.OllamaCallOpts{
						Format:                    opts.Format,
						ThinkFalse:                opts.ThinkFalse,
						Stage3Narrative:           opts.Stage3Narrative,
						QwenAllowPrivateReasoning: opts.QwenAllowPrivateReasoning,
					})
					return material.StageResult{Text: res.Text, Status: res.Status}, err
				}, modelName, mat.Fragments[i].Source, raws, func(s string) (string, domain.GenerationStageDiagnostics, error) {
					jsonStr, diag, err := generation.ExtractJSONFromModelOutput(s)
					d := domain.GenerationStageDiagnostics{}
					generation.ApplyJSONExtractionToStageDiagnostics(&d, s, diag, jsonStr)
					return jsonStr, d, err
				}, func(diag *domain.GenerationStageDiagnostics, rawModel string, extDiag any, extJSON string) {
					ed, ok := extDiag.(domain.GenerationStageDiagnostics)
					if ok {
						diag.DetectedThinkingBlock = ed.DetectedThinkingBlock
						diag.DetectedMarkdownFence = ed.DetectedMarkdownFence
						diag.DetectedJSONCandidate = ed.DetectedJSONCandidate
						diag.ExtractedJSONPreview = ed.ExtractedJSONPreview
						diag.RawModelOutputPreview = ed.RawModelOutputPreview
					}
				})
				phraseDiags = append(phraseDiags, d)
				if err == nil && len(phrases) > 0 {
					mat.Fragments[i].Details = phrases
				}
			}
		}
		diag.PhraseHopDiagnostics = phraseDiags
	}
	diag.SourceTouched = src

	if emit != nil {
		emit(domain.GenerationProgress{Stage: "prompt_build", Label: "Constructing chapter prompt..."})
	}
	var pb string
	if brief != nil {
		pb = brief.PromptBlock()
	}
	userPrompt := prompt.BuildChapterUserPromptWithBrief(rangeLabel, writingMode, req.ChapterOrdinal, mat, pb, req.RecentTitles, req.RecentClosingLines, req.RecentArchiveHints)

	yearTD := writingMode == "year_to_date"
	stage1Diag := domain.GenerationStageDiagnostics{
		Stage:     "chapter",
		StartedAt: time.Now().Format(time.RFC3339),
		TimeoutMs: int64(generation.OllamaStage3Timeout / time.Millisecond),
	}
	stage1Diag.PromptChars = len(userPrompt)
	diag.PromptChars = len(userPrompt)

	if emit != nil {
		emit(domain.GenerationProgress{Stage: "generation", Label: "Generating your journal chapter..."})
	}
	startGen := time.Now()
	res, err := g.CallOllama(ctx, modelName, prompt.KathaChapterSystemPrompt(), userPrompt, nil, generation.OllamaStage3Timeout, stage1Diag.Stage, generation.OllamaCallOpts{
		Format:          generation.OllamaChapterGenerateFormat(yearTD),
		ThinkFalse:      true,
		Stage3Narrative: true,
	})
	diag.Stage1 = stage1Diag
	diag.Stage1.DurationMs = time.Since(startGen).Milliseconds()
	diag.Stage1.ResponseStatus = res.Status
	if err != nil {
		diag.Stage1.FinalResult = "failed"
		diag.Stage1.ErrorType = "http_error"
		diag.Stage1.RawError = generation.SanitizeRawError(err)
		diag.FinalResult = "failed"
		diag.FailedStage = "chapter"
		diag.DurationMs = time.Since(startedAt).Milliseconds()
		return domain.Katha{Generation: domain.GenerationInfo{Diagnostics: diag}}, generation.WithGenerationDiagnostics(diag, err)
	}

	rawModel := res.Text
	extJ, extDiag, jerr := generation.ExtractJSONFromModelOutput(rawModel)
	generation.ApplyJSONExtractionToStageDiagnostics(&diag.Stage1, rawModel, extDiag, extJ)

	if jerr != nil {
		diag.Stage1.FinalResult = "failed"
		diag.Stage1.ParseError = jerr.Error()
		if emit != nil {
			emit(domain.GenerationProgress{Stage: "repair:json", Label: "Repairing JSON structure..."})
		}
		diag.RepairAttempted = true
		repairSchema := generation.OllamaChapterRepairSchema(yearTD)
		repaired, rdiag, rerr := generation.RepairJSON(ctx, func(ctx context.Context, modelName string, systemPrompt string, userPrompt string, keepAlive any, timeout time.Duration, stageName string, opts generation.OllamaCallOpts) (generation.StageResult, error) {
			return g.CallOllama(ctx, modelName, systemPrompt, userPrompt, keepAlive, timeout, stageName, opts)
		}, modelName, rawModel, repairSchema, generation.ExtractJSONFromModelOutput, func(diag *domain.GenerationStageDiagnostics, rawModel string, extDiag generation.JSONExtractionDiagnostics, extJSON string) {
			generation.ApplyJSONExtractionToStageDiagnostics(diag, rawModel, extDiag, extJSON)
		})
		diag.JSONRepair = rdiag
		if rerr != nil {
			diag.RepairSucceeded = false
			diag.FinalResult = "failed"
			diag.FailedStage = "json_repair"
			diag.DurationMs = time.Since(startedAt).Milliseconds()
			return domain.Katha{Generation: domain.GenerationInfo{Diagnostics: diag}}, generation.WithGenerationDiagnostics(diag, rerr)
		}
		diag.RepairSucceeded = true
		extJ = repaired
	}

	var chapter struct {
		C domain.ChapterNarrative `json:"chapter"`
	}
	if err := json.Unmarshal([]byte(extJ), &chapter); err != nil {
		diag.Stage1.FinalResult = "failed"
		diag.Stage1.ParseError = "unmarshal_chapter_json: " + err.Error()
		if emit != nil {
			emit(domain.GenerationProgress{Stage: "repair:json", Label: "Repairing JSON structure..."})
		}
		diag.RepairAttempted = true
		repairSchema := generation.OllamaChapterRepairSchema(yearTD)
		repaired, rdiag, rerr := generation.RepairJSON(ctx, func(ctx context.Context, modelName string, systemPrompt string, userPrompt string, keepAlive any, timeout time.Duration, stageName string, opts generation.OllamaCallOpts) (generation.StageResult, error) {
			return g.CallOllama(ctx, modelName, systemPrompt, userPrompt, keepAlive, timeout, stageName, opts)
		}, modelName, extJ, repairSchema, generation.ExtractJSONFromModelOutput, func(d *domain.GenerationStageDiagnostics, rawModel string, extDiag generation.JSONExtractionDiagnostics, extJSON string) {
			generation.ApplyJSONExtractionToStageDiagnostics(d, rawModel, extDiag, extJSON)
		})
		diag.JSONRepair = rdiag
		if rerr != nil {
			diag.RepairSucceeded = false
			diag.FinalResult = "failed"
			diag.FailedStage = "json_repair"
			diag.DurationMs = time.Since(startedAt).Milliseconds()
			return domain.Katha{Generation: domain.GenerationInfo{Diagnostics: diag}}, generation.WithGenerationDiagnostics(diag, rerr)
		}
		diag.RepairSucceeded = true
		extJ = repaired
		chapter = struct {
			C domain.ChapterNarrative `json:"chapter"`
		}{}
		if err := json.Unmarshal([]byte(extJ), &chapter); err != nil {
			diag.Stage1.ParseError = "unmarshal_after_json_repair: " + err.Error()
			diag.RepairSucceeded = false
			diag.FinalResult = "failed"
			diag.FailedStage = "chapter"
			diag.DurationMs = time.Since(startedAt).Milliseconds()
			return domain.Katha{Generation: domain.GenerationInfo{Diagnostics: diag}}, generation.WithGenerationDiagnostics(diag, err)
		}
	}
	diag.Stage1.FinalResult = "success"
	ch := chapter.C
	ch.RangeLabel = rangeLabel
	quality.NormalizeChapterCarryForwardInPlace(&ch)

	if emit != nil {
		emit(domain.GenerationProgress{Stage: "validation", Label: "Validating grounded writing..."})
	}
	relax := quality.ComputeSimilarityRelaxContext(rangeActivity.Range, mat.Fragments, req.RecentDedup)
	validateCh := func(opts *quality.ChapterValidateOpts) quality.ChapterValidationIssues {
		return quality.ValidateGeneratedChapter(ch, mat.Thread, mat.Fragments, req.RecentTitles, req.RecentClosingLines, req.RecentArchiveHints, req.RecentDedup, rangeActivity.Range, writingMode, relax, opts)
	}
	firstIssues := validateCh(nil)
	origTitle := strings.TrimSpace(ch.Title)
	var contentRepairDiags []domain.GenerationStageDiagnostics
	var repairedFields []string

	briefBlock := ""
	if brief != nil {
		briefBlock = brief.PromptBlock()
	}

	if len(firstIssues.Title) > 0 {
		if emit != nil {
			emit(domain.GenerationProgress{Stage: "repair:title", Label: "Refining chapter title..."})
		}
		chTitle, titleDiags, titleErr := quality.RepairChapterTitle(ctx, func(ctx context.Context, modelName string, systemPrompt string, userPrompt string, keepAlive any, timeout time.Duration, stageName string, opts generation.OllamaCallOpts) (generation.StageResult, error) {
			return g.CallOllama(ctx, modelName, systemPrompt, userPrompt, keepAlive, timeout, stageName, opts)
		}, modelName, ch, firstIssues.Title, writingMode, rangeLabel, rangeActivity.Range, briefBlock, req.RecentTitles, generation.ExtractJSONFromModelOutput, func(d *domain.GenerationStageDiagnostics, rawModel string, extDiag generation.JSONExtractionDiagnostics, extJSON string) {
			generation.ApplyJSONExtractionToStageDiagnostics(d, rawModel, extDiag, extJSON)
		})
		contentRepairDiags = append(contentRepairDiags, titleDiags...)
		if titleErr != nil {
			log.Printf("katha pipeline: title repair failed: %v", titleErr)
		} else {
			ch = chTitle
			quality.NormalizeChapterCarryForwardInPlace(&ch)
		}
		if rem := validateCh(nil); len(rem.Title) > 0 {
			ch.Title = quality.DeriveDeterministicChapterTitle(ch, mat, writingMode)
			quality.NormalizeChapterCarryForwardInPlace(&ch)
		}
		if strings.TrimSpace(ch.Title) != origTitle {
			repairedFields = append(repairedFields, "title")
		}
	}

	midIssues := validateCh(nil)
	if midIssues.Any() && quality.ClosingRepairEligible(midIssues) {
		if emit != nil {
			emit(domain.GenerationProgress{Stage: "repair:content", Label: "Refining chapter quality..."})
		}
		matJSON, _ := json.Marshal(mat)
		bodyJoined := strings.Join(ch.Body, "\n\n")
		repairedCh, closingFields, repairDiags, repairErr := quality.RepairChapter(ctx, func(ctx context.Context, modelName string, systemPrompt string, userPrompt string, keepAlive any, timeout time.Duration, stageName string, opts generation.OllamaCallOpts) (generation.StageResult, error) {
			return g.CallOllama(ctx, modelName, systemPrompt, userPrompt, keepAlive, timeout, stageName, opts)
		}, modelName, ch, midIssues, writingMode, rangeLabel, rangeActivity.Range, string(matJSON), mat.Fragments, req.RecentTitles, req.RecentClosingLines, req.RecentArchiveHints, strings.TrimSpace(ch.Title), strings.TrimSpace(ch.OpeningLine), bodyJoined, briefBlock, generation.ExtractJSONFromModelOutput, func(diag *domain.GenerationStageDiagnostics, rawModel string, extDiag generation.JSONExtractionDiagnostics, extJSON string) {
			generation.ApplyJSONExtractionToStageDiagnostics(diag, rawModel, extDiag, extJSON)
		})
		contentRepairDiags = append(contentRepairDiags, repairDiags...)
		diag.ContentRepairDiagnostics = contentRepairDiags
		if repairErr != nil {
			log.Printf("katha pipeline: content repair failed: %v", repairErr)
		} else {
			ch = repairedCh
			quality.NormalizeChapterCarryForwardInPlace(&ch)
		}
		repairedFields = append(repairedFields, closingFields...)
		afterIssues := validateCh(nil)
		applyContentRepairDiagnostics(&diag, firstIssues, afterIssues, repairedFields)

		if writingMode == "year_to_date" && afterIssues.Any() {
			opts := yearbrief.PolishYTDAfterContentRepair(&ch, &mat, brief, req.RecentTitles, req.RecentClosingLines, afterIssues, &diag)
			if opts != nil {
				_ = validateCh(opts)
			}
		}
	} else if firstIssues.Any() || len(repairedFields) > 0 {
		diag.ContentRepairDiagnostics = contentRepairDiags
		afterIssues := validateCh(nil)
		applyContentRepairDiagnostics(&diag, firstIssues, afterIssues, repairedFields)

		if writingMode == "year_to_date" && afterIssues.Any() {
			opts := yearbrief.PolishYTDAfterContentRepair(&ch, &mat, brief, req.RecentTitles, req.RecentClosingLines, afterIssues, &diag)
			if opts != nil {
				_ = validateCh(opts)
			}
		}
	} else {
		diag.ContentRepairDiagnostics = contentRepairDiags
		diag.ContentRepairSucceeded = "none_needed"
	}

	quality.ApplyClosingLineOptionalDrop(&ch, &diag, mat.Thread, mat.Fragments, req.RecentTitles, req.RecentClosingLines, req.RecentArchiveHints, req.RecentDedup, rangeActivity.Range, writingMode, relax, nil)
	if diag.ContentRepairAttempted {
		rem := validateCh(nil)
		setContentRepairSucceeded(&diag, rem)
	}

	if writingMode == "monthly_arc" || writingMode == "year_to_date" {
		ch.Thread = generation.SynthesizeThreadFromCarryForward(ch.CarryForward)
	} else {
		ch.Thread = mat.Thread
	}
	quality.ScrubCarryForwardInPlace(&ch)

	diag.FinalResult = "success"
	diag.DurationMs = time.Since(startedAt).Milliseconds()
	return AssemblePersistedKatha(rangeActivity, ch, mat, src, diag), nil
}

func applyContentRepairDiagnostics(diag *domain.GenerationDiagnostics, before quality.ChapterValidationIssues, after quality.ChapterValidationIssues, repairedFields []string) {
	if diag == nil || !before.Any() {
		return
	}
	diag.ContentRepairAttempted = true
	diag.ContentRepairFields = repairedFields
	diag.ValidationReasonsBeforeRepair = quality.FlattenChapterValidationIssues(before)
	if after.Any() {
		diag.ValidationReasonsAfterRepair = quality.FlattenChapterValidationIssues(after)
	}
}

func setContentRepairSucceeded(diag *domain.GenerationDiagnostics, finalIssues quality.ChapterValidationIssues) {
	if diag == nil || !diag.ContentRepairAttempted {
		return
	}
	if !finalIssues.Any() {
		if len(diag.OptionalFieldsDropped) > 0 {
			diag.ContentRepairSucceeded = "partial"
		} else {
			diag.ContentRepairSucceeded = "full"
		}
	} else {
		diag.ContentRepairSucceeded = "failed"
	}
}

func inferProviderFromRaw(raw []domain.RawActivity) string {
	for _, a := range raw {
		if strings.Contains(strings.ToLower(a.Repo), "github.com") {
			return "github"
		}
		if strings.Contains(strings.ToLower(a.Repo), "gitlab.com") {
			return "gitlab"
		}
	}
	return "github"
}

func rawSummariesForRepo(ra domain.RangeActivity, repo string) []string {
	var out []string
	for _, a := range ra.Activities {
		if a.Repo == repo {
			out = append(out, a.Summary)
		}
	}
	return out
}
