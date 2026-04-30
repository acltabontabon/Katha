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
	Opening                string         `json:"opening"`
	Workstreams            []string       `json:"workstreams"`
	TopProjects            []TopProject   `json:"topProjects"`
	KeyMoments             []string       `json:"keyMoments"`
	ProblemsSolved         []string       `json:"problemsSolved"`
	FrictionPoints         []string       `json:"frictionPoints"`
	Learnings              []string       `json:"learnings"`
	Evidence               []EvidenceItem `json:"evidence"`
	PerformanceReviewNotes []string       `json:"performanceReviewNotes"`
	NextChapter            string         `json:"nextChapter"`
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
	Repo          string   `json:"repo"`
	Summary       string   `json:"summary"`
	ActivityCount int      `json:"activityCount"`
	Themes        []string `json:"themes"`
}

type EvidenceItem struct {
	Label string `json:"label"`
	Repo  string `json:"repo"`
	Type  string `json:"type"`
	URL   string `json:"url"`
}

type GenerationInfo struct {
	Provider       string `json:"provider"`
	ModelName      string `json:"modelName"`
	FallbackUsed   bool   `json:"fallbackUsed"`
	FallbackReason string `json:"fallbackReason"`
	Note           string `json:"note"`
}

type GenerationRequest struct {
	PreferOllama bool
	ModelName    string
	Debug        bool
}
