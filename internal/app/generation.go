package app

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/acltabontabon/katha/internal/domain"
	"github.com/acltabontabon/katha/internal/generation"
	"github.com/acltabontabon/katha/internal/pipeline"
	"github.com/acltabontabon/katha/internal/source"
	srcgitlab "github.com/acltabontabon/katha/internal/source/gitlab"

	wailsruntime "github.com/wailsapp/wails/v2/pkg/runtime"
)

func (a *App) WriteKatha(preset string, fromISO string, toISO string, mockTheme string) (KathaDTO, error) {
	tr, err := parseTimeRange(preset, fromISO, toISO)
	if err != nil {
		return KathaDTO{}, err
	}
	if !a.anySourceConnected() {
		if !devMocksEnabled() {
			return KathaDTO{}, errors.New("SOURCE_ONBOARDING_REQUIRED: Connect a source (GitHub or GitLab) to generate your Katha.")
		}
		a.emitGenerationProgress(domain.GenerationProgress{
			Stage:    "fetching_source",
			Label:    generationProgressLabel("fetching_source"),
			Progress: 6,
			Detail:   "Loading mock activity",
		})
		fetchOpts := domain.FetchOptions{}
		if t := strings.TrimSpace(mockTheme); t != "" {
			fetchOpts.MockTheme = domain.MockTheme(t)
		}
		raw, fetchErr := a.mockProvider.Fetch(a.ctx, tr, fetchOpts)
		if fetchErr != nil {
			a.emitGenerationFailed(6, fetchErr.Error())
			return KathaDTO{}, fetchErr
		}
		a.emitGenerationProgress(domain.GenerationProgress{
			Stage:    "fetching_source",
			Label:    generationProgressLabel("fetching_source"),
			Progress: 15,
			Detail:   fmt.Sprintf("Loaded %d activities (dev mock)", len(raw)),
		})
		return a.generateFromRaw(tr, raw, ActivitySummaryDTO{UserMessage: "Development mode mock activity generated."}, domain.SourceMetadata{})
	}

	providerID := a.resolveActiveSourceProvider()
	if providerID == source.IDGitHub && !a.settings.GitHubConnected {
		return KathaDTO{}, errors.New("SOURCE_ONBOARDING_REQUIRED: Connect a source (GitHub or GitLab) to generate your Katha.")
	}
	if providerID == source.IDGitLab && !a.settings.GitLabConnected {
		return KathaDTO{}, errors.New("SOURCE_ONBOARDING_REQUIRED: Connect a source (GitHub or GitLab) to generate your Katha.")
	}
	if providerID == "" {
		return KathaDTO{}, errors.New("SOURCE_ONBOARDING_REQUIRED: Connect a source (GitHub or GitLab) to generate your Katha.")
	}

	cfg, cfgErr := a.buildSourceConfig(providerID)
	if cfgErr != nil {
		return KathaDTO{}, cfgErr
	}

	srcLabel := "GitHub"
	if providerID == source.IDGitLab {
		srcLabel = "GitLab"
	}
	a.emitGenerationProgress(domain.GenerationProgress{
		Stage:    "fetching_source",
		Label:    generationProgressLabel("fetching_source"),
		Progress: 4,
		Detail:   fmt.Sprintf("Connecting to %s for this date range", srcLabel),
	})

	q := source.ActivityQuery{RangeStart: tr.From, RangeEnd: tr.To}
	var norm *source.NormalizedActivityResult
	var fetchErr error
	switch providerID {
	case source.IDGitHub:
		norm, fetchErr = a.sourceGitHub.FetchActivity(a.ctx, cfg, q)
	case source.IDGitLab:
		norm, fetchErr = a.sourceGitLab.FetchActivity(a.ctx, cfg, q)
	default:
		return KathaDTO{}, fmt.Errorf("unsupported active source provider %q", providerID)
	}
	if fetchErr != nil {
		failDetail := fetchErr.Error()
		if providerID == source.IDGitLab && norm != nil && errors.Is(fetchErr, srcgitlab.ErrNoOwnedGitLabActivity) {
			failDetail = "GitLab had activity in this range, but none matched your identity for journaling."
		}
		a.emitGenerationFailed(8, failDetail)
		if mapped := a.mapFetchActivityError(providerID, fetchErr); mapped != nil {
			return KathaDTO{}, mapped
		}
		return KathaDTO{}, fetchErr
	}

	raw := norm.ToRawActivities()
	summary := activitySummaryFromNormalized(norm)
	meta := a.chapterSourceMetadata(providerID, norm)

	a.emitGenerationProgress(domain.GenerationProgress{
		Stage:    "fetching_source",
		Label:    generationProgressLabel("fetching_source"),
		Progress: 15,
		Detail:   fmt.Sprintf("Loaded %d activities", len(raw)),
	})

	return a.generateFromRaw(tr, raw, summary, meta)
}

func (a *App) generateFromRaw(tr domain.TimeRange, raw []domain.RawActivity, activitySummary ActivitySummaryDTO, sourceMeta domain.SourceMetadata) (KathaDTO, error) {
	// raw is already source-filtered (GitLab ownership is applied in FetchActivity before ToRawActivities).
	modelName := resolveModelName("", a.defaultModelName)

	a.emitGenerationProgress(domain.GenerationProgress{
		Stage:    "curating_evidence",
		Label:    generationProgressLabel("curating_evidence"),
		Progress: 18,
		Detail:   "Organizing commits and changes into a clear timeline",
	})
	normalized, err := a.normalizer.Normalize(a.ctx, raw)
	if err != nil {
		a.emitGenerationFailed(18, err.Error())
		return KathaDTO{}, err
	}
	a.emitGenerationProgress(domain.GenerationProgress{
		Stage:    "curating_evidence",
		Label:    generationProgressLabel("curating_evidence"),
		Progress: 22,
		Detail:   "Building a timeline you can trust",
	})
	rangeActivity, weekly, err := a.aggregator.Aggregate(a.ctx, tr, normalized)
	if err != nil {
		a.emitGenerationFailed(22, err.Error())
		return KathaDTO{}, err
	}
	a.emitGenerationProgress(domain.GenerationProgress{
		Stage:    "curating_evidence",
		Label:    generationProgressLabel("curating_evidence"),
		Progress: 24,
		Detail:   "Ready for the writer",
	})

	// Each Katha generation is fully stateless toward Ollama: prior chapter
	// titles, closing lines, narrative hints, and dedup metadata are NOT loaded
	// or sent in any prompt. The only "memory" available to the model is the
	// current range's activity (and, during in-run repair, the current draft).
	// ChapterOrdinal is still computed for storage/display but is not surfaced
	// to the model as a continuation cue.
	existingChapters, _ := a.chapterRepo.ListRecentChapters(a.ctx, 2000)
	chapterOrdinal := len(existingChapters) + 1
	req := domain.GenerationRequest{
		PreferOllama:   true,
		ModelName:      modelName,
		Debug:          generationDebugEnabled(),
		ChapterOrdinal: chapterOrdinal,
		OnGenerationProgress: func(p domain.GenerationProgress) {
			a.emitGenerationProgress(p)
		},
	}
	katha, err := a.generator.Generate(a.ctx, rangeActivity, weekly, raw, req)
	if err != nil {
		lastProgress := 75
		detail := err.Error()
		var genErr *generation.GenerationError
		if errors.As(err, &genErr) {
			d := genErr.Diagnostics
			if d.FailedStage == "" {
				d = katha.Generation.Diagnostics
			}
			if d.FailedStage == "chapter" || d.FailedStage == "json_repair" {
				lastProgress = 82
			}
			fs := d.FailedStage
			if fs == "" {
				fs = "unknown"
			}
			detail = fmt.Sprintf("Failed stage: %s (%s). %s", fs, genErr.Code, genErr.FriendlyMessage())
			att, res, ues := a.unloadOllamaJournalModel(modelName)
			d.UnloadAttempted = att
			d.UnloadResult = res
			d.UnloadError = ues
			a.emitGenerationFailed(lastProgress, detail)
			srcName := a.generationSourceDisplayName()
			detailsPayload := map[string]any{
				"title":   "Local AI could not finish this Katha.",
				"message": fmt.Sprintf("Katha found your %s activity, but the local model could not produce a valid journal entry.", strings.ToLower(srcName)),
				"reason":  genErr.FriendlyMessage(),
				"code":    genErr.Code,
				"details": toGenerationDiagnosticsDTO(d),
			}
			if sa := ollamaGenerationSuggestedAction(genErr.Code); sa != "" {
				detailsPayload["suggestedAction"] = sa
			}
			payload, marshalErr := json.Marshal(detailsPayload)
			if marshalErr == nil {
				return KathaDTO{}, fmt.Errorf("OLLAMA_GENERATION_FAILED:%s", string(payload))
			}
		} else {
			a.unloadOllamaJournalModel(modelName)
			a.emitGenerationFailed(lastProgress, detail)
		}
		return KathaDTO{}, err
	}
	a.logGeneration(katha, tr, len(raw))

	if strings.TrimSpace(sourceMeta.Provider) != "" || strings.TrimSpace(sourceMeta.Host) != "" {
		katha.SourceMetadata = sourceMeta
	}

	a.emitGenerationProgress(domain.GenerationProgress{
		Stage:    "saving",
		Label:    generationProgressLabel("saving"),
		Progress: 92,
		Detail:   "Saving your chapter",
	})
	counts := sourceCountsForPersist(katha, activitySummary)
	if err := a.chapterRepo.SaveChapter(a.ctx, &katha, counts); err != nil {
		wailsruntime.LogWarningf(a.ctx, "Could not save chapter locally: %v", err)
		a.emitGenerationProgress(domain.GenerationProgress{
			Stage:    "save_failed",
			Label:    generationProgressLabel("save_failed"),
			Progress: 92,
			Detail:   "",
		})
	} else if generationDebugEnabled() || devMocksEnabled() {
		wm := domain.WritingModeForChapterPrompt(katha.Range)
		fp := domain.MaterialSourcesFingerprint(domain.SortedMaterialSourceKeys(katha.Material.Fragments))
		dropNote := ""
		for _, x := range katha.Generation.Diagnostics.OptionalFieldsDropped {
			if x == "closingLine" {
				dropNote = " closingLineDropped=true"
				break
			}
		}
		wailsruntime.LogInfof(a.ctx,
			"chapterSaved chapterId=%s rangePreset=%s rangeStart=%s rangeEnd=%s writingMode=%s materialFingerprint=%q op=insert%s",
			katha.ID,
			katha.Range.Preset,
			katha.Range.From.UTC().Format(time.RFC3339Nano),
			katha.Range.To.UTC().Format(time.RFC3339Nano),
			wm,
			fp,
			dropNote,
		)
	}

	a.emitGenerationProgress(domain.GenerationProgress{
		Stage:    "unloading",
		Label:    generationProgressLabel("unloading"),
		Progress: 97,
		Detail:   "",
	})
	att, res, ues := a.unloadOllamaJournalModel(modelName)
	katha.Generation.Diagnostics.UnloadAttempted = att
	katha.Generation.Diagnostics.UnloadResult = res
	katha.Generation.Diagnostics.UnloadError = ues

	a.emitGenerationProgress(domain.GenerationProgress{
		Stage:    "complete",
		Label:    generationProgressLabel("complete"),
		Progress: 100,
		Detail:   "",
	})

	return toDTO(katha), nil
}

const generationProgressEvent = "katha:generation-progress"

func generationProgressLabel(stage string) string {
	switch stage {
	case "fetching_github", "fetching_source":
		return "Gathering your recent work..."
	case "curating_evidence":
		return "Choosing what belongs in the story..."
	case "repo_summary":
		return "Seeing how each thread connects..."
	case "synthesis":
		return "Finding the story in your recent work..."
	case "final_story":
		return "Letting the chapter find its shape..."
	case "saving":
		return "Placing this chapter in your journal..."
	case "unloading":
		return "Almost there…"
	case "complete":
		return "Your chapter is ready."
	case "save_failed":
		return "Saved in memory only"
	case "failed":
		return "Something paused the writing"
	default:
		return "Still writing…"
	}
}

func (a *App) emitGenerationProgress(p domain.GenerationProgress) {
	if strings.TrimSpace(p.Label) == "" {
		p.Label = generationProgressLabel(p.Stage)
	}
	wailsruntime.EventsEmit(a.ctx, generationProgressEvent, p)
}

func (a *App) emitGenerationFailed(lastProgress int, detail string) {
	wailsruntime.EventsEmit(a.ctx, generationProgressEvent, domain.GenerationProgress{
		Stage:    "failed",
		Label:    generationProgressLabel("failed"),
		Progress: lastProgress,
		Detail:   detail,
	})
}

func (a *App) unloadOllamaJournalModel(modelName string) (attempted bool, result string, unloadErr string) {
	pipe, ok := a.generator.(*pipeline.Pipeline)
	if !ok {
		return false, "skipped", ""
	}
	og, ok := pipe.Generator.(*generation.OllamaJournalGenerator)
	if !ok {
		return false, "skipped", ""
	}
	att, res, err := og.UnloadJournalModel(a.ctx, modelName)
	if err != nil {
		return att, res, err.Error()
	}
	return att, res, ""
}

func (a *App) logGeneration(story domain.Katha, tr domain.TimeRange, activityCount int) {
	if !generationDebugEnabled() && !devMocksEnabled() {
		return
	}
	logFields := fmt.Sprintf(
		"generationProvider=%s modelName=%s activityCount=%d repoCount=%d selectedCommits=%d dateRange=%s..%s",
		story.Generation.Provider,
		story.Generation.ModelName,
		activityCount,
		story.Generation.Diagnostics.RepoCount,
		story.Generation.Diagnostics.SelectedCommits,
		tr.From.Format("2006-01-02"),
		tr.To.Format("2006-01-02"),
	)
	if story.Generation.Diagnostics.FinalResult != "" {
		logFields += fmt.Sprintf(
			" finalResult=%s failedStage=%s durationMs=%d promptChars=%d retryCount=%d",
			story.Generation.Diagnostics.FinalResult,
			story.Generation.Diagnostics.FailedStage,
			story.Generation.Diagnostics.DurationMs,
			story.Generation.Diagnostics.PromptChars,
			story.Generation.Diagnostics.RetryCount,
		)
	}
	wailsruntime.LogInfo(a.ctx, logFields)
	if generationDebugEnabled() {
		wailsruntime.LogInfof(a.ctx, "generationBodyParagraphs=%d stageCount=%d", len(story.Chapter.Body), len(story.Generation.Diagnostics.Stages))
		for _, stage := range story.Generation.Diagnostics.Stages {
			wailsruntime.LogInfof(
				a.ctx,
				"generationStage=%s durationMs=%d promptChars=%d status=%d result=%s errorType=%s",
				stage.Stage,
				stage.DurationMs,
				stage.PromptChars,
				stage.ResponseStatus,
				stage.FinalResult,
				stage.ErrorType,
			)
		}
	}
}
