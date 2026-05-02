package sqlite

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/acltabontabon/katha/internal/domain"
)

const chapterJSONSchemaVersion = 3

// chapterPersistedJSON is the canonical shape stored in story_json (schema v3).
type chapterPersistedJSON struct {
	SchemaVersion int `json:"schemaVersion"`
	Range         struct {
		Start string `json:"start"`
		End   string `json:"end"`
		Label string `json:"label"`
	} `json:"range"`
	Source     domain.ChapterSourceTouched `json:"source"`
	Chapter    domain.ChapterNarrative     `json:"chapter"`
	Material   domain.ChapterMaterial      `json:"material"`
	Generation generationPersistJSON       `json:"generation"`
}

type generationPersistJSON struct {
	Provider    string                       `json:"provider"`
	ModelName   string                       `json:"modelName"`
	Tone        string                       `json:"tone,omitempty"`
	Diagnostics generationDiagnosticsPersist `json:"diagnostics"`
}

type generationDiagnosticsPersist struct {
	Provider                      string                    `json:"provider"`
	ModelName                     string                    `json:"modelName"`
	Endpoint                      string                    `json:"endpoint"`
	StartedAt                     string                    `json:"startedAt"`
	DurationMs                    int64                     `json:"durationMs"`
	ActivityCount                 int                       `json:"activityCount"`
	RepoCount                     int                       `json:"repoCount"`
	SelectedCommits               int                       `json:"selectedCommits"`
	PromptChars                   int                       `json:"promptChars,omitempty"`
	ResponseStatus                int                       `json:"responseStatus,omitempty"`
	ErrorType                     string                    `json:"errorType,omitempty"`
	RawError                      string                    `json:"rawError,omitempty"`
	ParseError                    string                    `json:"parseError,omitempty"`
	Retried                       bool                      `json:"retried,omitempty"`
	RetryCount                    int                       `json:"retryCount,omitempty"`
	FinalResult                   string                    `json:"finalResult,omitempty"`
	FailedStage                   string                    `json:"failedStage,omitempty"`
	ValidationResult              string                    `json:"validationResult,omitempty"`
	UnloadAttempted               bool                      `json:"unloadAttempted,omitempty"`
	UnloadResult                  string                    `json:"unloadResult,omitempty"`
	UnloadError                   string                    `json:"unloadError,omitempty"`
	PhraseHopsUsed                int                       `json:"phraseHopsUsed,omitempty"`
	FieldRepairsApplied           int                       `json:"fieldRepairsApplied,omitempty"`
	ContentRepairAttempted        bool                      `json:"contentRepairAttempted,omitempty"`
	ContentRepairFields           []string                  `json:"contentRepairFields,omitempty"`
	ValidationReasonsBeforeRepair []string                  `json:"validationReasonsBeforeRepair,omitempty"`
	ValidationReasonsAfterRepair  []string                  `json:"validationReasonsAfterRepair,omitempty"`
	OptionalFieldsDropped         []string                  `json:"optionalFieldsDropped,omitempty"`
	DeterministicFieldsAdjusted   []string                  `json:"deterministicFieldsAdjusted,omitempty"`
	ValidationWarnings            []string                  `json:"validationWarnings,omitempty"`
	ContentRepairSucceeded        string                    `json:"contentRepairSucceeded,omitempty"`
	SimilarityIgnoredDueToOverlap bool                      `json:"similarityIgnoredDueToOverlap,omitempty"`
	RangeOverlapMax               float64                   `json:"rangeOverlapMax,omitempty"`
	MaterialOverlapMax            float64                   `json:"materialOverlapMax,omitempty"`
	SimilarityWarnings            []string                  `json:"similarityWarnings,omitempty"`
	Stages                        []stageDiagnosticsPersist `json:"stages,omitempty"`
}

type stageDiagnosticsPersist struct {
	Stage                 string `json:"stage"`
	StartedAt             string `json:"startedAt"`
	DurationMs            int64  `json:"durationMs"`
	PromptChars           int    `json:"promptChars"`
	ResponseStatus        int    `json:"responseStatus,omitempty"`
	ErrorType             string `json:"errorType,omitempty"`
	RawError              string `json:"rawError,omitempty"`
	ParseError            string `json:"parseError,omitempty"`
	Retried               bool   `json:"retried,omitempty"`
	RetryCount            int    `json:"retryCount,omitempty"`
	FinalResult           string `json:"finalResult,omitempty"`
	RawModelOutputPreview string `json:"rawModelOutputPreview,omitempty"`
	ExtractedJSONPreview  string `json:"extractedJsonPreview,omitempty"`
	DetectedThinkingBlock string `json:"detectedThinkingBlock,omitempty"`
	DetectedMarkdownFence string `json:"detectedMarkdownFence,omitempty"`
	DetectedJSONCandidate string `json:"detectedJsonCandidate,omitempty"`
}

func trimGenerationForPersist(d domain.GenerationDiagnostics) generationDiagnosticsPersist {
	out := generationDiagnosticsPersist{
		Provider:                      d.Provider,
		ModelName:                     d.ModelName,
		Endpoint:                      d.Endpoint,
		StartedAt:                     d.StartedAt,
		DurationMs:                    d.DurationMs,
		ActivityCount:                 d.ActivityCount,
		RepoCount:                     d.RepoCount,
		SelectedCommits:               d.SelectedCommits,
		PromptChars:                   d.PromptChars,
		ResponseStatus:                d.ResponseStatus,
		ErrorType:                     d.ErrorType,
		RawError:                      d.RawError,
		ParseError:                    d.ParseError,
		Retried:                       d.Retried,
		RetryCount:                    d.RetryCount,
		FinalResult:                   d.FinalResult,
		FailedStage:                   d.FailedStage,
		ValidationResult:              d.ValidationResult,
		UnloadAttempted:               d.UnloadAttempted,
		UnloadResult:                  d.UnloadResult,
		UnloadError:                   d.UnloadError,
		PhraseHopsUsed:                d.PhraseHopsUsed,
		FieldRepairsApplied:           d.FieldRepairsApplied,
		ContentRepairAttempted:        d.ContentRepairAttempted,
		ContentRepairFields:           append([]string(nil), d.ContentRepairFields...),
		ValidationReasonsBeforeRepair: append([]string(nil), d.ValidationReasonsBeforeRepair...),
		ValidationReasonsAfterRepair:  append([]string(nil), d.ValidationReasonsAfterRepair...),
		OptionalFieldsDropped:         append([]string(nil), d.OptionalFieldsDropped...),
		DeterministicFieldsAdjusted:   append([]string(nil), d.DeterministicFieldsAdjusted...),
		ValidationWarnings:            append([]string(nil), d.ValidationWarnings...),
		ContentRepairSucceeded:        d.ContentRepairSucceeded,
		SimilarityIgnoredDueToOverlap: d.SimilarityIgnoredDueToOverlap,
		RangeOverlapMax:               d.RangeOverlapMax,
		MaterialOverlapMax:            d.MaterialOverlapMax,
		SimilarityWarnings:            append([]string(nil), d.SimilarityWarnings...),
	}
	for _, s := range d.Stages {
		out.Stages = append(out.Stages, stageDiagnosticsPersist{
			Stage:                 s.Stage,
			StartedAt:             s.StartedAt,
			DurationMs:            s.DurationMs,
			PromptChars:           s.PromptChars,
			ResponseStatus:        s.ResponseStatus,
			ErrorType:             s.ErrorType,
			RawError:              s.RawError,
			ParseError:            s.ParseError,
			Retried:               s.Retried,
			RetryCount:            s.RetryCount,
			FinalResult:           s.FinalResult,
			RawModelOutputPreview: s.RawModelOutputPreview,
			ExtractedJSONPreview:  s.ExtractedJSONPreview,
			DetectedThinkingBlock: s.DetectedThinkingBlock,
			DetectedMarkdownFence: s.DetectedMarkdownFence,
			DetectedJSONCandidate: s.DetectedJSONCandidate,
		})
	}
	return out
}

func buildStoryJSON(k domain.Katha) ([]byte, error) {
	start, end, label := domain.ChapterRangePresentation(k.Range)
	doc := chapterPersistedJSON{
		SchemaVersion: chapterJSONSchemaVersion,
		Generation: generationPersistJSON{
			Provider:    k.Generation.Provider,
			ModelName:   k.Generation.ModelName,
			Tone:        k.Generation.Tone,
			Diagnostics: trimGenerationForPersist(k.Generation.Diagnostics),
		},
	}
	doc.Range.Start = start
	doc.Range.End = end
	doc.Range.Label = label
	doc.Source = k.Source
	doc.Chapter = k.Chapter
	doc.Material = k.Material
	return json.Marshal(doc)
}

func kathaFromRow(
	storyJSON string,
	rangeType, rangeStart, rangeEnd string,
	id string,
	createdAt, updatedAt string,
	sourceProvider, sourceHost, sourceScope string,
) (domain.Katha, error) {
	from, err := time.Parse(time.RFC3339, rangeStart)
	if err != nil {
		return domain.Katha{}, err
	}
	to, err := time.Parse(time.RFC3339, rangeEnd)
	if err != nil {
		return domain.Katha{}, err
	}
	created, err := time.Parse(time.RFC3339Nano, createdAt)
	if err != nil {
		created, err = time.Parse(time.RFC3339, createdAt)
		if err != nil {
			return domain.Katha{}, err
		}
	}

	var doc chapterPersistedJSON
	if err := json.Unmarshal([]byte(storyJSON), &doc); err != nil {
		return domain.Katha{}, fmt.Errorf("story_json: %w", err)
	}
	if doc.SchemaVersion != chapterJSONSchemaVersion {
		return domain.Katha{}, fmt.Errorf("story_json: unsupported schemaVersion %d", doc.SchemaVersion)
	}

	k := domain.Katha{
		ID:        id,
		CreatedAt: created,
		Range:     domain.TimeRange{Preset: domain.RangePreset(rangeType), From: from, To: to},
		Source:    doc.Source,
		Chapter:   doc.Chapter,
		Material:  doc.Material,
		SourceMetadata: domain.SourceMetadata{
			Provider: strings.TrimSpace(sourceProvider),
			Host:     strings.TrimSpace(sourceHost),
			Scope:    strings.TrimSpace(sourceScope),
		},
	}
	var stages []domain.GenerationStageDiagnostics
	for _, s := range doc.Generation.Diagnostics.Stages {
		stages = append(stages, domain.GenerationStageDiagnostics{
			Stage:                 s.Stage,
			StartedAt:             s.StartedAt,
			DurationMs:            s.DurationMs,
			PromptChars:           s.PromptChars,
			ResponseStatus:        s.ResponseStatus,
			ErrorType:             s.ErrorType,
			RawError:              s.RawError,
			ParseError:            s.ParseError,
			Retried:               s.Retried,
			RetryCount:            s.RetryCount,
			FinalResult:           s.FinalResult,
			RawModelOutputPreview: s.RawModelOutputPreview,
			ExtractedJSONPreview:  s.ExtractedJSONPreview,
			DetectedThinkingBlock: s.DetectedThinkingBlock,
			DetectedMarkdownFence: s.DetectedMarkdownFence,
			DetectedJSONCandidate: s.DetectedJSONCandidate,
		})
	}
	k.Generation = domain.GenerationInfo{
		Provider:  doc.Generation.Provider,
		ModelName: doc.Generation.ModelName,
		Tone:      doc.Generation.Tone,
		Diagnostics: domain.GenerationDiagnostics{
			Provider:                      doc.Generation.Diagnostics.Provider,
			ModelName:                     doc.Generation.Diagnostics.ModelName,
			Endpoint:                      doc.Generation.Diagnostics.Endpoint,
			StartedAt:                     doc.Generation.Diagnostics.StartedAt,
			DurationMs:                    doc.Generation.Diagnostics.DurationMs,
			ActivityCount:                 doc.Generation.Diagnostics.ActivityCount,
			RepoCount:                     doc.Generation.Diagnostics.RepoCount,
			SelectedCommits:               doc.Generation.Diagnostics.SelectedCommits,
			PromptChars:                   doc.Generation.Diagnostics.PromptChars,
			ResponseStatus:                doc.Generation.Diagnostics.ResponseStatus,
			ErrorType:                     doc.Generation.Diagnostics.ErrorType,
			RawError:                      doc.Generation.Diagnostics.RawError,
			ParseError:                    doc.Generation.Diagnostics.ParseError,
			Retried:                       doc.Generation.Diagnostics.Retried,
			RetryCount:                    doc.Generation.Diagnostics.RetryCount,
			FinalResult:                   doc.Generation.Diagnostics.FinalResult,
			FailedStage:                   doc.Generation.Diagnostics.FailedStage,
			ValidationResult:              doc.Generation.Diagnostics.ValidationResult,
			UnloadAttempted:               doc.Generation.Diagnostics.UnloadAttempted,
			UnloadResult:                  doc.Generation.Diagnostics.UnloadResult,
			UnloadError:                   doc.Generation.Diagnostics.UnloadError,
			PhraseHopsUsed:                doc.Generation.Diagnostics.PhraseHopsUsed,
			FieldRepairsApplied:           doc.Generation.Diagnostics.FieldRepairsApplied,
			ContentRepairAttempted:        doc.Generation.Diagnostics.ContentRepairAttempted,
			ContentRepairFields:           append([]string(nil), doc.Generation.Diagnostics.ContentRepairFields...),
			ValidationReasonsBeforeRepair: append([]string(nil), doc.Generation.Diagnostics.ValidationReasonsBeforeRepair...),
			ValidationReasonsAfterRepair:  append([]string(nil), doc.Generation.Diagnostics.ValidationReasonsAfterRepair...),
			OptionalFieldsDropped:         append([]string(nil), doc.Generation.Diagnostics.OptionalFieldsDropped...),
			DeterministicFieldsAdjusted:   append([]string(nil), doc.Generation.Diagnostics.DeterministicFieldsAdjusted...),
			ValidationWarnings:            append([]string(nil), doc.Generation.Diagnostics.ValidationWarnings...),
			ContentRepairSucceeded:        doc.Generation.Diagnostics.ContentRepairSucceeded,
			SimilarityIgnoredDueToOverlap: doc.Generation.Diagnostics.SimilarityIgnoredDueToOverlap,
			RangeOverlapMax:               doc.Generation.Diagnostics.RangeOverlapMax,
			MaterialOverlapMax:            doc.Generation.Diagnostics.MaterialOverlapMax,
			SimilarityWarnings:            append([]string(nil), doc.Generation.Diagnostics.SimilarityWarnings...),
			Stages:                        stages,
		},
	}
	_ = updatedAt
	return k, nil
}
