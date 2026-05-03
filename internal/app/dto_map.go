package app

import (
	"errors"
	"os"
	"strings"
	"time"

	"github.com/acltabontabon/katha/internal/domain"
	intgithub "github.com/acltabontabon/katha/internal/integration/github"
	"github.com/acltabontabon/katha/internal/ollama"
)

// normalizePersistedWriterModel maps legacy saved names to the current default; otherwise returns trimmed name.
func normalizePersistedWriterModel(saved string) string {
	s := strings.TrimSpace(saved)
	if s == "" || s == "llama3.2:3b" || s == "qwen2.5:7b" {
		return ollama.DefaultModel
	}
	return s
}

// resolveModelName picks the model for generation: explicit request wins, then app default, then catalog default.
func resolveModelName(requested string, defaultFromApp string) string {
	if s := strings.TrimSpace(requested); s != "" {
		return s
	}
	if s := strings.TrimSpace(defaultFromApp); s != "" {
		return s
	}
	return ollama.DefaultModel
}

func toSetupDTO(status ollama.SetupStatus, modelName string, setupCompleted bool, isAutoStart bool) SetupStatusDTO {
	return SetupStatusDTO{
		Installed:          status.Installed,
		Running:            status.Running,
		ModelAvailable:     status.ModelAvailable,
		TestPassed:         status.TestPassed,
		TestPreview:        status.TestPreview,
		CurrentStep:        status.CurrentStep,
		ErrorMessage:       status.ErrorMessage,
		ActionableMessage:  status.ActionableMessage,
		Details:            status.Details,
		ErrorCode:          status.ErrorCode,
		ProgressMessage:    status.ProgressMessage,
		SuggestedActions:   status.SuggestedActions,
		CanOpenOllama:      status.CanOpenOllama,
		SetupCompleted:     setupCompleted,
		ModelName:          modelName,
		IsAutoStart:        isAutoStart,
		DownloadCompleted:  status.DownloadCompleted,
		DownloadTotal:      status.DownloadTotal,
		DownloadLastStatus: status.DownloadLastStatus,
	}
}

func verificationError(err error) GitHubVerificationDTO {
	dto := GitHubVerificationDTO{Connected: false}
	var ghErr *intgithub.Error
	if errors.As(err, &ghErr) {
		dto.ErrorMessage = ghErr.Message
		dto.Details = ghErr.Details
		return dto
	}
	dto.ErrorMessage = "I couldn't reach GitHub. Check your internet connection."
	dto.Details = err.Error()
	return dto
}

func devMocksEnabled() bool {
	value := strings.TrimSpace(strings.ToLower(os.Getenv("KATHA_DEV_MOCKS")))
	return value == "1" || value == "true" || value == "yes"
}

func parseTimeRange(preset string, fromISO string, toISO string) (domain.TimeRange, error) {
	now := time.Now()
	to := now
	from := now.AddDate(0, 0, -7)
	rangePreset := domain.RangePreset(preset)

	switch rangePreset {
	case domain.RangeMonthly:
		from = now.AddDate(0, -1, 0)
	case domain.RangeYTD:
		from = time.Date(now.Year(), time.January, 1, 0, 0, 0, 0, now.Location())
	case domain.RangeCustom:
		parsedFrom, err := time.Parse(time.RFC3339, fromISO)
		if err != nil {
			return domain.TimeRange{}, err
		}
		parsedTo, err := time.Parse(time.RFC3339, toISO)
		if err != nil {
			return domain.TimeRange{}, err
		}
		from = parsedFrom
		to = parsedTo
	default:
		rangePreset = domain.RangeWeekly
	}

	return domain.TimeRange{
		Preset: rangePreset,
		From:   from,
		To:     to,
	}, nil
}

func toDTO(story domain.Katha) KathaDTO {
	start, end, label := domain.ChapterRangePresentation(story.Range)
	frags := make([]MaterialFragmentDTO, 0, len(story.Material.Fragments))
	for _, f := range story.Material.Fragments {
		frags = append(frags, MaterialFragmentDTO{
			Source:  f.Source,
			Label:   f.Label,
			Details: append([]string(nil), f.Details...),
		})
	}
	var closing *string
	if story.Chapter.ClosingLine != nil {
		cp := *story.Chapter.ClosingLine
		closing = &cp
	}
	var carryDTO *ChapterCarryForwardDTO
	if cf := story.Chapter.CarryForward; cf != nil {
		ev := make([]ChapterEvidenceGroupDTO, 0, len(cf.Evidence))
		for _, g := range cf.Evidence {
			ev = append(ev, ChapterEvidenceGroupDTO{
				Label: g.Label,
				Items: append([]string(nil), g.Items...),
			})
		}
		carryDTO = &ChapterCarryForwardDTO{
			Version:               cf.Version,
			Summary:               cf.Summary,
			TalkingPoints:         append([]string(nil), cf.TalkingPoints...),
			Evidence:              ev,
			Takeaway:              cf.Takeaway,
			NextThread:            cf.NextThread,
			KeepGoingWith:         append([]string(nil), cf.KeepGoingWith...),
			WhatMovedForward:      cf.WhatMovedForward,
			WhyItMattered:         cf.WhyItMattered,
			WhatToContinue:        cf.WhatToContinue,
			OneSentence:           cf.OneSentence,
			WhatMovedForwardLines: append([]string(nil), cf.WhatMovedForwardLines...),
			WhatThisSays:          cf.WhatThisSays,
		}
	}
	return KathaDTO{
		ID:        story.ID,
		CreatedAt: story.CreatedAt.Format(time.RFC3339),
		Range: ChapterRangePayloadDTO{
			Start:  start,
			End:    end,
			Label:  label,
			Preset: string(story.Range.Preset),
		},
		Source: ChapterSourceDTO{
			Provider:       story.Source.Provider,
			MainSources:    story.Source.MainSources,
			SmallerTouches: story.Source.SmallerTouches,
			ScannedSources: story.Source.ScannedSources,
		},
		Chapter: ChapterNarrativeDTO{
			Number:       story.Chapter.Number,
			Title:        story.Chapter.Title,
			OpeningLine:  story.Chapter.OpeningLine,
			Body:         append([]string(nil), story.Chapter.Body...),
			ClosingLine:  closing,
			Tags:         append([]string(nil), story.Chapter.Tags...),
			CarryForward: carryDTO,
		},
		Material: ChapterMaterialDTO{
			Fragments: frags,
			Thread: MaterialThreadDTO{
				Label:   story.Material.Thread.Label,
				Summary: story.Material.Thread.Summary,
			},
		},
		Generation: GenerationDTO{
			Provider:    story.Generation.Provider,
			ModelName:   story.Generation.ModelName,
			Tone:        story.Generation.Tone,
			Diagnostics: toGenerationDiagnosticsDTO(story.Generation.Diagnostics),
		},
		SourceMetadata: SourceMetadataDTO{
			Provider: story.SourceMetadata.Provider,
			Host:     story.SourceMetadata.Host,
			Scope:    story.SourceMetadata.Scope,
		},
	}
}

func generationDiagnosticsStageToDTO(stage domain.GenerationStageDiagnostics) GenerationStageDiagnosticsDTO {
	return GenerationStageDiagnosticsDTO{
		Stage:                 stage.Stage,
		StartedAt:             stage.StartedAt,
		DurationMs:            stage.DurationMs,
		PromptChars:           stage.PromptChars,
		ResponseStatus:        stage.ResponseStatus,
		ErrorType:             stage.ErrorType,
		RawError:              stage.RawError,
		ParseError:            stage.ParseError,
		Retried:               stage.Retried,
		RetryCount:            stage.RetryCount,
		FinalResult:           stage.FinalResult,
		TimeoutMs:             stage.TimeoutMs,
		RepoCount:             stage.RepoCount,
		RawModelOutputPreview: stage.RawModelOutputPreview,
		ExtractedJSONPreview:  stage.ExtractedJSONPreview,
		DetectedThinkingBlock: stage.DetectedThinkingBlock,
		DetectedMarkdownFence: stage.DetectedMarkdownFence,
		DetectedJSONCandidate: stage.DetectedJSONCandidate,
	}
}

func toGenerationDiagnosticsDTO(in domain.GenerationDiagnostics) GenerationDiagnosticsDTO {
	stages := make([]GenerationStageDiagnosticsDTO, 0, len(in.Stages)+1)
	for _, stage := range in.Stages {
		stages = append(stages, generationDiagnosticsStageToDTO(stage))
	}
	parseError := strings.TrimSpace(in.ParseError)
	if parseError == "" {
		parseError = strings.TrimSpace(in.Stage1.ParseError)
	}
	promptChars := in.PromptChars
	if promptChars == 0 && in.Stage1.PromptChars > 0 {
		promptChars = in.Stage1.PromptChars
	}
	var stage1Ptr *GenerationStageDiagnosticsDTO
	if strings.TrimSpace(in.Stage1.Stage) != "" {
		s := generationDiagnosticsStageToDTO(in.Stage1)
		stage1Ptr = &s
	}
	var jsonRepairPtr *GenerationStageDiagnosticsDTO
	if strings.TrimSpace(in.JSONRepair.Stage) != "" {
		s := generationDiagnosticsStageToDTO(in.JSONRepair)
		jsonRepairPtr = &s
	}
	return GenerationDiagnosticsDTO{
		Provider:                      in.Provider,
		ModelName:                     in.ModelName,
		Endpoint:                      in.Endpoint,
		StartedAt:                     in.StartedAt,
		DurationMs:                    in.DurationMs,
		ActivityCount:                 in.ActivityCount,
		RepoCount:                     in.RepoCount,
		SelectedCommits:               in.SelectedCommits,
		PromptChars:                   promptChars,
		ResponseStatus:                in.ResponseStatus,
		ErrorType:                     in.ErrorType,
		RawError:                      in.RawError,
		ParseError:                    parseError,
		Retried:                       in.Retried,
		RetryCount:                    in.RetryCount,
		FinalResult:                   in.FinalResult,
		FailedStage:                   in.FailedStage,
		Stages:                        stages,
		ValidationResult:              in.ValidationResult,
		ValidationReasons:             append([]string(nil), in.ValidationReasons...),
		UnloadAttempted:               in.UnloadAttempted,
		UnloadResult:                  in.UnloadResult,
		UnloadError:                   in.UnloadError,
		PhraseHopsUsed:                in.PhraseHopsUsed,
		FieldRepairsApplied:           in.FieldRepairsApplied,
		CompressedThemeCount:          in.CompressedThemeCount,
		FinalPromptMaterialCount:      in.FinalPromptMaterialCount,
		RepairAttempted:               in.RepairAttempted,
		RepairSucceeded:               in.RepairSucceeded,
		ContentRepairAttempted:        in.ContentRepairAttempted,
		ContentRepairFields:           append([]string(nil), in.ContentRepairFields...),
		ValidationReasonsBeforeRepair: append([]string(nil), in.ValidationReasonsBeforeRepair...),
		ValidationReasonsAfterRepair:  append([]string(nil), in.ValidationReasonsAfterRepair...),
		OptionalFieldsDropped:         append([]string(nil), in.OptionalFieldsDropped...),
		DeterministicFieldsAdjusted:   append([]string(nil), in.DeterministicFieldsAdjusted...),
		ValidationWarnings:            append([]string(nil), in.ValidationWarnings...),
		ContentRepairSucceeded:        in.ContentRepairSucceeded,
		SimilarityIgnoredDueToOverlap: in.SimilarityIgnoredDueToOverlap,
		RangeOverlapMax:               in.RangeOverlapMax,
		MaterialOverlapMax:            in.MaterialOverlapMax,
		SimilarityWarnings:            append([]string(nil), in.SimilarityWarnings...),
		Stage1:                        stage1Ptr,
		JSONRepair:                    jsonRepairPtr,
	}
}

func ollamaGenerationSuggestedAction(code string) string {
	switch code {
	case "timeout", "prompt_too_large":
		return "Try a smaller date range or close other GPU-heavy apps, then generate again."
	case "quality_check_failed":
		return "Try again after Katha compacts the final prompt, or narrow the date range so the model sees less context."
	case "json_parse_failed", "empty_response":
		return "Generate again — local models sometimes return an invalid shape on busy weeks."
	case "story_incomplete":
		return "Generate again — Katha received valid JSON but could not find a usable story paragraph."
	default:
		return ""
	}
}

func generationDebugEnabled() bool {
	value := strings.TrimSpace(strings.ToLower(os.Getenv("KATHA_DEBUG_GENERATION")))
	return value == "1" || value == "true" || value == "yes"
}
