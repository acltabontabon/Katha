package domain

import "time"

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

// ToneMode selects how much personality the narrative writer uses in Stage 3 (journal JSON).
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

type Katha struct {
	ID                     string         `json:"id"`
	CreatedAt              time.Time      `json:"createdAt"`
	Range                  TimeRange      `json:"range"`
	Title                  string         `json:"title"`
	Summary                string         `json:"summary"`
	NarrativeSummary       string         `json:"narrativeSummary,omitempty"`
	StoryHook              string         `json:"storyHook,omitempty"`
	StoryExecution         string         `json:"storyExecution,omitempty"`
	StoryReflection        string         `json:"storyReflection,omitempty"`
	StoryMeaning           string         `json:"storyMeaning,omitempty"`
	Opening                string         `json:"opening"`
	OpeningEvidence        []string       `json:"openingEvidence,omitempty"`
	Workstreams            []string       `json:"workstreams"`
	TopProjects            []TopProject   `json:"topProjects"`
	KeyMoments             []string       `json:"keyMoments"`
	KeyMomentsEvidence     [][]string     `json:"keyMomentsEvidence,omitempty"`
	ProblemsSolved         []string       `json:"problemsSolved"`
	ProblemsSolvedEvidence [][]string     `json:"problemsSolvedEvidence,omitempty"`
	FrictionPoints         []string       `json:"frictionPoints"`
	FrictionEvidence       [][]string     `json:"frictionEvidence,omitempty"`
	Learnings              []string       `json:"learnings"`
	LearningsEvidence      [][]string     `json:"learningsEvidence,omitempty"`
	Evidence               []EvidenceItem `json:"evidence"`
	PerformanceReviewNotes []string       `json:"performanceReviewNotes"`
	PerformanceEvidence    [][]string     `json:"performanceEvidence,omitempty"`
	NextChapter            []string       `json:"nextChapter"`
	Themes                 []string       `json:"themes"`
	Narrative              string         `json:"narrative"`
	Raw                    []string       `json:"raw"`
	Timeline               []Timeline     `json:"timeline"`
	Generation             GenerationInfo `json:"generation"`
}

type Timeline struct {
	Label string    `json:"label"`
	At    time.Time `json:"at"`
	Kind  string    `json:"kind"`
}

type TopProject struct {
	Repo            string   `json:"repo"`
	Summary         string   `json:"summary"`
	WhatHappened    string   `json:"whatHappened,omitempty"`
	WhyItMattered   string   `json:"whyItMattered,omitempty"`
	EvidenceCommits []string `json:"evidenceCommits,omitempty"`
	ActivityCount   int      `json:"activityCount"`
	Themes          []string `json:"themes"`
}

type EvidenceItem struct {
	Label string `json:"label"`
	Repo  string `json:"repo"`
	Type  string `json:"type"`
	URL   string `json:"url"`
}

type GenerationInfo struct {
	Provider    string                `json:"provider"`
	ModelName   string                `json:"modelName"`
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

type GenerationRequest struct {
	PreferOllama         bool
	ModelName            string
	Debug                bool
	OnGenerationProgress func(GenerationProgress)
}

type GenerationDiagnostics struct {
	Provider          string                       `json:"provider"`
	ModelName         string                       `json:"modelName"`
	Endpoint          string                       `json:"endpoint"`
	StartedAt         string                       `json:"startedAt"`
	DurationMs        int64                        `json:"durationMs"`
	ActivityCount     int                          `json:"activityCount"`
	RepoCount         int                          `json:"repoCount"`
	SelectedCommits   int                          `json:"selectedCommits"`
	PromptChars       int                          `json:"promptChars"`
	ResponseStatus    int                          `json:"responseStatus"`
	ErrorType         string                       `json:"errorType"`
	RawError          string                       `json:"rawError"`
	ParseError        string                       `json:"parseError"`
	Retried           bool                         `json:"retried"`
	RetryCount        int                          `json:"retryCount"`
	FinalResult       string                       `json:"finalResult"`
	FailedStage       string                       `json:"failedStage"`
	Stages            []GenerationStageDiagnostics `json:"stages"`
	DebugSummary      string                       `json:"debugSummary,omitempty"`
	ValidationResult  string                       `json:"validationResult"`
	ValidationReasons []string                     `json:"validationReasons,omitempty"`
	UnloadAttempted   bool                         `json:"unloadAttempted"`
	UnloadResult      string                       `json:"unloadResult"`
	UnloadError       string                       `json:"unloadError,omitempty"`
}

type GenerationStageDiagnostics struct {
	Stage                    string `json:"stage"`
	StartedAt                string `json:"startedAt"`
	DurationMs               int64  `json:"durationMs"`
	PromptChars              int    `json:"promptChars"`
	ResponseStatus           int    `json:"responseStatus"`
	ErrorType                string `json:"errorType"`
	RawError                 string `json:"rawError"`
	ParseError               string `json:"parseError"`
	Retried                  bool   `json:"retried"`
	RetryCount               int    `json:"retryCount"`
	FinalResult              string `json:"finalResult"`
	TimeoutMs                int64  `json:"timeoutMs,omitempty"`
	RepoCount                int    `json:"repoCount,omitempty"`
	EvidenceCount            int    `json:"evidenceCount,omitempty"`
	PromptCharsBeforeCompact int    `json:"promptCharsBeforeCompact,omitempty"`
	PromptCharsAfterCompact  int    `json:"promptCharsAfterCompact,omitempty"`
	// SchemaRecovery is set on success when Stage 3 JSON was repaired (e.g. missing optional fields).
	SchemaRecovery string `json:"schemaRecovery,omitempty"`
	// Parse debug (populated on json_parse_failed / envelope parse issues).
	RawModelOutputPreview string                    `json:"rawModelOutputPreview,omitempty"`
	ExtractedJSONPreview  string                    `json:"extractedJsonPreview,omitempty"`
	DetectedThinkingBlock string                    `json:"detectedThinkingBlock,omitempty"` // "yes" or "no"
	DetectedMarkdownFence string                    `json:"detectedMarkdownFence,omitempty"` // "yes" or "no"
	DetectedJSONCandidate string                    `json:"detectedJsonCandidate,omitempty"` // "yes" or "no"
	Normalization         *NormalizationDiagnostics `json:"normalization,omitempty"`
}
