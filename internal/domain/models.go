package domain

import (
	"time"
)

type RangePreset string

const (
	RangeWeekly  RangePreset = "weekly"
	RangeMonthly RangePreset = "monthly"
	RangeYTD     RangePreset = "ytd"
	RangeCustom  RangePreset = "custom"
)

type ActivityKind string

const (
	ActivityCommit   ActivityKind = "commit"
	ActivityPR       ActivityKind = "pull_request"
	ActivityIssue    ActivityKind = "issue"
	ActivityBugFix   ActivityKind = "bug_fix"
	ActivityRefactor ActivityKind = "refactor"
	ActivityFeature  ActivityKind = "feature"
)

// ToneMode selects generation voice (fixed reflective).
type ToneMode string

const (
	ToneClear      ToneMode = "clear"
	ToneReflective ToneMode = "reflective"
	ToneCasual     ToneMode = "casual"
	TonePlayful    ToneMode = "playful"
)

// NormalizeTone maps any legacy or API string to the single supported generation voice (reflective).
func NormalizeTone(s string) ToneMode {
	return ToneReflective
}

// EffectiveTone returns the fixed journal voice used for all generation.
func EffectiveTone(t ToneMode) ToneMode {
	return ToneReflective
}

type MockTheme string

const (
	MockThemeBalanced        MockTheme = "balanced"
	MockThemeFeatureHeavy    MockTheme = "feature-heavy"
	MockThemeBugFixing       MockTheme = "bug-fixing"
	MockThemeRefactorCleanup MockTheme = "refactor-cleanup"
	MockThemeChaoticIncident MockTheme = "chaotic-incident"
)

type FetchOptions struct {
	MockTheme MockTheme `json:"mockTheme"`
}

type TimeRange struct {
	Preset RangePreset `json:"preset"`
	From   time.Time   `json:"from"`
	To     time.Time   `json:"to"`
}

type RawActivity struct {
	ID          string                 `json:"id"`
	Source      string                 `json:"source"`
	Type        ActivityKind           `json:"type"`
	Title       string                 `json:"title"`
	Description string                 `json:"description"`
	Repo        string                 `json:"repo"`
	URL         string                 `json:"url"`
	Timestamp   time.Time              `json:"timestamp"`
	Metadata    map[string]interface{} `json:"metadata"`
	Tags        []string               `json:"tags"`
}

type NormalizedActivity struct {
	ID          string       `json:"id"`
	Kind        ActivityKind `json:"kind"`
	Summary     string       `json:"summary"`
	Repo        string       `json:"repo"`
	OccurredAt  time.Time    `json:"occurredAt"`
	Theme       string       `json:"theme"`
	ImpactScore int          `json:"impactScore"`
}

type WeeklyActivity struct {
	Range      TimeRange            `json:"range"`
	Fragments  []NormalizedActivity `json:"fragments"`
	Events     []NormalizedActivity `json:"events"`
	Highlights []string             `json:"highlights"`
	Themes     []string             `json:"themes"`
}

type RangeActivity struct {
	Range           TimeRange            `json:"range"`
	Activities      []NormalizedActivity `json:"activities"`
	ThemeCounts     map[string]int       `json:"themeCounts"`
	WorkstreamStats map[string]int       `json:"workstreamStats"`
}

type GenerationInfo struct {
	Provider    string                `json:"provider"`
	ModelName   string                `json:"modelName"`
	Endpoint    string                `json:"endpoint,omitempty"`
	Tone        string                `json:"tone,omitempty"`
	Diagnostics GenerationDiagnostics `json:"diagnostics"`
}

// GenerationProgress describes coarse progress for the main Generate Katha flow (UI).
type GenerationProgress struct {
	Stage    string `json:"stage"`
	Label    string `json:"label"`
	Progress int    `json:"progress"`
	Detail   string `json:"detail,omitempty"`
	Current  int    `json:"current,omitempty"`
	Total    int    `json:"total,omitempty"`
}

// RepoSummaryProgressStart returns percent when starting repo `current` (1-based) of `total`.
func RepoSummaryProgressStart(current, total int) int {
	if total <= 0 {
		return 40
	}
	if current < 1 {
		current = 1
	}
	if current > total {
		current = total
	}
	return 25 + (30*(current-1))/total
}

// RepoSummaryProgressComplete returns percent after finishing all repository summaries.
func RepoSummaryProgressComplete() int { return 55 }

// GenerationRequest is the per-call input for a chapter generation. It is
// intentionally minimal: prompts to Ollama are built only from the current
// range's activity. No prior chapter titles, closing lines, excerpts, or
// dedup metadata are carried across runs (Ollama itself is stateless between
// /api/generate calls; Katha does not inject continuity context).
type GenerationRequest struct {
	PreferOllama         bool
	ModelName            string
	Debug                bool
	OnGenerationProgress func(GenerationProgress)
	// ChapterOrdinal is used only for storage/display, never surfaced to the
	// model as a continuation cue.
	ChapterOrdinal int
}

// GenerationDiagnostics is a slim record of one chapter generation call.
type GenerationDiagnostics struct {
	Provider                 string                       `json:"provider"`
	ModelName                string                       `json:"modelName"`
	Endpoint                 string                       `json:"endpoint"`
	StartedAt                string                       `json:"startedAt"`
	DurationMs               int64                        `json:"durationMs"`
	ActivityCount            int                          `json:"activityCount"`
	RepoCount                int                          `json:"repoCount"`
	SelectedCommits          int                          `json:"selectedCommits"`
	PromptChars              int                          `json:"promptChars"`
	ResponseStatus           int                          `json:"responseStatus"`
	ErrorType                string                       `json:"errorType"`
	RawError                 string                       `json:"rawError"`
	ParseError               string                       `json:"parseError"`
	Retried                  bool                         `json:"retried"`
	RetryCount               int                          `json:"retryCount"`
	FinalResult              string                       `json:"finalResult"`
	FailedStage              string                       `json:"failedStage"`
	Stages                   []GenerationStageDiagnostics `json:"stages"`
	ValidationResult         string                       `json:"validationResult"`
	ValidationReasons        []string                     `json:"validationReasons,omitempty"`
	UnloadAttempted          bool                         `json:"unloadAttempted"`
	UnloadResult             string                       `json:"unloadResult"`
	UnloadError              string                       `json:"unloadError,omitempty"`
	PhraseHopsUsed           int                          `json:"phraseHopsUsed,omitempty"`
	FieldRepairsApplied      int                          `json:"fieldRepairsApplied,omitempty"`
	CompressedThemeCount     int                          `json:"compressedThemeCount,omitempty"`
	FinalPromptMaterialCount int                          `json:"finalPromptMaterialCount,omitempty"`
	RepairAttempted          bool                         `json:"repairAttempted,omitempty"`
	RepairSucceeded          bool                         `json:"repairSucceeded,omitempty"`
	// New fields after refactor
	Stage1                   GenerationStageDiagnostics   `json:"stage1,omitempty"`
	JSONRepair               GenerationStageDiagnostics   `json:"jsonRepair,omitempty"`
	ContentRepairDiagnostics []GenerationStageDiagnostics `json:"contentRepairDiagnostics,omitempty"`
	PhraseHopDiagnostics     []GenerationStageDiagnostics `json:"phraseHopDiagnostics,omitempty"`
	SourceTouched            ChapterSourceTouched         `json:"sourceTouched,omitempty"`

	// Content-level repair diagnostics (per-field repairs, distinct from RepairAttempted which is
	// the structural JSON repair). ContentRepairAttempted is true whenever the first validation pass
	// surfaced any issues that triggered targeted repairs (title/openingLine/body/closingLine/tags/
	// carryForward/thread). ContentRepairFields lists which field repairs actually ran. The before/
	// after reason slices let the failure card show what changed and what is still failing.
	ContentRepairAttempted        bool     `json:"contentRepairAttempted,omitempty"`
	ContentRepairFields           []string `json:"contentRepairFields,omitempty"`
	ValidationReasonsBeforeRepair []string `json:"validationReasonsBeforeRepair,omitempty"`
	ValidationReasonsAfterRepair  []string `json:"validationReasonsAfterRepair,omitempty"`
	// YTD post-repair polish and outcome (optional metadata; empty when unused).
	OptionalFieldsDropped       []string `json:"optionalFieldsDropped,omitempty"`
	DeterministicFieldsAdjusted []string `json:"deterministicFieldsAdjusted,omitempty"`
	ValidationWarnings          []string `json:"validationWarnings,omitempty"`
	ContentRepairSucceeded      string   `json:"contentRepairSucceeded,omitempty"` // "full" | "partial"
	// Overlap-aware similarity (optional; set during chapter generation when recent chapters are compared).
	SimilarityIgnoredDueToOverlap bool     `json:"similarityIgnoredDueToOverlap,omitempty"`
	RangeOverlapMax               float64  `json:"rangeOverlapMax,omitempty"`
	MaterialOverlapMax            float64  `json:"materialOverlapMax,omitempty"`
	SimilarityWarnings            []string `json:"similarityWarnings,omitempty"`
}

// GenerationStageDiagnostics captures one Ollama round-trip (chapter or repair).
type GenerationStageDiagnostics struct {
	Stage                 string `json:"stage"`
	StartedAt             string `json:"startedAt"`
	DurationMs            int64  `json:"durationMs"`
	PromptChars           int    `json:"promptChars"`
	ResponseStatus        int    `json:"responseStatus"`
	ErrorType             string `json:"errorType"`
	RawError              string `json:"rawError"`
	ParseError            string `json:"parseError"`
	Retried               bool   `json:"retried"`
	RetryCount            int    `json:"retryCount"`
	FinalResult           string `json:"finalResult"`
	TimeoutMs             int64  `json:"timeoutMs,omitempty"`
	RepoCount             int    `json:"repoCount,omitempty"`
	RawModelOutputPreview string `json:"rawModelOutputPreview,omitempty"`
	ExtractedJSONPreview  string `json:"extractedJsonPreview,omitempty"`
	DetectedThinkingBlock string `json:"detectedThinkingBlock,omitempty"`
	DetectedMarkdownFence string `json:"detectedMarkdownFence,omitempty"`
	DetectedJSONCandidate string `json:"detectedJsonCandidate,omitempty"`
}
