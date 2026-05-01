package pipeline

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"

	"Katha/internal/bootstrap"
	"Katha/internal/domain"
)

var (
	conventionalCommitPrefix = regexp.MustCompile(`(?i)^(feat|fix|refactor|perf|docs|test|chore)(\(|:|\s)`)
	// RE2 has no \b; anchor bump-noise at start (optionally "bump version") then word break via space/end.
	bumpVersionNoise = regexp.MustCompile(`(?i)^bump(\s+version)?(\s|$|[/:])`)
)

const (
	ollamaGenerateEndpoint = "http://127.0.0.1:11434/api/generate"
	maxActivitiesTotal     = 200
	maxActivitiesPerRepo   = 45
	stage1CommitLimit      = 15
	stage1PromptMaxChars   = 6000
	stage2PromptMaxChars   = 10000
	// stage3TotalPromptMax is the combined budget for system + user prompts sent to Ollama for the final story.
	stage3TotalPromptMax = 9600
	ollamaStage1Timeout  = 90 * time.Second
	ollamaStage2Timeout  = 120 * time.Second
	ollamaStage3Timeout  = 180 * time.Second
	transientRetryLimit  = 1
	parseRetryLimit      = 1
	filterVersion        = "v3"
)

const kathaSystemPrompt = `You are Katha, a personal engineering journal writer.
Katha means: your work, told as a story—reflective and human, never a dashboard or commit recap.
You are not writing a summary or a changelog. You write a reflective engineering journal from the evidence.
Write as a thoughtful engineer journaling: honest, professional, readable. A little subtle personality is welcome when it serves the story—never loud or performative.
Use only the provided evidence. Do not invent impact. Avoid report-style tally language.
Four narrative beats (storyHook, storyExecution, storyReflection, storyMeaning)—each is exactly one paragraph; the server joins them with blank lines for reading pace.
1) storyHook (opening): what happened this period—must name a real repo and a theme; 2–3 short sentences; one idea per sentence; avoid report openers.
2) storyExecution: concrete moves only—refactors, UI, setup, diagnostics, tests—grounded in evidence; 2–3 short sentences; do NOT recap storyHook or preview reflection.
3) storyReflection: what the work revealed—insight, tension, tradeoff, or lesson; prefer openings like "What became clear", "This effort exposed", "The real shift was"; do NOT summarize prior paragraphs.
4) storyMeaning (forward): direction, intent, or what to carry next—do NOT restate reflection.
Keep each sentence roughly 25–35 words; avoid chained clauses that blow past ~45 words. Do not repeat the same idea across beats. Do not sound like GitHub activity prose.
Return valid JSON only.`

// stage3SchemaCompact keeps Stage 3 user prompts small for qwen2.5:7b reliability.
const stage3SchemaCompact = `Return JSON only. No markdown, comments, or prose outside JSON. No newlines inside strings.
Shape: {"title":"string","subtitle":"string (optional)","storyHook":"string (required)","storyExecution":"string (required)","storyReflection":"string (required)","storyMeaning":"string (required)","topProjects":["owner/repo — summary"],"keyMoments":["string"],"problemsSolved":["string"],"frictionPoints":["string"],"learnings":["string"],"performanceReviewNotes":["string"],"nextChapter":["string"],"themes":["string"]}
Required: title, storyHook, storyExecution, storyReflection, storyMeaning, topProjects, keyMoments, problemsSolved, frictionPoints, learnings, performanceReviewNotes, nextChapter, themes (arrays may be empty). subtitle optional. Omit narrativeSummary and opening (server composes display opening from the four beats with blank lines between paragraphs).
storyHook: one paragraph only, 2–3 sentences; first sentence MUST include the exact primaryRepo string from storyHookSeed and a theme from that seed (or distilled themes); opening beat only—never a generic period recap.
storyExecution: one paragraph only, 2–3 sentences; concrete engineering moves (refactor, UI, setup, tests, tooling)—no recap of storyHook and no forward-looking closure (save that for storyMeaning).
storyReflection: one paragraph only, 2–3 sentences; insight, tension, or lesson—not a recap of storyHook or storyExecution.
storyMeaning: one paragraph only, 2–3 sentences; takeaway or forward intent—not a recap of storyReflection.
Title: theme-based on titleSeed and context; never use the date range as the title.
Avoid: Engineering Journal, Katha Journal, Growth and Progress, Weekly Summary, April Journal, Monthly Recap, A Chapter of Growth.
Good style: "From Mock Data to GitHub-Backed Stories", "Refining Katha's Local Writer", "Improving Local AI Generation Reliability".
If activityCounts.total>=8: topProjects must include one entry per repository that actually appears in topRepositories, up to 2–3 strings (when only one repository has activity, a single topProject is enough); each string starts with a repo from topRepositories; keyMoments 2–3 full sentences when activity is broad (1 can suffice for a single-repo, commit-light week); problemsSolved and learnings scale with evidence—do not invent cross-repo breadth; performanceReviewNotes at least 1; nextChapter 2 items when multiple repositories had work, otherwise 1 is enough for a single-repo stretch. Never more than 3 items in any list field — extra detail belongs in storyReflection or storyMeaning, not list spam.
Banned phrases anywhere: growth and progress, journey of growth, as I reflect, final stretch, steady execution, dominant thread, code fragments, diverse contributors, during this period, commits across, this period saw, the period saw, significant activity, significant work, notable changes, efforts were focused, efforts were made, work was focused, work was done across, across multiple projects, foundational structures.`

type OllamaJournalGenerator struct {
	httpClient *http.Client
	cacheMu    sync.RWMutex
	stage1     map[string]repoInterpretation
}

func NewOllamaJournalGenerator() OllamaJournalGenerator {
	return OllamaJournalGenerator{
		httpClient: &http.Client{Timeout: 0},
		stage1:     map[string]repoInterpretation{},
	}
}

func countCommitsInEvidence(evidence []repoEvidence) int {
	n := 0
	for _, e := range evidence {
		n += len(e.CommitMessages)
	}
	return n
}

func buildStoryQualityHints(prepared preparedInput, knownRepos []string, stage2 crossRepoSynthesis) StoryQualityHints {
	return StoryQualityHints{
		PeriodSummary:   stage2.PeriodSummary,
		Themes:          stage2.DominantThemes,
		RepoCount:       len(knownRepos),
		SelectedCommits: prepared.ActivitySummary.Commits,
		PRCount:         prepared.ActivitySummary.PRs,
		IssueCount:      prepared.ActivitySummary.Issues,
	}
}

func (g OllamaJournalGenerator) Generate(ctx context.Context, rangeActivity domain.RangeActivity, weekly domain.WeeklyActivity, rawActivities []domain.RawActivity, req domain.GenerationRequest) (domain.Katha, error) {
	modelName := bootstrap.DefaultModel
	if strings.TrimSpace(req.ModelName) != "" {
		modelName = strings.TrimSpace(req.ModelName)
	}
	if modelName != bootstrap.DefaultModel {
		modelName = bootstrap.DefaultModel
	}
	startedAt := time.Now()
	diag := domain.GenerationDiagnostics{
		Provider:      "ollama",
		ModelName:     modelName,
		Endpoint:      ollamaGenerateEndpoint,
		StartedAt:     startedAt.Format(time.RFC3339),
		ActivityCount: len(rawActivities),
		FinalResult:   "failed",
		Stages:        []domain.GenerationStageDiagnostics{},
	}
	prepared := prepareModelInput(rangeActivity, rawActivities)
	repoEvidenceList := buildAllRepoEvidence(prepared)
	if len(repoEvidenceList) == 0 {
		diag.ErrorType = "empty_response"
		diag.RawError = "no repository activity available after preprocessing"
		diag.DurationMs = time.Since(startedAt).Milliseconds()
		return domain.Katha{}, &GenerationError{
			Code:        "empty_response",
			Reason:      "No usable repository activity remained after filtering.",
			Cause:       errors.New(diag.RawError),
			Diagnostics: diag,
		}
	}
	diag.RepoCount = len(repoEvidenceList)
	diag.SelectedCommits = countCommitsInEvidence(repoEvidenceList)
	knownRepos := make([]string, 0, len(repoEvidenceList))
	for _, e := range repoEvidenceList {
		knownRepos = append(knownRepos, e.Repo)
	}

	repoSummaries, stage1Diag, err := g.runStage1(ctx, modelName, rangeActivity.Range, repoEvidenceList, req)
	diag.Stages = append(diag.Stages, stage1Diag...)
	if err != nil {
		return domain.Katha{}, g.wrapStageFailure(diag, startedAt, "stage1", err)
	}
	synthesis, stage2Diag, err := g.runStage2(ctx, modelName, rangeActivity.Range, prepared, repoSummaries, req)
	diag.Stages = append(diag.Stages, stage2Diag)
	if err != nil {
		return domain.Katha{}, g.wrapStageFailure(diag, startedAt, "stage2", err)
	}
	story, stage3Diag, validationResult, validationReasons, err := g.runStage3(ctx, modelName, rangeActivity.Range, repoSummaries, synthesis, prepared, req, knownRepos)
	diag.Stages = append(diag.Stages, stage3Diag)
	if err != nil {
		if validationResult != "" {
			diag.ValidationResult = validationResult
		}
		if len(validationReasons) > 0 {
			diag.ValidationReasons = append([]string(nil), validationReasons...)
		}
		return domain.Katha{}, g.wrapStageFailure(diag, startedAt, "stage3", err)
	}
	diag.ValidationResult = validationResult
	diag.ValidationReasons = validationReasons
	diag.DurationMs = time.Since(startedAt).Milliseconds()
	diag.FinalResult = "success"
	diag.PromptChars = stage1DiagTotalPrompt(stage1Diag) + stage2Diag.PromptChars + stage3Diag.PromptChars
	diag.ResponseStatus = stage3Diag.ResponseStatus
	diag.Retried = stage2Diag.Retried || stage3Diag.Retried || stage1HasRetry(stage1Diag)
	diag.RetryCount = stage2Diag.RetryCount + stage3Diag.RetryCount + stage1RetryCount(stage1Diag)
	if req.Debug {
		diag.DebugSummary = buildGenerationDebugSummary(repoEvidenceList, repoSummaries, stage3Diag)
	}
	out := toKathaFromModel(story, rangeActivity, weekly, prepared, modelName, domain.EffectiveTone(req.Tone))
	out.Generation.Diagnostics = diag
	return out, nil
}

type ollamaGenerateResponse struct {
	Response string `json:"response"`
}

type finalTopProject struct {
	Repo            string   `json:"repo"`
	Summary         string   `json:"summary"`
	WhyItMatters    string   `json:"whyItMatters"`
	EvidenceCommits []string `json:"evidence"`
	ActivityCount   int      `json:"activityCount"`
	Themes          []string `json:"themes,omitempty"`
}

type finalStoryDraft struct {
	Title                  string            `json:"title"`
	Subtitle               string            `json:"subtitle"`
	NarrativeSummary       string            `json:"narrativeSummary"`
	Summary                string            `json:"summary,omitempty"`
	StoryHook              string            `json:"storyHook"`
	StoryExecution         string            `json:"storyExecution"`
	StoryReflection        string            `json:"storyReflection"`
	StoryMeaning           string            `json:"storyMeaning"`
	Opening                string            `json:"opening"`
	OpeningEvidence        []string          `json:"-"`
	TopProjects            []finalTopProject `json:"topProjects"`
	KeyMoments             []string          `json:"keyMoments"`
	KeyMomentsEvidence     [][]string        `json:"-"`
	ProblemsSolved         []string          `json:"problemsSolved"`
	ProblemsSolvedEvidence [][]string        `json:"-"`
	FrictionPoints         []string          `json:"frictionPoints"`
	FrictionEvidence       [][]string        `json:"-"`
	Learnings              []string          `json:"learnings"`
	LearningsEvidence      [][]string        `json:"-"`
	PerformanceReviewNotes []string          `json:"performanceReviewNotes"`
	PerformanceEvidence    [][]string        `json:"-"`
	NextChapter            []string          `json:"nextChapter"`
	Themes                 []string          `json:"themes"`
}

type repoStageInput struct {
	Repo         string   `json:"repo"`
	Commits      []string `json:"commits"`
	PRTitles     []string `json:"prTitles"`
	IssueTitles  []string `json:"issueTitles"`
	CommitCount  int      `json:"commitCount"`
	PRCount      int      `json:"prCount"`
	IssueCount   int      `json:"issueCount"`
	ActivitySize int      `json:"activitySize"`
}

type repoInterpretation struct {
	Repo                        string   `json:"repo"`
	PlainEnglishSummary         string   `json:"plainEnglishSummary"`
	Themes                      []string `json:"themes"`
	NotableChanges              []string `json:"notableChanges"`
	Evidence                    []string `json:"evidence"`
	ProblemsSuggestedByActivity []string `json:"problemsSuggestedByActivity"`
	FrictionSignals             []string `json:"frictionSignals"`
}

type synthTopProject struct {
	Repo          string   `json:"repo"`
	Summary       string   `json:"summary"`
	WhyItMatters  string   `json:"whyItMatters"`
	ActivityCount int      `json:"activityCount"`
	Evidence      []string `json:"evidence"`
}

type crossRepoSynthesis struct {
	PeriodSummary  string            `json:"periodSummary"`
	DominantThemes []string          `json:"dominantThemes"`
	TopProjects    []synthTopProject `json:"topProjects"`
	KeyMoments     []string          `json:"keyMoments"`
	ProblemsSolved []string          `json:"problemsSolved"`
	FrictionPoints []string          `json:"frictionPoints"`
	Learnings      []string          `json:"learnings"`
	NextFocus      []string          `json:"nextFocus"`
}

type preparedActivity struct {
	Type      string `json:"type"`
	Repo      string `json:"repo"`
	Title     string `json:"title"`
	URL       string `json:"url"`
	Timestamp string `json:"timestamp"`
}

type preparedInput struct {
	DateRange struct {
		From string `json:"from"`
		To   string `json:"to"`
	} `json:"dateRange"`
	ActivitySummary struct {
		Total    int `json:"total"`
		Commits  int `json:"commits"`
		PRs      int `json:"pullRequests"`
		Issues   int `json:"issues"`
		RepoSize int `json:"repositories"`
	} `json:"activitySummary"`
	TopRepositories []struct {
		Repo          string `json:"repo"`
		ActivityCount int    `json:"activityCount"`
	} `json:"topRepositories"`
	ActivitiesByRepo map[string][]preparedActivity `json:"activitiesByRepo"`
	Activities       []preparedActivity            `json:"activities"`
}

type stageResult struct {
	text     string
	status   int
	duration time.Duration
}

type GenerationError struct {
	Code        string
	Reason      string
	Cause       error
	Diagnostics domain.GenerationDiagnostics
}

func (e *GenerationError) Error() string {
	if e.Cause == nil {
		return e.Reason
	}
	return fmt.Sprintf("%s: %v", e.Reason, e.Cause)
}

func (e *GenerationError) Unwrap() error {
	return e.Cause
}

func (e *GenerationError) FriendlyMessage() string {
	switch e.Code {
	case "not_running":
		return "Ollama is not running."
	case "model_missing":
		return "The storytelling model is not installed."
	case "timeout":
		return "The local model took too long to respond."
	case "prompt_too_large":
		return "This date range produced too much activity for the current model."
	case "json_parse_failed":
		return "The local model responded, but Katha could not read the response format."
	case "story_incomplete":
		return "The local model returned valid JSON, but the story object was missing required fields after normalization."
	case "empty_response":
		return "The local model returned an empty response."
	case "quality_check_failed":
		return "The generated journal did not meet Katha's grounded-writing rules after a retry. Try a smaller date range or generate again."
	default:
		return "Ollama could not complete this generation."
	}
}

func (g OllamaJournalGenerator) wrapStageFailure(base domain.GenerationDiagnostics, startedAt time.Time, stage string, err error) error {
	genErr := classifyGenerationError(err)
	base.DurationMs = time.Since(startedAt).Milliseconds()
	base.ErrorType = genErr.Code
	base.RawError = sanitizeRawError(genErr.Cause)
	base.FinalResult = "failed"
	base.FailedStage = stage
	base.PromptChars = 0
	for _, s := range base.Stages {
		base.PromptChars += s.PromptChars
		base.RetryCount += s.RetryCount
		if s.Retried {
			base.Retried = true
		}
		if s.ResponseStatus > 0 {
			base.ResponseStatus = s.ResponseStatus
		}
		if strings.TrimSpace(s.ParseError) != "" {
			base.ParseError = s.ParseError
		}
	}
	return &GenerationError{
		Code:        genErr.Code,
		Reason:      genErr.FriendlyMessage(),
		Cause:       genErr.Cause,
		Diagnostics: base,
	}
}

func prepareModelInput(rangeActivity domain.RangeActivity, rawActivities []domain.RawActivity) preparedInput {
	seen := map[string]struct{}{}
	filtered := make([]domain.RawActivity, 0, len(rawActivities))
	for _, activity := range rawActivities {
		key := strings.Join([]string{
			activity.ID,
			string(activity.Type),
			activity.Repo,
			activity.Title,
			activity.Timestamp.UTC().Format(time.RFC3339),
		}, "|")
		if _, exists := seen[key]; exists {
			continue
		}
		seen[key] = struct{}{}
		filtered = append(filtered, activity)
	}

	sort.Slice(filtered, func(i, j int) bool {
		return filtered[i].Timestamp.After(filtered[j].Timestamp)
	})

	perRepoCount := map[string]int{}
	selected := make([]domain.RawActivity, 0, min(len(filtered), maxActivitiesTotal))
	for _, activity := range filtered {
		if len(selected) >= maxActivitiesTotal {
			break
		}
		if perRepoCount[activity.Repo] >= maxActivitiesPerRepo {
			continue
		}
		perRepoCount[activity.Repo]++
		selected = append(selected, activity)
	}

	grouped := map[string][]preparedActivity{}
	repoCounts := map[string]int{}
	commits := 0
	prs := 0
	issues := 0
	allActivities := make([]preparedActivity, 0, len(selected))

	for _, activity := range selected {
		repoCounts[activity.Repo]++
		switch activity.Type {
		case domain.ActivityCommit:
			commits++
		case domain.ActivityPR:
			prs++
		case domain.ActivityIssue:
			issues++
		}
		item := preparedActivity{
			Type:      string(activity.Type),
			Repo:      activity.Repo,
			Title:     strings.TrimSpace(activity.Title),
			URL:       strings.TrimSpace(activity.URL),
			Timestamp: activity.Timestamp.Format(time.RFC3339),
		}
		grouped[activity.Repo] = append(grouped[activity.Repo], item)
		allActivities = append(allActivities, item)
	}

	type repoCount struct {
		repo  string
		count int
	}
	repos := make([]repoCount, 0, len(repoCounts))
	for repo, count := range repoCounts {
		repos = append(repos, repoCount{repo: repo, count: count})
	}
	sort.Slice(repos, func(i, j int) bool { return repos[i].count > repos[j].count })

	input := preparedInput{
		ActivitiesByRepo: grouped,
		Activities:       allActivities,
	}
	input.DateRange.From = rangeActivity.Range.From.Format("2006-01-02")
	input.DateRange.To = rangeActivity.Range.To.Format("2006-01-02")
	input.ActivitySummary.Total = len(selected)
	input.ActivitySummary.Commits = commits
	input.ActivitySummary.PRs = prs
	input.ActivitySummary.Issues = issues
	input.ActivitySummary.RepoSize = len(repoCounts)
	limit := min(len(repos), 8)
	input.TopRepositories = make([]struct {
		Repo          string `json:"repo"`
		ActivityCount int    `json:"activityCount"`
	}, 0, limit)
	for i := 0; i < limit; i++ {
		input.TopRepositories = append(input.TopRepositories, struct {
			Repo          string `json:"repo"`
			ActivityCount int    `json:"activityCount"`
		}{Repo: repos[i].repo, ActivityCount: repos[i].count})
	}
	return input
}

func (g OllamaJournalGenerator) runStage1(ctx context.Context, modelName string, tr domain.TimeRange, inputs []repoEvidence, req domain.GenerationRequest) ([]repoInterpretation, []domain.GenerationStageDiagnostics, error) {
	summaries := make([]repoInterpretation, 0, len(inputs))
	diags := make([]domain.GenerationStageDiagnostics, 0, len(inputs))
	total := len(inputs)
	for i := range inputs {
		input := inputs[i]
		if req.OnGenerationProgress != nil {
			req.OnGenerationProgress(domain.GenerationProgress{
				Stage:    "repo_summary",
				Label:    "Understanding each project...",
				Progress: domain.RepoSummaryProgressStart(i+1, total),
				Detail:   fmt.Sprintf("Summarizing repository %d of %d", i+1, total),
				Current:  i + 1,
				Total:    total,
			})
		}
		out, diag, err := g.runStage1Repo(ctx, modelName, tr, input, req)
		diags = append(diags, diag)
		if err != nil {
			return nil, diags, err
		}
		summaries = append(summaries, out)
	}
	if req.OnGenerationProgress != nil && total > 0 {
		req.OnGenerationProgress(domain.GenerationProgress{
			Stage:    "repo_summary",
			Label:    "Understanding each project...",
			Progress: domain.RepoSummaryProgressComplete(),
			Detail:   fmt.Sprintf("Finished %d repositories", total),
			Current:  total,
			Total:    total,
		})
	}
	sort.Slice(summaries, func(i, j int) bool {
		return summaries[i].Repo < summaries[j].Repo
	})
	sort.Slice(diags, func(i, j int) bool {
		return diags[i].Stage < diags[j].Stage
	})
	return summaries, diags, nil
}

func (g OllamaJournalGenerator) runStage1Repo(ctx context.Context, modelName string, tr domain.TimeRange, input repoEvidence, req domain.GenerationRequest) (repoInterpretation, domain.GenerationStageDiagnostics, error) {
	debug := req.Debug
	cacheKey := strings.Join([]string{
		input.Repo,
		tr.From.Format("2006-01-02"),
		tr.To.Format("2006-01-02"),
		modelName,
		filterVersion,
	}, "|")
	g.cacheMu.RLock()
	cached, ok := g.stage1[cacheKey]
	g.cacheMu.RUnlock()
	if ok {
		return cached, domain.GenerationStageDiagnostics{
			Stage:       "stage1:" + input.Repo,
			StartedAt:   time.Now().Format(time.RFC3339),
			DurationMs:  0,
			PromptChars: 0,
			FinalResult: "cache_hit",
		}, nil
	}
	systemPrompt := kathaSystemPrompt + "\n\nStage 1: summarize one repository from curated evidence only (commit messages, PR titles, issue titles). Be factual and concrete. No poetic language."
	repoJSON, _ := json.Marshal(input)
	userPrompt := fmt.Sprintf(
		"Date range (overall window): %s to %s\n\nRepository evidence (JSON):\n%s\n\nReturn JSON only:\n{\"repo\":\"%s\",\"plainEnglishSummary\":\"...\",\"themes\":[\"...\"],\"notableChanges\":[\"...\"],\"problemsSuggestedByActivity\":[\"...\"],\"frictionSignals\":[\"...\"],\"evidence\":[\"commit message 1\", \"commit message 2\"]}\nRules:\n- plainEnglishSummary must reference concrete items from commitMessages, prTitles, or issueTitles when any exist.\n- If commit messages are vague or very few, explicitly say evidence is limited.\n- Do not use phrases like: growth and progress, journey of learning, final stretch, diverse contributors, steady execution, adaptive problem solving, dominant thread, code fragments, event-level shifts, as I reflect.\n- notableChanges: max 5 strings, each traceable to evidence.\n- evidence: copy up to 8 exact strings from input commitMessages when possible.\n- frictionSignals: only when suggested by patterns (retries, fixes, refactors, parsing, setup) in the evidence.",
		tr.From.Format("2006-01-02"),
		tr.To.Format("2006-01-02"),
		truncatePrompt(string(repoJSON), stage1PromptMaxChars-512),
		strings.ReplaceAll(input.Repo, `"`, `'`),
	)
	stageName := "stage1:" + input.Repo
	evidenceInPrompt := len(input.CommitMessages)
	raw, diag, err := g.executeStage(ctx, modelName, stageName, systemPrompt, userPrompt, stage1PromptMaxChars, nil, ollamaStage1Timeout, 1, evidenceInPrompt, func(text string) error {
		parsed, parseErr := parseRepoInterpretation(text, debug)
		if parseErr != nil {
			return parseErr
		}
		if strings.TrimSpace(parsed.Repo) == "" || strings.TrimSpace(parsed.PlainEnglishSummary) == "" {
			return errors.New("missing required fields")
		}
		return nil
	})
	if err != nil {
		return repoInterpretation{}, diag, err
	}
	parsed, _ := parseRepoInterpretation(raw, debug)
	g.cacheMu.Lock()
	g.stage1[cacheKey] = parsed
	g.cacheMu.Unlock()
	return parsed, diag, nil
}

func (g OllamaJournalGenerator) runStage2(ctx context.Context, modelName string, tr domain.TimeRange, prepared preparedInput, interpretations []repoInterpretation, req domain.GenerationRequest) (crossRepoSynthesis, domain.GenerationStageDiagnostics, error) {
	debug := req.Debug
	if req.OnGenerationProgress != nil {
		req.OnGenerationProgress(domain.GenerationProgress{
			Stage:    "synthesis",
			Label:    "Finding themes across your work...",
			Progress: 56,
			Detail:   "",
		})
	}
	systemPrompt := kathaSystemPrompt + "\n\nStage 2: synthesize across repositories. Do not list—integrate patterns. Name specific repos."
	interpJSON, _ := json.Marshal(interpretations)
	activitySummaryJSON, _ := json.Marshal(prepared.ActivitySummary)
	userPrompt := fmt.Sprintf(
		"Synthesize these per-repo summaries.\nDate range: %s to %s\nTotals:\n%s\nInterpretations:\n%s\n\nReturn JSON only:\n{\"periodSummary\":\"...\",\"dominantThemes\":[\"...\"],\"topProjects\":[{\"repo\":\"...\",\"summary\":\"...\",\"whyItMatters\":\"...\",\"activityCount\":0,\"evidence\":[\"...\"]}],\"keyMoments\":[\"...\"],\"problemsSolved\":[\"...\"],\"frictionPoints\":[\"...\"],\"learnings\":[\"...\"],\"nextFocus\":[\"...\"]}\nRules:\n- periodSummary must reference concrete repo work, not generic date-range commentary.\n- Commits count as real engineering activity; do not complain about zero PRs/issues.\n- Synthesize, do not list. Mention specific repositories. Do not invent impact.\n- For each topProjects entry, evidence must be up to 3 short lines copied from that repo's interpretation evidence or commit messages (exact strings when possible).\n- Banned phrases: growth and progress, journey of growth, as I reflect, final stretch, steady execution, adaptive problem solving, dominant thread, event-level shifts, code fragments, diverse contributors, intersection of build and design.",
		tr.From.Format("2006-01-02"),
		tr.To.Format("2006-01-02"),
		truncatePrompt(string(activitySummaryJSON), stage2PromptMaxChars/4),
		truncatePrompt(string(interpJSON), stage2PromptMaxChars),
	)
	stageName := "stage2:synthesis"
	interpEvidence := 0
	for _, it := range interpretations {
		interpEvidence += len(it.Evidence)
	}
	raw, diag, err := g.executeStage(ctx, modelName, stageName, systemPrompt, userPrompt, stage2PromptMaxChars, nil, ollamaStage2Timeout, len(interpretations), interpEvidence, func(text string) error {
		parsed, parseErr := parseCrossRepoSynthesis(text, debug)
		if parseErr != nil {
			return parseErr
		}
		if strings.TrimSpace(parsed.PeriodSummary) == "" {
			return errors.New("missing period summary")
		}
		return nil
	})
	if err != nil {
		return crossRepoSynthesis{}, diag, err
	}
	parsed, _ := parseCrossRepoSynthesis(raw, debug)
	return parsed, diag, nil
}

func clampFinalStoryDraft(d *finalStoryDraft) {
	if len(d.TopProjects) > 3 {
		d.TopProjects = d.TopProjects[:3]
	}
	for i := range d.TopProjects {
		if len(d.TopProjects[i].EvidenceCommits) > 4 {
			d.TopProjects[i].EvidenceCommits = d.TopProjects[i].EvidenceCommits[:4]
		}
	}
	if len(d.KeyMoments) > 3 {
		d.KeyMoments = d.KeyMoments[:3]
	}
	if len(d.KeyMomentsEvidence) > 3 {
		d.KeyMomentsEvidence = d.KeyMomentsEvidence[:3]
	}
	if len(d.ProblemsSolved) > 3 {
		d.ProblemsSolved = d.ProblemsSolved[:3]
	}
	if len(d.ProblemsSolvedEvidence) > 3 {
		d.ProblemsSolvedEvidence = d.ProblemsSolvedEvidence[:3]
	}
	if len(d.FrictionPoints) > 3 {
		d.FrictionPoints = d.FrictionPoints[:3]
	}
	if len(d.FrictionEvidence) > 3 {
		d.FrictionEvidence = d.FrictionEvidence[:3]
	}
	if len(d.Learnings) > 3 {
		d.Learnings = d.Learnings[:3]
	}
	if len(d.LearningsEvidence) > 3 {
		d.LearningsEvidence = d.LearningsEvidence[:3]
	}
	if len(d.PerformanceReviewNotes) > 3 {
		d.PerformanceReviewNotes = d.PerformanceReviewNotes[:3]
	}
	if len(d.PerformanceEvidence) > 3 {
		d.PerformanceEvidence = d.PerformanceEvidence[:3]
	}
	if len(d.NextChapter) > 3 {
		d.NextChapter = d.NextChapter[:3]
	}
}

func (g OllamaJournalGenerator) repairStage3TitleJSON(ctx context.Context, modelName string, seed Stage3TitleSeed, currentTitle string, tone domain.ToneMode) (string, domain.GenerationStageDiagnostics, error) {
	seedBytes, _ := json.Marshal(seed)
	user := "The title is too generic. Create a better theme-based title using titleSeed:\n" + string(seedBytes)
	if strings.TrimSpace(currentTitle) != "" {
		user += "\nCurrent title (replace): " + strings.TrimSpace(currentTitle)
	}
	user += "\nReturn JSON only: {\"title\":\"...\"}"
	system := narrativeSystemPrompt(kathaSystemPrompt, "Return one JSON object with only the key title. No markdown or explanations.", tone)
	const reserve = 48
	maxUser := stage3TotalPromptMax - len(system) - reserve
	if maxUser < 320 {
		maxUser = 320
	}
	user = truncatePrompt(user, maxUser)
	start := time.Now()
	res, err := g.callOllama(ctx, modelName, system, user, any("0s"), 45*time.Second)
	diag := domain.GenerationStageDiagnostics{
		Stage:                    "stage3:title_repair",
		StartedAt:                start.Format(time.RFC3339),
		DurationMs:               time.Since(start).Milliseconds(),
		PromptChars:              len(system) + len(user),
		PromptCharsBeforeCompact: len(system) + len(user),
		PromptCharsAfterCompact:  len(system) + len(user),
		ResponseStatus:           res.status,
		FinalResult:              "success",
	}
	if err != nil {
		diag.FinalResult = "failed"
		genErr := classifyGenerationError(err)
		diag.ErrorType = genErr.Code
		diag.RawError = sanitizeRawError(genErr.Cause)
		return "", diag, err
	}
	obj, exErr := extractJSONObject(res.text)
	if exErr != nil {
		diag.FinalResult = "failed"
		diag.ErrorType = "json_parse_failed"
		diag.ParseError = sanitizeRawError(exErr)
		return "", diag, exErr
	}
	var m map[string]interface{}
	if err := json.Unmarshal([]byte(obj), &m); err != nil {
		fixed := repairLooseJSON(obj)
		if err2 := json.Unmarshal([]byte(fixed), &m); err2 != nil {
			diag.FinalResult = "failed"
			diag.ErrorType = "json_parse_failed"
			diag.ParseError = sanitizeRawError(err2)
			return "", diag, err2
		}
	}
	t := strings.TrimSpace(stringFromAny(m["title"]))
	if t == "" {
		diag.FinalResult = "failed"
		diag.ErrorType = "empty_response"
		return "", diag, errors.New("empty title in title repair response")
	}
	return t, diag, nil
}

func (g OllamaJournalGenerator) repairStage3StoryHookJSON(ctx context.Context, modelName string, seed StoryHookSeed, currentHook string, validationIssues string, contextJSON []byte, tone domain.ToneMode) (string, domain.GenerationStageDiagnostics, error) {
	pr := strings.TrimSpace(seed.PrimaryRepo)
	if pr == "" {
		return "", domain.GenerationStageDiagnostics{}, errors.New("no primary repo for storyHook repair")
	}
	refBytes := contextJSON
	if len(refBytes) > 2400 {
		refBytes = append([]byte(nil), contextJSON[:2400]...)
	}
	user := "storyHook failed validation.\nIssues:\n" + strings.TrimSpace(validationIssues) +
		"\n\nstoryHookSeed:\n" + seed.StoryHookSeedJSON() +
		fmt.Sprintf("\n\nConstraint: the first sentence MUST include the exact repository string %q and explicitly reference at least one theme from storyHookSeed.themes (exact wording not required).", pr) +
		"\n\nCurrent storyHook (replace entirely):\n" + strings.TrimSpace(currentHook) +
		"\n\nContext (distilled JSON, trimmed):\n" + string(refBytes) +
		"\n\nReturn JSON only: {\"storyHook\":\"...\"}"
	system := narrativeSystemPrompt(kathaSystemPrompt, "Return one JSON object with only the key storyHook. No markdown or explanations.", tone)
	const reserve = 48
	maxUser := stage3TotalPromptMax - len(system) - reserve
	if maxUser < 400 {
		maxUser = 400
	}
	user = truncatePrompt(user, maxUser)
	start := time.Now()
	res, err := g.callOllama(ctx, modelName, system, user, any("0s"), 60*time.Second)
	diag := domain.GenerationStageDiagnostics{
		Stage:                    "stage3:storyHook_repair",
		StartedAt:                start.Format(time.RFC3339),
		DurationMs:               time.Since(start).Milliseconds(),
		PromptChars:              len(system) + len(user),
		PromptCharsBeforeCompact: len(system) + len(user),
		PromptCharsAfterCompact:  len(system) + len(user),
		ResponseStatus:           res.status,
		FinalResult:              "success",
	}
	if err != nil {
		diag.FinalResult = "failed"
		genErr := classifyGenerationError(err)
		diag.ErrorType = genErr.Code
		diag.RawError = sanitizeRawError(genErr.Cause)
		return "", diag, err
	}
	obj, exErr := extractJSONObject(res.text)
	if exErr != nil {
		diag.FinalResult = "failed"
		diag.ErrorType = "json_parse_failed"
		diag.ParseError = sanitizeRawError(exErr)
		return "", diag, exErr
	}
	var m map[string]interface{}
	if err := json.Unmarshal([]byte(obj), &m); err != nil {
		fixed := repairLooseJSON(obj)
		if err2 := json.Unmarshal([]byte(fixed), &m); err2 != nil {
			diag.FinalResult = "failed"
			diag.ErrorType = "json_parse_failed"
			diag.ParseError = sanitizeRawError(err2)
			return "", diag, err2
		}
	}
	hook, _ := splitAnchoredField(m["storyHook"])
	hook = strings.TrimSpace(hook)
	if hook == "" {
		diag.FinalResult = "failed"
		diag.ErrorType = "empty_response"
		return "", diag, errors.New("empty storyHook in repair response")
	}
	return hook, diag, nil
}

func (g OllamaJournalGenerator) tryRepairStoryHookOnly(
	ctx context.Context,
	modelName string,
	draft *finalStoryDraft,
	hookSeed StoryHookSeed,
	prepared preparedInput,
	stage1 []repoInterpretation,
	stage2 crossRepoSynthesis,
	activityTotal int,
	knownRepos []string,
	hints StoryQualityHints,
	userBudget int,
	diag *domain.GenerationStageDiagnostics,
	reasons []string,
	tone domain.ToneMode,
) []string {
	if len(reasons) == 0 || !reasonsAreOnlyStoryHookReasons(reasons) || strings.TrimSpace(hookSeed.PrimaryRepo) == "" {
		return reasons
	}
	refMini, _, _, _, _ := compactStage3PayloadForBudget(prepared, stage1, stage2, min(1800, userBudget-1400))
	fixed, miniDiag, errHook := g.repairStage3StoryHookJSON(ctx, modelName, hookSeed, draft.StoryHook, strings.Join(reasons, "\n"), refMini, tone)
	diag.PromptChars += miniDiag.PromptChars
	diag.DurationMs += miniDiag.DurationMs
	if errHook == nil && strings.TrimSpace(fixed) != "" {
		diag.Retried = true
		diag.RetryCount++
		draft.StoryHook = strings.TrimSpace(fixed)
		clampFinalStoryDraft(draft)
		finalNarrativeSanitize(draft, stage2, prepared, knownRepos, hints)
		reasons = validateStoryQuality(*draft, activityTotal, knownRepos, hints)
	}
	if len(reasons) > 0 && reasonsAreOnlyStoryHookReasons(reasons) {
		if det := DeterministicStoryHookFromSeed(hookSeed); det != "" {
			draft.StoryHook = det
			clampFinalStoryDraft(draft)
			finalNarrativeSanitize(draft, stage2, prepared, knownRepos, hints)
			reasons = validateStoryQuality(*draft, activityTotal, knownRepos, hints)
		}
	}
	return reasons
}

func (g OllamaJournalGenerator) ensureStage3Title(ctx context.Context, modelName string, draft *finalStoryDraft, seed Stage3TitleSeed, stage3Diag *domain.GenerationStageDiagnostics, tone domain.ToneMode) error {
	t := strings.TrimSpace(draft.Title)
	low := strings.ToLower(t)
	needs := t == "" || isGenericTitle(low)
	if !needs {
		draft.Title = truncateRunes(t, 96)
		return nil
	}
	if seed.hasMaterial() {
		if det := DeterministicTitleFromSeed(seed); det != "" {
			draft.Title = truncateRunes(strings.TrimSpace(det), 96)
		}
	}
	low = strings.ToLower(strings.TrimSpace(draft.Title))
	if draft.Title != "" && !isGenericTitle(low) {
		return nil
	}
	if !seed.hasMaterial() {
		if strings.TrimSpace(draft.Title) == "" {
			return errors.New("title missing and no titleSeed to derive a concrete title")
		}
		return nil
	}
	title2, miniDiag, err := g.repairStage3TitleJSON(ctx, modelName, seed, draft.Title, tone)
	stage3Diag.PromptChars += miniDiag.PromptChars
	stage3Diag.DurationMs += miniDiag.DurationMs
	if err == nil && strings.TrimSpace(title2) != "" {
		stage3Diag.RetryCount++
		cand := strings.TrimSpace(title2)
		if !isGenericTitle(strings.ToLower(cand)) {
			draft.Title = truncateRunes(cand, 96)
			return nil
		}
	}
	if det := DeterministicTitleFromSeed(seed); det != "" {
		draft.Title = truncateRunes(strings.TrimSpace(det), 96)
		return nil
	}
	if strings.TrimSpace(draft.Title) == "" {
		return errors.New("could not produce a concrete title")
	}
	return nil
}

func (g OllamaJournalGenerator) runStage3(ctx context.Context, modelName string, tr domain.TimeRange, stage1 []repoInterpretation, stage2 crossRepoSynthesis, prepared preparedInput, req domain.GenerationRequest, knownRepos []string) (finalStoryDraft, domain.GenerationStageDiagnostics, string, []string, error) {
	debug := req.Debug
	if req.OnGenerationProgress != nil {
		req.OnGenerationProgress(domain.GenerationProgress{
			Stage:    "final_story",
			Label:    "Writing your Katha...",
			Progress: 72,
			Detail:   "",
		})
	}
	tone := domain.EffectiveTone(req.Tone)
	systemPrompt := narrativeSystemPrompt(kathaSystemPrompt, "Stage 3: One JSON object from titleSeed + distilled context only. Ground repo names in topRepositories.", tone)

	titleSeed := BuildStage3TitleSeed(stage2, prepared)
	openingSeed := BuildStage3OpeningSeed(stage2, prepared)
	hookSeed := BuildStoryHookSeed(prepared, stage2)
	hookBlock := FormatStoryHookPromptBlock(hookSeed)
	evidenceBlock := FormatStage3EvidenceConstraints(knownRepos, prepared, stage2)
	header := fmt.Sprintf(
		"Date %s–%s\ntitleSeed: %s\nopeningSignals: %s\n",
		tr.From.Format("2006-01-02"),
		tr.To.Format("2006-01-02"),
		titleSeed.TitleSeedJSON(),
		openingSeed,
	)
	if hookBlock != "" {
		header += hookBlock + "\n"
	}
	if strings.TrimSpace(evidenceBlock) != "" {
		header += evidenceBlock + "\n"
	}
	header += "context:\n"

	const reserve = 80
	userBudget := stage3TotalPromptMax - len(systemPrompt) - reserve
	if userBudget < 1200 {
		userBudget = 1200
	}
	schema := stage3SchemaCompact
	jsonBudget := userBudget - len(header) - len(schema) - 24
	if jsonBudget < 320 {
		jsonBudget = 320
	}
	jsonBytes, evCount, topRepoCount, jsonBefore, jsonAfter := compactStage3PayloadForBudget(prepared, stage1, stage2, jsonBudget)
	if jsonBefore > jsonAfter {
		log.Printf("katha ollama stage3:story prompt JSON compact: charsBefore=%d charsAfter=%d", jsonBefore, jsonAfter)
	}
	baseUserPrompt := header + string(jsonBytes) + "\n\n" + schema
	for attempt := 0; attempt < 12 && len(systemPrompt)+len(baseUserPrompt) > stage3TotalPromptMax; attempt++ {
		over := len(systemPrompt) + len(baseUserPrompt) - stage3TotalPromptMax + 64
		jsonBudget = max(240, jsonBudget-over/2)
		jsonBytes, evCount, topRepoCount, jsonBefore, jsonAfter = compactStage3PayloadForBudget(prepared, stage1, stage2, jsonBudget)
		if jsonBefore > jsonAfter {
			log.Printf("katha ollama stage3:story repack compact: charsBefore=%d charsAfter=%d attempt=%d", jsonBefore, jsonAfter, attempt)
		}
		baseUserPrompt = header + string(jsonBytes) + "\n\n" + schema
	}
	if len(baseUserPrompt) > userBudget {
		log.Printf("katha ollama stage3:story user prompt over budget: len=%d budget=%d (truncating)", len(baseUserPrompt), userBudget)
		baseUserPrompt = truncatePrompt(baseUserPrompt, userBudget)
	}
	for len(systemPrompt)+len(baseUserPrompt) > stage3TotalPromptMax {
		allow := stage3TotalPromptMax - len(systemPrompt) - 8
		if allow < 480 {
			allow = 480
		}
		next := truncatePrompt(baseUserPrompt, allow)
		if len(next) >= len(baseUserPrompt) {
			log.Printf("katha ollama stage3: combined prompt still over hard cap: total=%d cap=%d", len(systemPrompt)+len(baseUserPrompt), stage3TotalPromptMax)
			break
		}
		baseUserPrompt = next
	}
	combined := len(systemPrompt) + len(baseUserPrompt)
	log.Printf("katha ollama stage3:story combined prompt chars=%d (cap=%d)", combined, stage3TotalPromptMax)

	stageName := "stage3:story"
	keepAliveStage3 := any("0s")
	var stage3SchemaNormalized bool
	raw, diag, err := g.executeStage(ctx, modelName, stageName, systemPrompt, baseUserPrompt, userBudget, keepAliveStage3, ollamaStage3Timeout, topRepoCount, evCount, func(text string) error {
		_, norm, parseErr := parseFinalStory(text, debug)
		if parseErr != nil {
			return parseErr
		}
		stage3SchemaNormalized = norm
		return nil
	})
	diag.PromptChars += len(systemPrompt)
	diag.PromptCharsBeforeCompact += len(systemPrompt)
	diag.PromptCharsAfterCompact += len(systemPrompt)
	if err != nil {
		return finalStoryDraft{}, diag, "", nil, err
	}
	if debug {
		r := strings.TrimSpace(raw)
		const maxRawLog = 10000
		log.Printf("katha ollama stage3: raw_response chars=%d (before parse)", len(r))
		if len(r) > maxRawLog {
			log.Printf("katha ollama stage3: raw_response body (truncated)\n%s\n...[truncated]", r[:maxRawLog])
		} else if r != "" {
			log.Printf("katha ollama stage3: raw_response body\n%s", r)
		}
	}
	if stage3SchemaNormalized {
		diag.SchemaRecovery = "schema_normalization_needed"
	}
	hints := buildStoryQualityHints(prepared, knownRepos, stage2)
	parsed, _, err := parseFinalStory(raw, debug)
	if err != nil {
		return finalStoryDraft{}, diag, "", nil, err
	}
	activityTotal := prepared.ActivitySummary.Total
	if !storyBeatsComplete(&parsed) {
		parsed.Opening = patchOpeningIfThin(parsed.Opening, stage2, prepared, activityTotal)
	}
	patchThinProblemsSolvedFromCommits(&parsed, prepared, activityTotal, hints, len(knownRepos))
	RepairStoryBeatLongSentences(&parsed)
	clampFinalStoryDraft(&parsed)
	finalNarrativeSanitize(&parsed, stage2, prepared, knownRepos, hints)
	if err := g.ensureStage3Title(ctx, modelName, &parsed, titleSeed, &diag, tone); err != nil {
		return finalStoryDraft{}, diag, "failed", []string{err.Error()}, &GenerationError{
			Code:   "quality_check_failed",
			Reason: err.Error(),
			Cause:  err,
		}
	}
	reasons := validateStoryQuality(parsed, activityTotal, knownRepos, hints)
	reasons = g.tryRepairStoryHookOnly(ctx, modelName, &parsed, hookSeed, prepared, stage1, stage2, activityTotal, knownRepos, hints, userBudget, &diag, reasons, tone)
	if len(reasons) > 0 {
		refBytes, _, _, _, _ := compactStage3PayloadForBudget(prepared, stage1, stage2, min(2400, userBudget-1200))
		prevSnip := strings.TrimSpace(raw)
		if len(prevSnip) > 4500 {
			prevSnip = prevSnip[:4500] + "\n...[truncated previous JSON]"
		}
		repairUser := "The previous JSON failed quality validation.\n\n" +
			"Validation issues (repair these; keep valid fields unchanged):\n- " +
			strings.Join(reasons, "\n- ") +
			"\n\nRepair only the fields tied to those issues; keep all other fields semantically stable." +
			"\n\ntitleSeed: " + titleSeed.TitleSeedJSON() +
			"\n\nOpening seed:\n" + openingSeed +
			"\n\nstoryHookSeed: " + hookSeed.StoryHookSeedJSON() +
			fmt.Sprintf("\nstoryHookConstraint: first sentence of storyHook must include exact primary repository string %q and a theme from storyHookSeed.themes.", strings.TrimSpace(hookSeed.PrimaryRepo)) +
			"\n\nDistilled context (JSON):\n" + string(refBytes) +
			"\n\nPrevious JSON (return the FULL corrected single JSON object only, same flat schema, no markdown):\n" + prevSnip +
			"\n\n" + truncateRunes(strings.TrimSpace(FormatStage3EvidenceConstraints(knownRepos, prepared, stage2)), 520) +
			"\n\nRules: meet required counts from evidenceConstraints; arrays of strings only; storyHook names real repo or work area; storyExecution is concrete work only; storyReflection and storyMeaning must not recap earlier beats; each beat is one paragraph (no embedded blank lines), 2–3 sentences, sentences roughly 25–35 words (avoid >45 word chains); arrays capped at 3 items — extra detail in storyReflection/storyMeaning; no trailing commas; no text after the closing brace."
		repairSystem := narrativeSystemPrompt(kathaSystemPrompt, "Repair task: output one corrected JSON object only. Same schema as Stage 3 (see rules in previous user message).", tone)
		repairAllow := stage3TotalPromptMax - len(repairSystem) - reserve
		if repairAllow < 1200 {
			repairAllow = 1200
		}
		repairPrompt := truncatePrompt(repairUser, repairAllow)
		diag.Retried = true
		diag.RetryCount++
		retryStart := time.Now()
		res2, err2 := g.callOllama(ctx, modelName, repairSystem, repairPrompt, keepAliveStage3, ollamaStage3Timeout)
		diag.DurationMs += time.Since(retryStart).Milliseconds()
		diag.PromptChars += len(repairSystem) + len(repairPrompt)
		diag.ResponseStatus = res2.status
		if err2 != nil {
			return finalStoryDraft{}, diag, "", nil, classifyGenerationError(err2)
		}
		parsed2, normRepair, perr := parseFinalStory(res2.text, debug)
		if perr != nil {
			code := "json_parse_failed"
			if isStoryIncompleteError(perr) {
				code = "story_incomplete"
			}
			diag.ErrorType = code
			diag.ParseError = sanitizeRawError(perr)
			return finalStoryDraft{}, diag, "", nil, &GenerationError{Code: code, Reason: "Response format invalid.", Cause: perr}
		}
		if normRepair {
			diag.SchemaRecovery = "schema_normalization_needed"
		}
		if !storyBeatsComplete(&parsed2) {
			parsed2.Opening = patchOpeningIfThin(parsed2.Opening, stage2, prepared, activityTotal)
		}
		patchThinProblemsSolvedFromCommits(&parsed2, prepared, activityTotal, hints, len(knownRepos))
		RepairStoryBeatLongSentences(&parsed2)
		clampFinalStoryDraft(&parsed2)
		finalNarrativeSanitize(&parsed2, stage2, prepared, knownRepos, hints)
		if err := g.ensureStage3Title(ctx, modelName, &parsed2, titleSeed, &diag, tone); err != nil {
			return finalStoryDraft{}, diag, "failed", []string{err.Error()}, &GenerationError{
				Code:   "quality_check_failed",
				Reason: err.Error(),
				Cause:  err,
			}
		}
		reasons2 := validateStoryQuality(parsed2, activityTotal, knownRepos, hints)
		reasons2 = g.tryRepairStoryHookOnly(ctx, modelName, &parsed2, hookSeed, prepared, stage1, stage2, activityTotal, knownRepos, hints, userBudget, &diag, reasons2, tone)
		if len(reasons2) > 0 {
			if reasonsAreOnlyNarrativeEchoReasons(reasons2) {
				narrativeEchoFallback(&parsed2, stage2, prepared, knownRepos, hints)
				reasons3 := validateStoryQuality(parsed2, activityTotal, knownRepos, hints)
				if len(reasons3) == 0 {
					finalNarrativeSanitize(&parsed2, stage2, prepared, knownRepos, hints)
					diag.FinalResult = "success"
					return parsed2, diag, "passed_after_retry_echo_fallback", nil, nil
				}
				if reasonsAreOnlyNarrativeEchoReasons(reasons3) {
					parsed2.NarrativeSummary = ""
					finalNarrativeSanitize(&parsed2, stage2, prepared, knownRepos, hints)
					reasons4 := validateStoryQuality(parsed2, activityTotal, knownRepos, hints)
					if len(reasons4) == 0 {
						diag.FinalResult = "success"
						return parsed2, diag, "passed_after_retry_echo_fallback", nil, nil
					}
				}
			}
			msg := "quality checks still failing after retry: " + strings.Join(reasons2, "; ")
			annotated := prependValidationFailureContext(reasons2, prepared, knownRepos)
			diag.ErrorType = "quality_check_failed"
			diag.RawError = annotated[0] + " " + msg
			return finalStoryDraft{}, diag, "failed", annotated, &GenerationError{
				Code:   "quality_check_failed",
				Reason: "Output did not meet Katha's grounded-writing rules.",
				Cause:  errors.New(msg),
			}
		}
		finalNarrativeSanitize(&parsed2, stage2, prepared, knownRepos, hints)
		diag.FinalResult = "success"
		return parsed2, diag, "passed_after_retry", nil, nil
	}
	finalNarrativeSanitize(&parsed, stage2, prepared, knownRepos, hints)
	diag.FinalResult = "success"
	return parsed, diag, "passed", nil, nil
}

func (g OllamaJournalGenerator) executeStage(ctx context.Context, modelName string, stageName string, systemPrompt string, userPrompt string, maxChars int, keepAlive any, ollamaTimeout time.Duration, repoCount int, evidenceCount int, validate func(string) error) (string, domain.GenerationStageDiagnostics, error) {
	prompt := truncatePrompt(userPrompt, maxChars)
	if len(prompt) > maxChars {
		err := &GenerationError{Code: "prompt_too_large", Reason: "Prompt too large.", Cause: errors.New("prompt exceeds stage budget")}
		return "", domain.GenerationStageDiagnostics{Stage: stageName, StartedAt: time.Now().Format(time.RFC3339), PromptChars: len(prompt), ErrorType: err.Code, RawError: err.Cause.Error(), FinalResult: "failed"}, err
	}
	diag := domain.GenerationStageDiagnostics{
		Stage:                    stageName,
		StartedAt:                time.Now().Format(time.RFC3339),
		PromptChars:              len(prompt),
		PromptCharsBeforeCompact: len(userPrompt),
		PromptCharsAfterCompact:  len(prompt),
		FinalResult:              "failed",
		TimeoutMs:                int64(ollamaTimeout / time.Millisecond),
		RepoCount:                repoCount,
		EvidenceCount:            evidenceCount,
	}
	start := time.Now()
	result, err := g.callOllama(ctx, modelName, systemPrompt, prompt, keepAlive, ollamaTimeout)
	diag.DurationMs = time.Since(start).Milliseconds()
	diag.ResponseStatus = result.status
	if err != nil {
		genErr := classifyGenerationError(err)
		if isTransientError(genErr.Code) && diag.RetryCount < transientRetryLimit {
			diag.Retried = true
			diag.RetryCount++
			retryStart := time.Now()
			result, err = g.callOllama(ctx, modelName, systemPrompt, prompt, keepAlive, ollamaTimeout)
			diag.DurationMs += time.Since(retryStart).Milliseconds()
			diag.ResponseStatus = result.status
		}
		if err != nil {
			genErr = classifyGenerationError(err)
			diag.ErrorType = genErr.Code
			diag.RawError = sanitizeRawError(genErr.Cause)
			return "", diag, genErr
		}
	}
	if parseErr := validate(result.text); parseErr != nil {
		structural := isStoryIncompleteError(parseErr)
		if structural {
			diag.ErrorType = "story_incomplete"
		} else {
			diag.ErrorType = "json_parse_failed"
		}
		diag.ParseError = sanitizeRawError(parseErr)
		if diag.RetryCount < parseRetryLimit {
			diag.Retried = true
			diag.RetryCount++
			var retrySuffix string
			if structural {
				retrySuffix = "\n\nYour previous response was valid JSON but missing required story fields or empty sections. Return one complete JSON object: title, storyHook, storyExecution, storyReflection, storyMeaning, and at least one non-empty entry among topProjects, keyMoments, problemsSolved, frictionPoints, learnings, performanceReviewNotes, or nextChapter. JSON only. No markdown or prose outside the object."
			} else {
				retrySuffix = "\n\nYour previous response was invalid JSON. Return the same content as valid JSON only. No comments. No markdown. No explanations. No prose before or after the JSON object."
			}
			retryPrompt := prompt + retrySuffix
			retryStart := time.Now()
			retryResult, retryErr := g.callOllama(ctx, modelName, systemPrompt, truncatePrompt(retryPrompt, maxChars), keepAlive, ollamaTimeout)
			diag.DurationMs += time.Since(retryStart).Milliseconds()
			diag.ResponseStatus = retryResult.status
			if retryErr != nil {
				return "", diag, classifyGenerationError(retryErr)
			}
			if retryParseErr := validate(retryResult.text); retryParseErr != nil {
				diag.ParseError = sanitizeRawError(retryParseErr)
				retryCode := "json_parse_failed"
				if isStoryIncompleteError(retryParseErr) {
					retryCode = "story_incomplete"
				}
				return "", diag, &GenerationError{Code: retryCode, Reason: "Response format invalid.", Cause: retryParseErr}
			}
			diag.FinalResult = "success"
			return retryResult.text, diag, nil
		}
		failCode := "json_parse_failed"
		if structural {
			failCode = "story_incomplete"
		}
		return "", diag, &GenerationError{Code: failCode, Reason: "Response format invalid.", Cause: parseErr}
	}
	diag.FinalResult = "success"
	return result.text, diag, nil
}

func (g OllamaJournalGenerator) callOllama(ctx context.Context, modelName string, systemPrompt string, userPrompt string, keepAlive any, requestTimeout time.Duration) (stageResult, error) {
	callCtx, cancel := context.WithTimeout(ctx, requestTimeout)
	defer cancel()
	payload := map[string]any{
		"model":  modelName,
		"stream": false,
		"system": systemPrompt,
		"prompt": userPrompt,
	}
	if keepAlive != nil {
		payload["keep_alive"] = keepAlive
	}
	body, _ := json.Marshal(payload)
	req, err := http.NewRequestWithContext(callCtx, http.MethodPost, ollamaGenerateEndpoint, bytes.NewReader(body))
	if err != nil {
		return stageResult{}, err
	}
	req.Header.Set("Content-Type", "application/json")
	started := time.Now()
	res, err := g.httpClient.Do(req)
	if err != nil {
		return stageResult{}, err
	}
	defer res.Body.Close()
	if res.StatusCode < 200 || res.StatusCode > 299 {
		responseBody, _ := io.ReadAll(io.LimitReader(res.Body, 2048))
		return stageResult{status: res.StatusCode, duration: time.Since(started)}, fmt.Errorf("ollama generate status %d: %s", res.StatusCode, strings.TrimSpace(string(responseBody)))
	}
	var parsed ollamaGenerateResponse
	if err := json.NewDecoder(res.Body).Decode(&parsed); err != nil {
		return stageResult{status: res.StatusCode, duration: time.Since(started)}, err
	}
	if strings.TrimSpace(parsed.Response) == "" {
		return stageResult{status: res.StatusCode, duration: time.Since(started)}, errors.New("ollama returned an empty response")
	}
	return stageResult{text: parsed.Response, status: res.StatusCode, duration: time.Since(started)}, nil
}

// UnloadJournalModel releases the Ollama model from memory (best-effort).
func (g OllamaJournalGenerator) UnloadJournalModel(ctx context.Context, modelName string) (bool, string, error) {
	return g.unloadModel(ctx, modelName)
}

func (g OllamaJournalGenerator) unloadModel(ctx context.Context, modelName string) (bool, string, error) {
	client := &http.Client{Timeout: 3 * time.Second}
	payload := map[string]any{
		"model":      modelName,
		"prompt":     "",
		"keep_alive": 0,
		"stream":     false,
	}
	body, _ := json.Marshal(payload)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, ollamaGenerateEndpoint, bytes.NewReader(body))
	if err != nil {
		return true, "failure", err
	}
	req.Header.Set("Content-Type", "application/json")
	res, err := client.Do(req)
	if err != nil {
		return true, "failure", err
	}
	defer res.Body.Close()
	if res.StatusCode < 200 || res.StatusCode > 299 {
		b, _ := io.ReadAll(io.LimitReader(res.Body, 512))
		return true, "failure", fmt.Errorf("unload status %d: %s", res.StatusCode, strings.TrimSpace(string(b)))
	}
	return true, "success", nil
}

func parseModelOutput(raw string, debug bool) (finalStoryDraft, bool, error) {
	jsonBlock, err := extractJSONObject(raw)
	if err != nil {
		logStoryParseFailure(debug, raw, "", err)
		return finalStoryDraft{}, false, err
	}
	var m map[string]interface{}
	if err := json.Unmarshal([]byte(jsonBlock), &m); err != nil {
		fixed := repairLooseJSON(jsonBlock)
		if err2 := json.Unmarshal([]byte(fixed), &m); err2 != nil {
			logStoryParseFailure(debug, raw, jsonBlock, err)
			return finalStoryDraft{}, false, err2
		}
		jsonBlock = fixed
	}
	out := finalStoryDraftFromMap(m)
	normalized := normalizeStage3FinalDraft(&out)
	if err := validateStage3AfterNormalize(&out); err != nil {
		logStoryParseFailure(debug, raw, jsonBlock, err)
		return finalStoryDraft{}, normalized, err
	}
	return out, normalized, nil
}

func parseRepoInterpretation(raw string, debug bool) (repoInterpretation, error) {
	trimmed, err := extractJSONObject(raw)
	if err != nil {
		logStageParseFailure("stage1", debug, raw, "", err)
		return repoInterpretation{}, err
	}
	var m map[string]interface{}
	if err := json.Unmarshal([]byte(trimmed), &m); err != nil {
		logStageParseFailure("stage1", debug, raw, trimmed, err)
		return repoInterpretation{}, err
	}
	out := repoInterpretationFromMap(m)
	if strings.TrimSpace(out.Repo) == "" || strings.TrimSpace(out.PlainEnglishSummary) == "" {
		err := errors.New("missing required fields in stage1 JSON")
		logStageParseFailure("stage1", debug, raw, trimmed, err)
		return repoInterpretation{}, err
	}
	return out, nil
}

func parseCrossRepoSynthesis(raw string, debug bool) (crossRepoSynthesis, error) {
	trimmed, err := extractJSONObject(raw)
	if err != nil {
		logStageParseFailure("stage2", debug, raw, "", err)
		return crossRepoSynthesis{}, err
	}
	var m map[string]interface{}
	if err := json.Unmarshal([]byte(trimmed), &m); err != nil {
		logStageParseFailure("stage2", debug, raw, trimmed, err)
		return crossRepoSynthesis{}, err
	}
	out := crossRepoSynthesisFromMap(m)
	if strings.TrimSpace(out.PeriodSummary) == "" {
		err := errors.New("missing required fields in stage2 JSON")
		logStageParseFailure("stage2", debug, raw, trimmed, err)
		return crossRepoSynthesis{}, err
	}
	return out, nil
}

func parseFinalStory(raw string, debug bool) (finalStoryDraft, bool, error) {
	return parseModelOutput(raw, debug)
}

func extractJSONObject(raw string) (string, error) {
	trimmed := strings.TrimSpace(raw)
	trimmed = strings.TrimPrefix(trimmed, "```json")
	trimmed = strings.TrimPrefix(trimmed, "```")
	trimmed = strings.TrimSuffix(trimmed, "```")
	trimmed = strings.TrimSpace(trimmed)
	start := strings.Index(trimmed, "{")
	end := strings.LastIndex(trimmed, "}")
	if start < 0 || end < 0 || end <= start {
		return "", errors.New("no valid JSON object found in model response")
	}
	return trimmed[start : end+1], nil
}

func alignEvidenceRows(texts []string, ev [][]string) [][]string {
	out := make([][]string, len(texts))
	for i := range texts {
		if i < len(ev) && len(ev[i]) > 0 {
			out[i] = trimList(ev[i])
		}
	}
	return out
}

func buildTopProjects(stats map[string]int, weeklyThemes []string) []domain.TopProject {
	if len(stats) == 0 {
		return nil
	}
	type rp struct {
		repo string
		n    int
	}
	ordered := make([]rp, 0, len(stats))
	for repo, n := range stats {
		repo = strings.TrimSpace(repo)
		if repo == "" || n <= 0 {
			continue
		}
		ordered = append(ordered, rp{repo: repo, n: n})
	}
	sort.Slice(ordered, func(i, j int) bool {
		if ordered[i].n != ordered[j].n {
			return ordered[i].n > ordered[j].n
		}
		return ordered[i].repo < ordered[j].repo
	})
	limit := min(len(ordered), 5)
	themes := trimList(weeklyThemes)
	if len(themes) > 3 {
		themes = themes[:3]
	}
	out := make([]domain.TopProject, 0, limit)
	for i := 0; i < limit; i++ {
		p := ordered[i]
		summary := fmt.Sprintf("%d activities in this repository during the range.", p.n)
		out = append(out, domain.TopProject{
			Repo:            p.repo,
			Summary:         summary,
			WhatHappened:    summary,
			WhyItMattered:   "",
			EvidenceCommits: nil,
			ActivityCount:   p.n,
			Themes:          themes,
		})
	}
	return out
}

func toKathaFromModel(model finalStoryDraft, rangeActivity domain.RangeActivity, weekly domain.WeeklyActivity, prepared preparedInput, modelName string, tone domain.ToneMode) domain.Katha {
	topProjects := make([]domain.TopProject, 0, len(model.TopProjects))
	for _, item := range model.TopProjects {
		if strings.TrimSpace(item.Repo) == "" {
			continue
		}
		su := strings.TrimSpace(item.Summary)
		why := strings.TrimSpace(item.WhyItMatters)
		topProjects = append(topProjects, domain.TopProject{
			Repo:            strings.TrimSpace(item.Repo),
			Summary:         firstNonEmpty(why, su),
			WhatHappened:    su,
			WhyItMattered:   why,
			EvidenceCommits: trimList(item.EvidenceCommits),
			ActivityCount:   item.ActivityCount,
			Themes:          trimList(item.Themes),
		})
	}
	if len(topProjects) == 0 {
		topProjects = buildTopProjects(rangeActivity.WorkstreamStats, weekly.Themes)
	}

	evidence := make([]domain.EvidenceItem, 0)

	raw := make([]string, 0, len(prepared.Activities))
	timeline := make([]domain.Timeline, 0, len(prepared.Activities))
	for _, item := range prepared.Activities {
		label := fmt.Sprintf("[%s] %s", item.Type, item.Title)
		raw = append(raw, label)
		occurredAt, err := time.Parse(time.RFC3339, item.Timestamp)
		if err != nil {
			occurredAt = time.Now()
		}
		timeline = append(timeline, domain.Timeline{
			Label: item.Title,
			At:    occurredAt,
			Kind:  item.Type,
		})
	}
	sort.Slice(timeline, func(i, j int) bool {
		return timeline[i].At.Before(timeline[j].At)
	})

	km := trimList(model.KeyMoments)
	kme := alignEvidenceRows(km, model.KeyMomentsEvidence)
	ps := trimList(model.ProblemsSolved)
	pse := alignEvidenceRows(ps, model.ProblemsSolvedEvidence)
	fp := trimList(model.FrictionPoints)
	fe := alignEvidenceRows(fp, model.FrictionEvidence)
	lr := trimList(model.Learnings)
	le := alignEvidenceRows(lr, model.LearningsEvidence)
	pr := trimList(model.PerformanceReviewNotes)
	pe := alignEvidenceRows(pr, model.PerformanceEvidence)

	nextItems := trimList(model.NextChapter)
	if len(nextItems) > 6 {
		nextItems = nextItems[:6]
	}

	openingEv := trimList(model.OpeningEvidence)
	workstreams := trimList(append([]string{}, weekly.Themes...))
	if len(workstreams) == 0 {
		workstreams = trimList(append([]string{}, model.Themes...))
	}

	summaryOut := firstNonEmpty(strings.TrimSpace(model.Subtitle), strings.TrimSpace(model.Summary))
	narrativeSummaryOut := strings.TrimSpace(model.NarrativeSummary)
	if storyBeatsComplete(&model) {
		narrativeSummaryOut = ""
	}
	return domain.Katha{
		ID:                     fmt.Sprintf("katha-%d", time.Now().UnixNano()),
		CreatedAt:              time.Now(),
		Range:                  rangeActivity.Range,
		Title:                  strings.TrimSpace(model.Title),
		Summary:                summaryOut,
		NarrativeSummary:       narrativeSummaryOut,
		StoryHook:              strings.TrimSpace(model.StoryHook),
		StoryExecution:         strings.TrimSpace(model.StoryExecution),
		StoryReflection:        strings.TrimSpace(model.StoryReflection),
		StoryMeaning:           strings.TrimSpace(model.StoryMeaning),
		Opening:                strings.TrimSpace(model.Opening),
		OpeningEvidence:        openingEv,
		TopProjects:            topProjects,
		Workstreams:            workstreams,
		KeyMoments:             km,
		KeyMomentsEvidence:     kme,
		ProblemsSolved:         ps,
		ProblemsSolvedEvidence: pse,
		FrictionPoints:         fp,
		FrictionEvidence:       fe,
		Learnings:              lr,
		LearningsEvidence:      le,
		Evidence:               evidence,
		PerformanceReviewNotes: pr,
		PerformanceEvidence:    pe,
		NextChapter:            nextItems,
		Themes:                 trimList(model.Themes),
		Narrative:              strings.TrimSpace(model.Opening),
		Raw:                    raw,
		Timeline:               timeline,
		Generation: domain.GenerationInfo{
			Provider:  "ollama",
			ModelName: modelName,
			Tone:      string(tone),
		},
	}
}

func buildRepoStageInputs(input preparedInput) []repoStageInput {
	repoMap := map[string]repoStageInput{}
	for _, activity := range input.Activities {
		current := repoMap[activity.Repo]
		current.Repo = activity.Repo
		current.ActivitySize++
		switch activity.Type {
		case string(domain.ActivityCommit):
			current.CommitCount++
			clean := normalizeCommitMessage(activity.Title)
			if clean != "" && len(current.Commits) < stage1CommitLimit {
				current.Commits = append(current.Commits, clean)
			}
		case string(domain.ActivityPR):
			current.PRCount++
			if title := strings.TrimSpace(activity.Title); title != "" {
				current.PRTitles = append(current.PRTitles, title)
			}
		case string(domain.ActivityIssue):
			current.IssueCount++
			if title := strings.TrimSpace(activity.Title); title != "" {
				current.IssueTitles = append(current.IssueTitles, title)
			}
		}
		repoMap[activity.Repo] = current
	}
	out := make([]repoStageInput, 0, len(repoMap))
	for _, item := range repoMap {
		if item.ActivitySize == 0 {
			continue
		}
		out = append(out, item)
	}
	sort.Slice(out, func(i, j int) bool {
		return out[i].Repo < out[j].Repo
	})
	return out
}

func normalizeCommitMessage(message string) string {
	trimmed := strings.TrimSpace(message)
	if trimmed == "" {
		return ""
	}
	lower := strings.ToLower(trimmed)
	if lower == "fix" || lower == "wip" || lower == "update" {
		return ""
	}
	if lower == "chore" {
		return ""
	}
	if strings.HasPrefix(lower, "merge ") || strings.HasPrefix(lower, "merge pull request") {
		return ""
	}
	trivial := []string{
		"update",
		"fix typo",
		"typo",
		"minor fix",
		"wip",
	}
	for _, token := range trivial {
		if lower == token || strings.HasPrefix(lower, token+":") {
			return ""
		}
	}
	if conventionalCommitPrefix.MatchString(lower) {
		if strings.HasPrefix(lower, "chore") && (strings.Contains(lower, "(deps)") || strings.Contains(lower, "deps:") ||
			strings.Contains(lower, "dependabot") || bumpVersionNoise.MatchString(lower)) {
			return ""
		}
		return trimmed
	}
	if strings.Contains(lower, "dependabot") {
		return ""
	}
	if bumpVersionNoise.MatchString(lower) {
		return ""
	}
	if strings.HasPrefix(lower, "bump") {
		return ""
	}
	if strings.Contains(lower, "(deps)") || strings.Contains(lower, "deps:") {
		return ""
	}
	if len(trimmed) < 8 {
		return ""
	}
	return trimmed
}

func truncatePrompt(text string, maxChars int) string {
	if maxChars <= 0 || len(text) <= maxChars {
		return text
	}
	if maxChars < 64 {
		return text[:maxChars]
	}
	return text[:maxChars-32] + "\n...[truncated]"
}

func classifyGenerationError(err error) *GenerationError {
	var genErr *GenerationError
	if errors.As(err, &genErr) {
		return &GenerationError{
			Code:   genErr.Code,
			Reason: genErr.Reason,
			Cause:  genErr.Cause,
		}
	}
	if isStoryIncompleteError(err) {
		return &GenerationError{
			Code:   "story_incomplete",
			Reason: "Story JSON was valid but incomplete after normalization.",
			Cause:  err,
		}
	}
	msg := strings.ToLower(err.Error())
	code := "unknown"
	switch {
	case strings.Contains(msg, "connection refused"):
		code = "not_running"
	case strings.Contains(msg, "model") && strings.Contains(msg, "not found"):
		code = "model_missing"
	case strings.Contains(msg, "timeout"), strings.Contains(msg, "deadline exceeded"):
		code = "timeout"
	case strings.Contains(msg, "status 413"), strings.Contains(msg, "too large"), strings.Contains(msg, "context length"):
		code = "prompt_too_large"
	case strings.Contains(msg, "parse"), strings.Contains(msg, "json"):
		code = "json_parse_failed"
	case strings.Contains(msg, "empty response"):
		code = "empty_response"
	case strings.Contains(msg, "status"):
		code = "http_error"
	default:
		var netErr net.Error
		if errors.As(err, &netErr) && netErr.Timeout() {
			code = "timeout"
		}
	}
	return &GenerationError{
		Code:   code,
		Reason: code,
		Cause:  err,
	}
}

func isTransientError(code string) bool {
	return code == "timeout" || code == "http_error" || code == "not_running"
}

func sanitizeRawError(err error) string {
	if err == nil {
		return ""
	}
	msg := err.Error()
	if len(msg) > 800 {
		msg = msg[:800]
	}
	return msg
}

func stage1DiagTotalPrompt(diags []domain.GenerationStageDiagnostics) int {
	total := 0
	for _, item := range diags {
		total += item.PromptChars
	}
	return total
}

func stage1RetryCount(diags []domain.GenerationStageDiagnostics) int {
	total := 0
	for _, item := range diags {
		total += item.RetryCount
	}
	return total
}

func stage1HasRetry(diags []domain.GenerationStageDiagnostics) bool {
	for _, item := range diags {
		if item.Retried {
			return true
		}
	}
	return false
}

func trimList(items []string) []string {
	out := make([]string, 0, len(items))
	for _, item := range items {
		trimmed := strings.TrimSpace(item)
		if trimmed == "" {
			continue
		}
		out = append(out, trimmed)
	}
	return out
}
