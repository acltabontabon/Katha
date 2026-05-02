package pipeline

import (
	"context"
	"encoding/json"
	"strings"
	"time"

	"Katha/internal/bootstrap"
	"Katha/internal/domain"
	"Katha/internal/ollama"
)

func (g *OllamaJournalGenerator) Generate(ctx context.Context, rangeActivity domain.RangeActivity, _ domain.WeeklyActivity, rawActivities []domain.RawActivity, req domain.GenerationRequest) (domain.Katha, error) {
	modelName := strings.TrimSpace(req.ModelName)
	if modelName == "" {
		modelName = bootstrap.DefaultModel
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
	material, src := BuildChapterMaterial(rangeActivity, provider)

	// Optional phrase hop for noisy fragment groups.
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

	if emit != nil {
		emit(domain.GenerationProgress{Stage: "final_story", Label: "Writing in your voice…", Progress: 62})
	}

	_, _, rangeLabel := domain.ChapterRangePresentation(rangeActivity.Range)
	writingMode := domain.WritingModeForChapterPrompt(rangeActivity.Range)
	matForPrompt := material
	user := buildChapterUserPrompt(
		rangeLabel,
		writingMode,
		req.ChapterOrdinal,
		matForPrompt,
		req.RecentTitles,
		req.RecentClosingLines,
		req.RecentNarrativeHints,
	)
	if ollamaThinkFalseForModel(modelName) && len(user) > stage3TotalPromptMax-2000 {
		user = truncateRunes(user, stage3TotalPromptMax-2000)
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
		Format:                    ollamaChapterJSONSchema,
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
	stageDiag.FinalResult = "success"
	diag.Stages = append(diag.Stages, stageDiag)

	repairs := 0
	matJSON, _ := json.Marshal(material)

	ScrubCarryForwardInPlace(&ch)
	normalizeChapterCarryForwardInPlace(&ch)
	material.Thread = SynthesizeThreadFromCarryForward(ch.CarryForward)

	issues := ValidateGeneratedChapter(ch, material.Thread, material.Fragments, req.RecentTitles, req.RecentClosingLines, req.RecentNarrativeHints, writingMode)
	if issues.any() {
		if len(issues.Title) > 0 {
			if t, d, e := g.repairTitle(ctx, modelName, ch.Title, req.RecentTitles, req.RecentNarrativeHints, writingMode, string(matJSON)); e == nil && t != "" {
				ch.Title = t
				repairs++
				diag.Stages = append(diag.Stages, d)
			}
		}
		if len(issues.OpeningLine) > 0 {
			if o, d, e := g.repairOpening(ctx, modelName, ch.OpeningLine, writingMode, string(matJSON)); e == nil && o != "" {
				ch.OpeningLine = o
				repairs++
				diag.Stages = append(diag.Stages, d)
			}
		}
		if len(issues.Body) > 0 {
			b, d, e := g.repairBody(ctx, modelName, ch.Body, strings.Join(issues.Body, "; "), writingMode, string(matJSON))
			if e == nil && len(b) > 0 {
				ch.Body = b
				repairs++
				diag.Stages = append(diag.Stages, d)
			}
		}
		if len(issues.ClosingLine) > 0 {
			cur := ""
			if ch.ClosingLine != nil {
				cur = *ch.ClosingLine
			}
			if c, d, e := g.repairClosing(ctx, modelName, cur, req.RecentClosingLines); e == nil {
				ch.ClosingLine = c
				repairs++
				diag.Stages = append(diag.Stages, d)
			}
		}
		if len(issues.Tags) > 0 {
			if tg, d, e := g.repairTags(ctx, modelName, ch.Tags, string(matJSON)); e == nil && len(tg) > 0 {
				ch.Tags = tg
				repairs++
				diag.Stages = append(diag.Stages, d)
			}
		}
		if len(issues.CarryForward) > 0 && ch.CarryForward != nil {
			chapterText := domain.TruncateRunes(narrativeChapterText(ch), 2500)
			cf, d, e := g.repairCarryForward(ctx, modelName, *ch.CarryForward, chapterText, strings.Join(issues.CarryForward, "; "), writingMode, string(matJSON))
			if e == nil && cf.IsCarryForwardV2() && quickValidateCarryForwardShape(&cf, writingMode) == nil {
				ch.CarryForward = &cf
				ScrubCarryForwardInPlace(&ch)
				normalizeChapterCarryForwardInPlace(&ch)
				material.Thread = SynthesizeThreadFromCarryForward(ch.CarryForward)
				repairs++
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
					diag.Stages = append(diag.Stages, d)
				}
			}
		}
		issues = ValidateGeneratedChapter(ch, material.Thread, material.Fragments, req.RecentTitles, req.RecentClosingLines, req.RecentNarrativeHints, writingMode)
	}
	diag.FieldRepairsApplied = repairs

	ApplyDeterministicChapterFallbacks(&ch, &material.Thread, issues, writingMode)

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

func countCommits(ra domain.RangeActivity) int {
	n := 0
	for _, a := range ra.Activities {
		if a.Kind == domain.ActivityCommit {
			n++
		}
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
