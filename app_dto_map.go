package main

import (
	"errors"
	"os"
	"strings"
	"time"

	"Katha/internal/bootstrap"
	"Katha/internal/domain"
	intgithub "Katha/internal/integration/github"
)

func resolveModelName(_ string, _ string) string {
	return bootstrap.DefaultModel
}

func toSetupDTO(status bootstrap.SetupStatus, modelName string, setupCompleted bool, isAutoStart bool) SetupStatusDTO {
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

func otherRepositoriesSummaryDTO(s *domain.OtherRepositoriesSummary) *OtherRepositoriesSummaryDTO {
	if s == nil {
		return nil
	}
	return &OtherRepositoriesSummaryDTO{
		Count:        s.Count,
		Repositories: append([]string(nil), s.Repositories...),
		Summary:      s.Summary,
	}
}

func stage3ValidationDebugDTO(d *domain.Stage3ValidationDebug) *Stage3ValidationDebugDTO {
	if d == nil {
		return nil
	}
	return &Stage3ValidationDebugDTO{
		AllowedRepositories:            append([]string(nil), d.AllowedRepositories...),
		TopProjectsReturned:            append([]string(nil), d.TopProjectsReturned...),
		InvalidTopProjects:             append([]string(nil), d.InvalidTopProjects...),
		SyntheticRollupsDetected:       append([]string(nil), d.SyntheticRollupsDetected...),
		MovedSyntheticRollupsToSummary: d.MovedSyntheticRollupsToSummary,
		TopProjectsCount:               d.TopProjectsCount,
		OtherRepositoriesSummaryCount:  d.OtherRepositoriesSummaryCount,
		OptionalWarnings:               append([]string(nil), d.OptionalWarnings...),
		FatalErrors:                    append([]string(nil), d.FatalErrors...),
	}
}

func toDTO(story domain.Katha) KathaDTO {
	timeline := make([]TimelineDTO, 0, len(story.Timeline))
	for _, item := range story.Timeline {
		timeline = append(timeline, TimelineDTO{
			Label: item.Label,
			At:    item.At.Format(time.RFC3339),
			Kind:  item.Kind,
		})
	}

	evidence := make([]EvidenceDTO, 0, len(story.Evidence))
	for _, item := range story.Evidence {
		evidence = append(evidence, EvidenceDTO{
			Label: item.Label,
			Repo:  item.Repo,
			Type:  item.Type,
			URL:   item.URL,
		})
	}
	topProjects := make([]TopProjectDTO, 0, len(story.TopProjects))
	for _, item := range story.TopProjects {
		topProjects = append(topProjects, TopProjectDTO{
			Repo:            item.Repo,
			Summary:         item.Summary,
			WhatHappened:    item.WhatHappened,
			WhyItMattered:   item.WhyItMattered,
			EvidenceCommits: item.EvidenceCommits,
			ActivityCount:   item.ActivityCount,
			Themes:          item.Themes,
		})
	}

	return KathaDTO{
		ID:        story.ID,
		CreatedAt: story.CreatedAt.Format(time.RFC3339),
		Range: TimeRangeDTO{
			Preset: string(story.Range.Preset),
			From:   story.Range.From.Format(time.RFC3339),
			To:     story.Range.To.Format(time.RFC3339),
		},
		Title:                    story.Title,
		StoryParagraphs:          append([]string(nil), story.StoryParagraphs...),
		StoryType:                story.StoryType,
		Summary:                  story.Summary,
		NarrativeSummary:         story.NarrativeSummary,
		StoryHook:                story.StoryHook,
		StoryExecution:           story.StoryExecution,
		StoryReflection:          story.StoryReflection,
		StoryMeaning:             story.StoryMeaning,
		Opening:                  story.Opening,
		OpeningEvidence:          story.OpeningEvidence,
		Workstreams:              story.Workstreams,
		TopProjects:              topProjects,
		OtherRepositoriesSummary: otherRepositoriesSummaryDTO(story.OtherRepositoriesSummary),
		KeyMoments:               story.KeyMoments,
		KeyMomentsEvidence:       story.KeyMomentsEvidence,
		ProblemsSolved:           story.ProblemsSolved,
		ProblemsSolvedEvidence:   story.ProblemsSolvedEvidence,
		FrictionPoints:           story.FrictionPoints,
		FrictionEvidence:         story.FrictionEvidence,
		Learnings:                story.Learnings,
		LearningsEvidence:        story.LearningsEvidence,
		Evidence:                 evidence,
		PerformanceReviewNotes:   story.PerformanceReviewNotes,
		PerformanceEvidence:      story.PerformanceEvidence,
		NextChapter:              story.NextChapter,
		Themes:                   story.Themes,
		Narrative:                story.Narrative,
		Raw:                      story.Raw,
		Timeline:                 timeline,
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

func toGenerationDiagnosticsDTO(in domain.GenerationDiagnostics) GenerationDiagnosticsDTO {
	stages := make([]GenerationStageDiagnosticsDTO, 0, len(in.Stages))
	for _, stage := range in.Stages {
		stages = append(stages, GenerationStageDiagnosticsDTO{
			Stage:                           stage.Stage,
			StartedAt:                       stage.StartedAt,
			DurationMs:                      stage.DurationMs,
			PromptChars:                     stage.PromptChars,
			ResponseStatus:                  stage.ResponseStatus,
			ErrorType:                       stage.ErrorType,
			RawError:                        stage.RawError,
			ParseError:                      stage.ParseError,
			Retried:                         stage.Retried,
			RetryCount:                      stage.RetryCount,
			FinalResult:                     stage.FinalResult,
			TimeoutMs:                       stage.TimeoutMs,
			RepoCount:                       stage.RepoCount,
			EvidenceCount:                   stage.EvidenceCount,
			PromptCharsBeforeCompact:        stage.PromptCharsBeforeCompact,
			PromptCharsAfterCompact:         stage.PromptCharsAfterCompact,
			SchemaRecovery:                  stage.SchemaRecovery,
			RawModelOutputPreview:           stage.RawModelOutputPreview,
			ExtractedJSONPreview:            stage.ExtractedJSONPreview,
			DetectedThinkingBlock:           stage.DetectedThinkingBlock,
			DetectedMarkdownFence:           stage.DetectedMarkdownFence,
			DetectedJSONCandidate:           stage.DetectedJSONCandidate,
			Normalization:                   stage.Normalization,
			Stage2InputChars:                stage.Stage2InputChars,
			Stage2OutputChars:               stage.Stage2OutputChars,
			Stage2TimedOut:                  stage.Stage2TimedOut,
			Stage2RetryUsed:                 stage.Stage2RetryUsed,
			Stage2CompactedRetryUsed:        stage.Stage2CompactedRetryUsed,
			Stage2PlanFallbackUsed:          stage.Stage2PlanFallbackUsed,
			RawGeneratedTitle:               stage.RawGeneratedTitle,
			FinalTitle:                      stage.FinalTitle,
			TitleRepairApplied:              stage.TitleRepairApplied,
			TitleRepairReason:               stage.TitleRepairReason,
			RecentTitlesCompared:            stage.RecentTitlesCompared,
			TitleLength:                     stage.TitleLength,
			TitleWordCount:                  stage.TitleWordCount,
			TitleRejectedPatterns:           append([]string(nil), stage.TitleRejectedPatterns...),
			StoryIncompleteContract:         cloneStoryIncompleteContract(stage.StoryIncompleteContract),
			FatalErrors:                     append([]string(nil), stage.FatalErrors...),
			RepairableIssues:                append([]string(nil), stage.RepairableIssues...),
			Warnings:                        append([]string(nil), stage.Warnings...),
			OptionalBackfillApplied:         stage.OptionalBackfillApplied,
			HiddenOptionalSections:          append([]string(nil), stage.HiddenOptionalSections...),
			FinalRenderedSections:           append([]string(nil), stage.FinalRenderedSections...),
			MissingOptionalSections:         append([]string(nil), stage.MissingOptionalSections...),
			CoreStoryValid:                  stage.CoreStoryValid,
			GenerationSucceededWithWarnings: stage.GenerationSucceededWithWarnings,
			Stage3ValidationDebug:           stage3ValidationDebugDTO(stage.Stage3ValidationDebug),
		})
	}
	return GenerationDiagnosticsDTO{
		Provider:                        in.Provider,
		ModelName:                       in.ModelName,
		Endpoint:                        in.Endpoint,
		StartedAt:                       in.StartedAt,
		DurationMs:                      in.DurationMs,
		ActivityCount:                   in.ActivityCount,
		RepoCount:                       in.RepoCount,
		SelectedCommits:                 in.SelectedCommits,
		PromptChars:                     in.PromptChars,
		ResponseStatus:                  in.ResponseStatus,
		ErrorType:                       in.ErrorType,
		RawError:                        in.RawError,
		ParseError:                      in.ParseError,
		Retried:                         in.Retried,
		RetryCount:                      in.RetryCount,
		FinalResult:                     in.FinalResult,
		FailedStage:                     in.FailedStage,
		Stages:                          stages,
		DebugSummary:                    in.DebugSummary,
		ValidationResult:                in.ValidationResult,
		ValidationReasons:               append([]string(nil), in.ValidationReasons...),
		UnloadAttempted:                 in.UnloadAttempted,
		UnloadResult:                    in.UnloadResult,
		UnloadError:                     in.UnloadError,
		NarrativeTrace:                  in.NarrativeTrace,
		StoryCanonical:                  cloneStoryCanonical(in.StoryCanonical),
		FatalErrors:                     append([]string(nil), in.FatalErrors...),
		RepairableIssues:                append([]string(nil), in.RepairableIssues...),
		Warnings:                        append([]string(nil), in.Warnings...),
		OptionalBackfillApplied:         in.OptionalBackfillApplied,
		HiddenOptionalSections:          append([]string(nil), in.HiddenOptionalSections...),
		FinalRenderedSections:           append([]string(nil), in.FinalRenderedSections...),
		MissingOptionalSections:         append([]string(nil), in.MissingOptionalSections...),
		CoreStoryValid:                  in.CoreStoryValid,
		GenerationSucceededWithWarnings: in.GenerationSucceededWithWarnings,
	}
}

func cloneStoryCanonical(src *domain.StoryCanonicalDiagnostics) *domain.StoryCanonicalDiagnostics {
	if src == nil {
		return nil
	}
	cp := *src
	return &cp
}

func cloneStoryIncompleteContract(src *domain.Stage3StoryIncompleteDiagnostics) *domain.Stage3StoryIncompleteDiagnostics {
	if src == nil {
		return nil
	}
	cp := *src
	if len(src.RawModelJSONKeys) > 0 {
		cp.RawModelJSONKeys = append([]string(nil), src.RawModelJSONKeys...)
	}
	if len(src.LegacyFieldsFound) > 0 {
		cp.LegacyFieldsFound = append([]string(nil), src.LegacyFieldsFound...)
	}
	return &cp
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
