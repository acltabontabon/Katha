package pipeline

import (
	"context"
	"encoding/json"
	"strings"
	"time"

	"github.com/acltabontabon/katha/internal/domain"
	"github.com/acltabontabon/katha/internal/ollama"
)

func (g *OllamaJournalGenerator) Generate(ctx context.Context, rangeActivity domain.RangeActivity, _ domain.WeeklyActivity, rawActivities []domain.RawActivity, req domain.GenerationRequest) (domain.Katha, error) {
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
		emit(domain.GenerationProgress{Stage: "synthesis", Label: "Turning fragments into a chapter…", Progress: 40})
	}

	provider := inferProviderFromRaw(rawActivities)
	writingMode := domain.WritingModeForChapterPrompt(rangeActivity.Range)
	_, _, rangeLabel := domain.ChapterRangePresentation(rangeActivity.Range)

	var (
		material domain.ChapterMaterial
		src      domain.ChapterSourceTouched
		brief    *YearBrief
	)
	if writingMode == "year_to_date" {
		yb, ybSrc, ybDiag := BuildYearBrief(rangeActivity, provider)
		brief = &yb
		src = ybSrc
		material = yb.ToChapterMaterial()
		diag.CompressedThemeCount = ybDiag.ThemeCount
		diag.FinalPromptMaterialCount = ybDiag.FinalMaterialCount
	} else {
		material, src = BuildChapterMaterial(rangeActivity, provider)
		// Optional phrase hop for noisy fragment groups (skipped for YTD: Year Brief is already deterministic).
		var phraseDiags []domain.GenerationStageDiagnostics
		for i := range material.Fragments {
			if FragmentGroupNeedsPhraseHop(material.Fragments[i]) {
				raws := rawSummariesForRepo(rangeActivity, material.Fragments[i].Source)
				phrases, d, err := g.refineFragmentPhrases(ctx, modelName, material.Fragments[i].Source, raws)
				phraseDiags = append(phraseDiags, d)
				if err == nil && len(phrases) > 0 {
					material.Fragments[i].Details = phrases
					diag.PhraseHopsUsed++
				}
			}
		}
		diag.Stages = append(diag.Stages, phraseDiags...)
		diag.FinalPromptMaterialCount = countMaterialDetails(material)
	}

	if emit != nil {
		emit(domain.GenerationProgress{Stage: "final_story", Label: "Writing in your voice…", Progress: 62})
	}

	matForPrompt := material
	user := buildChapterUserPromptWithBrief(
		rangeLabel,
		writingMode,
		req.ChapterOrdinal,
		matForPrompt,
		brief,
		req.RecentTitles,
		req.RecentClosingLines,
		req.RecentNarrativeHints,
	)
	if ollamaThinkFalseForModel(modelName) && len(user) > stage3TotalPromptMax-2000 {
		user = truncateRunes(user, stage3TotalPromptMax-2000)
	}

	chapterSchema := ollamaChapterJSONSchema
	if writingMode == "year_to_date" {
		chapterSchema = ollamaChapterYTDJSONSchema
	}

	promptChars := len(kathaChapterSystemPrompt) + len(user)
	stageDiag := domain.GenerationStageDiagnostics{
		Stage:       "chapter",
		StartedAt:   time.Now().Format(time.RFC3339),
		FinalResult: "failed",
		TimeoutMs:   int64(ollamaStage3Timeout / time.Millisecond),
		RepoCount:   src.ScannedSources,
	}
	t0 := time.Now()
	res, err := g.callOllama(ctx, modelName, kathaChapterSystemPrompt, user, nil, ollamaStage3Timeout, "chapter", ollamaCallOpts{
		Format:                    chapterSchema,
		ThinkFalse:                true,
		Stage3Narrative:           true,
		QwenAllowPrivateReasoning: true,
	})
	stageDiag.DurationMs = time.Since(t0).Milliseconds()
	stageDiag.PromptChars = promptChars
	stageDiag.ResponseStatus = res.status
	diag.PromptChars = promptChars
	diag.RepoCount = src.ScannedSources
	diag.SelectedCommits = countCommits(rangeActivity)

	if err != nil {
		ge := classifyGenerationError(err)
		stageDiag.ErrorType = ge.Code
		stageDiag.RawError = sanitizeRawError(ge.Cause)
		diag.Stages = append(diag.Stages, stageDiag)
		diag.DurationMs = time.Since(startedAt).Milliseconds()
		diag.FinalResult = "failed"
		diag.FailedStage = "chapter"
		diag.ErrorType = ge.Code
		diag.RawError = sanitizeRawError(ge.Cause)
		return domain.Katha{}, &GenerationError{
			Code: ge.Code, Reason: (&GenerationError{Code: ge.Code, Cause: ge.Cause}).FriendlyMessage(),
			Cause: ge.Cause, Diagnostics: diag,
		}
	}

	ch, perr := parseChapterLLMOutput(res.text, req.ChapterOrdinal, writingMode)
	if perr != nil {
		stageDiag.ErrorType = "json_parse_failed"
		stageDiag.ParseError = perr.Error()
		extJ, extDiag, _ := extractJSONFromModelOutput(res.text)
		ApplyJSONExtractionToStageDiagnostics(&stageDiag, res.text, extDiag, extJ)
		diag.Stages = append(diag.Stages, stageDiag)

		if IsStructuralJSONError(perr) {
			diag.RepairAttempted = true
			repaired, repairDiag, rerr := g.repairChapterJSON(ctx, modelName, res.text, chapterSchema)
			diag.Stages = append(diag.Stages, repairDiag)
			if rerr == nil {
				if rch, perr2 := parseChapterLLMOutput(repaired, req.ChapterOrdinal, writingMode); perr2 == nil {
					diag.RepairSucceeded = true
					ch = rch
					perr = nil
				} else {
					diag.ParseError = perr2.Error()
				}
			}
		}

		if perr != nil {
			diag.DurationMs = time.Since(startedAt).Milliseconds()
			diag.FinalResult = "failed"
			diag.FailedStage = "chapter"
			diag.ErrorType = "json_parse_failed"
			diag.ParseError = perr.Error()
			return domain.Katha{}, &GenerationError{
				Code:   "json_parse_failed",
				Reason: (&GenerationError{Code: "json_parse_failed", Cause: perr}).FriendlyMessage(),
				Cause:  perr, Diagnostics: diag,
			}
		}
	} else {
		stageDiag.FinalResult = "success"
		diag.Stages = append(diag.Stages, stageDiag)
	}

	repairs := 0
	matJSON, _ := json.Marshal(material)

	ScrubCarryForwardInPlace(&ch)
	normalizeChapterCarryForwardInPlace(&ch)
	material.Thread = SynthesizeThreadFromCarryForward(ch.CarryForward)

	relax := ComputeSimilarityRelaxContext(rangeActivity.Range, material.Fragments, req.RecentChapters)
	issues := ValidateGeneratedChapter(ch, material.Thread, material.Fragments, req.RecentTitles, req.RecentClosingLines, req.RecentNarrativeHints, req.RecentChapters, writingMode, relax, nil)
	firstIssues := issues
	var repairedFields []string
	if issues.any() {
		if len(issues.Title) > 0 {
			if t, d, e := g.repairTitle(ctx, modelName, ch.Title, req.RecentTitles, req.RecentNarrativeHints, writingMode, string(matJSON)); e == nil && t != "" {
				ch.Title = t
				repairs++
				repairedFields = append(repairedFields, "title")
				diag.Stages = append(diag.Stages, d)
			}
		}
		if len(issues.OpeningLine) > 0 {
			if o, d, e := g.repairOpening(ctx, modelName, ch.OpeningLine, writingMode, string(matJSON)); e == nil && o != "" {
				ch.OpeningLine = o
				repairs++
				repairedFields = append(repairedFields, "openingLine")
				diag.Stages = append(diag.Stages, d)
			}
		}
		if len(issues.Body) > 0 {
			b, d, e := g.repairBody(ctx, modelName, ch.Body, strings.Join(issues.Body, "; "), writingMode, string(matJSON), material.Fragments)
			if e == nil && len(b) > 0 {
				ch.Body = b
				repairs++
				repairedFields = append(repairedFields, "body")
				diag.Stages = append(diag.Stages, d)
			}
		}
		if len(issues.ClosingLine) > 0 {
			cur := ""
			if ch.ClosingLine != nil {
				cur = *ch.ClosingLine
			}
			c, d, e := g.repairClosing(ctx, modelName, cur, req.RecentClosingLines)
			if e == nil {
				ch.ClosingLine = applyClosingRepairResult(c, req.RecentClosingLines)
				if ch.ClosingLine == nil {
					d.FinalResult = "succeeded_with_null_fallback"
				}
				repairs++
				repairedFields = append(repairedFields, "closingLine")
				diag.Stages = append(diag.Stages, d)
			} else {
				ch.ClosingLine = nil
				diag.Stages = append(diag.Stages, d)
			}
		}
		if len(issues.Tags) > 0 {
			if tg, d, e := g.repairTags(ctx, modelName, ch.Tags, string(matJSON)); e == nil && len(tg) > 0 {
				ch.Tags = tg
				repairs++
				repairedFields = append(repairedFields, "tags")
				diag.Stages = append(diag.Stages, d)
			}
		}
		if len(issues.CarryForward) > 0 && ch.CarryForward != nil {
			chapterText := domain.TruncateRunes(narrativeChapterText(ch), 2500)
			cf, d, e := g.repairCarryForward(ctx, modelName, *ch.CarryForward, chapterText, strings.Join(issues.CarryForward, "; "), writingMode, string(matJSON), material.Fragments)
			if e == nil && cf.IsCarryForwardV2() {
				ch.CarryForward = &cf
				ScrubCarryForwardInPlace(&ch)
				normalizeChapterCarryForwardInPlace(&ch)
				material.Thread = SynthesizeThreadFromCarryForward(ch.CarryForward)
				repairs++
				repairedFields = append(repairedFields, "carryForward")
				diag.Stages = append(diag.Stages, d)
			}
		}
		if len(issues.ThreadLabel) > 0 || len(issues.ThreadSummary) > 0 {
			if ch.CarryForward == nil {
				chapterText := domain.TruncateRunes(narrativeChapterText(ch), 2500)
				th, d, e := g.repairThread(ctx, modelName, material.Thread.Label, material.Thread.Summary, chapterText, req.RecentNarrativeHints, string(matJSON))
				if e == nil {
					material.Thread = th
					repairs++
					repairedFields = append(repairedFields, "thread")
					diag.Stages = append(diag.Stages, d)
				}
			}
		}
		// Deterministic YTD prune: if a remaining whatMovedForwardLines item is still ungrounded after
		// the carryForward repair, drop it provided the YTD minimum (2 or 3) grounded bullets remain.
		// This is pruning weak evidence, not inventing content; the fixed CF is then re-normalized so
		// the synthesized thread reflects the kept bullets.
		if writingMode == "year_to_date" && ch.CarryForward != nil {
			if PruneUngroundedYTDLinesIfMinKept(ch.CarryForward, material.Fragments) {
				normalizeChapterCarryForwardInPlace(&ch)
				material.Thread = SynthesizeThreadFromCarryForward(ch.CarryForward)
			}
		}
		issues = ValidateGeneratedChapter(ch, material.Thread, material.Fragments, req.RecentTitles, req.RecentClosingLines, req.RecentNarrativeHints, req.RecentChapters, writingMode, relax, nil)
	}
	var polishOpts *ChapterValidateOpts
	if writingMode == "year_to_date" && brief != nil {
		polishOpts = polishYTDAfterContentRepair(&ch, &material, brief, req.RecentTitles, req.RecentClosingLines, issues, &diag)
	}
	wtcOpts := polishWhatToContinueIfUnsalvageable(&ch, &material, &diag)
	polishOpts = mergeChapterValidateOpts(polishOpts, wtcOpts)
	issues = ValidateGeneratedChapter(ch, material.Thread, material.Fragments, req.RecentTitles, req.RecentClosingLines, req.RecentNarrativeHints, req.RecentChapters, writingMode, relax, polishOpts)
	diag.FieldRepairsApplied = repairs
	applyContentRepairDiagnostics(&diag, firstIssues, issues, repairedFields)
	applyOverlapDiagnostics(&diag, relax, issues)
	setContentRepairSucceeded(&diag, issues)

	if issues.any() {
		reasons := FlattenChapterValidationIssues(issues)
		diag.ValidationResult = "failed"
		diag.ValidationReasons = reasons
		diag.DurationMs = time.Since(startedAt).Milliseconds()
		diag.FinalResult = "failed"
		diag.FailedStage = "chapter"
		diag.ErrorType = "quality_check_failed"
		return domain.Katha{}, &GenerationError{
			Code:        "quality_check_failed",
			Reason:      (&GenerationError{Code: "quality_check_failed"}).FriendlyMessage(),
			Diagnostics: diag,
		}
	}
	diag.ValidationResult = "passed"

	diag.DurationMs = time.Since(startedAt).Milliseconds()
	diag.FinalResult = "success"
	diag.ResponseStatus = res.status

	k := domain.Katha{
		CreatedAt: time.Now().UTC(),
		Range:     rangeActivity.Range,
		Source:    src,
		Chapter:   ch,
		Material:  material,
		Generation: domain.GenerationInfo{
			Provider:    "ollama",
			ModelName:   modelName,
			Tone:        string(domain.ToneReflective),
			Diagnostics: diag,
		},
	}
	return k, nil
}

// applyContentRepairDiagnostics records the per-field content repair pass on diag. It is a small
// pure helper so the diagnostic-population logic is unit-testable without standing up a generator.
//   - When the first validation surfaced no issues, nothing is written (no repair was attempted).
//   - When the first validation surfaced issues, ContentRepairAttempted is set, the before-repair
//     reasons are flattened, repairedFields is preserved (nil if no repair branch ran), and the
//     after-repair reasons are flattened (empty when re-validation passes).
func applyContentRepairDiagnostics(
	diag *domain.GenerationDiagnostics,
	before, after ChapterValidationIssues,
	repairedFields []string,
) {
	if diag == nil {
		return
	}
	if !before.any() {
		return
	}
	diag.ContentRepairAttempted = true
	diag.ValidationReasonsBeforeRepair = FlattenChapterValidationIssues(before)
	diag.ContentRepairFields = append([]string(nil), repairedFields...)
	diag.ValidationReasonsAfterRepair = FlattenChapterValidationIssues(after)
}

func setContentRepairSucceeded(diag *domain.GenerationDiagnostics, finalIssues ChapterValidationIssues) {
	if diag == nil || !diag.ContentRepairAttempted {
		return
	}
	if finalIssues.any() {
		diag.ContentRepairSucceeded = ""
		return
	}
	if len(diag.OptionalFieldsDropped) > 0 || len(diag.DeterministicFieldsAdjusted) > 0 || len(diag.ValidationWarnings) > 0 || len(diag.SimilarityWarnings) > 0 {
		diag.ContentRepairSucceeded = "partial"
		return
	}
	diag.ContentRepairSucceeded = "full"
}

func countCommits(ra domain.RangeActivity) int {
	n := 0
	for _, a := range ra.Activities {
		if a.Kind == domain.ActivityCommit {
			n++
		}
	}
	return n
}

func countMaterialDetails(m domain.ChapterMaterial) int {
	n := 0
	for _, f := range m.Fragments {
		n += len(f.Details)
	}
	return n
}

func inferProviderFromRaw(raw []domain.RawActivity) string {
	hasGH, hasGL := false, false
	for _, r := range raw {
		s := strings.ToLower(strings.TrimSpace(r.Source))
		if strings.Contains(s, "gitlab") {
			hasGL = true
		} else {
			hasGH = true
		}
	}
	if hasGL && hasGH {
		return "mixed"
	}
	if hasGL {
		return "gitlab"
	}
	return "github"
}

func rawSummariesForRepo(ra domain.RangeActivity, repo string) []string {
	var out []string
	for _, a := range ra.Activities {
		if strings.TrimSpace(a.Repo) != strings.TrimSpace(repo) {
			continue
		}
		s := strings.TrimSpace(a.Summary)
		if s != "" {
			out = append(out, s)
		}
	}
	if len(out) > 12 {
		out = out[:12]
	}
	return out
}

func truncateRunes(s string, max int) string {
	if max <= 0 || len(s) <= max {
		return s
	}
	return s[:max]
}
