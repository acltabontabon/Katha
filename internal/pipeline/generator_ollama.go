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
	stage3TotalPromptMax = 9900
	ollamaStage1Timeout  = 90 * time.Second
	ollamaStage2Timeout  = 120 * time.Second
	ollamaStage3Timeout  = 180 * time.Second
	transientRetryLimit  = 1
	parseRetryLimit      = 1
	filterVersion        = "v3"
)

const kathaSystemPrompt = `You are Katha, a local engineering journal writer.
Katha means: your work, told as a story.
You transform GitHub activity into a grounded engineering journal.
Use only the provided evidence.
Do not invent impact.
Do not use corporate filler.
Return valid JSON only.`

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
	out := toKathaFromModel(story, rangeActivity, weekly, prepared, modelName)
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
	Summary                string            `json:"summary,omitempty"`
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
	if len(d.KeyMoments) > 5 {
		d.KeyMoments = d.KeyMoments[:5]
	}
	if len(d.KeyMomentsEvidence) > 5 {
		d.KeyMomentsEvidence = d.KeyMomentsEvidence[:5]
	}
	if len(d.ProblemsSolved) > 5 {
		d.ProblemsSolved = d.ProblemsSolved[:5]
	}
	if len(d.ProblemsSolvedEvidence) > 5 {
		d.ProblemsSolvedEvidence = d.ProblemsSolvedEvidence[:5]
	}
	if len(d.FrictionPoints) > 5 {
		d.FrictionPoints = d.FrictionPoints[:5]
	}
	if len(d.FrictionEvidence) > 5 {
		d.FrictionEvidence = d.FrictionEvidence[:5]
	}
	if len(d.Learnings) > 5 {
		d.Learnings = d.Learnings[:5]
	}
	if len(d.LearningsEvidence) > 5 {
		d.LearningsEvidence = d.LearningsEvidence[:5]
	}
	if len(d.PerformanceReviewNotes) > 5 {
		d.PerformanceReviewNotes = d.PerformanceReviewNotes[:5]
	}
	if len(d.PerformanceEvidence) > 5 {
		d.PerformanceEvidence = d.PerformanceEvidence[:5]
	}
	if len(d.NextChapter) > 5 {
		d.NextChapter = d.NextChapter[:5]
	}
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
	systemPrompt := kathaSystemPrompt + "\n\nStage 3: Write the final Katha journal as a single JSON object. Stages 1–2 already analyzed the activity; you only turn the distilled JSON into narrative fields. Ground every repository name in topRepositories from that JSON—do not invent repos, products, or outcomes."

	schema := `Return JSON only. No markdown. No prose before or after JSON. No trailing comments. No inline explanations. Do not put raw newlines inside string values (use spaces). All arrays must contain strings only.

Shape:
{"title":"string","subtitle":"string","opening":"string","topProjects":["owner/repo — short grounded summary", "..."],"keyMoments":["one full sentence each", "..."],"problemsSolved":["...", "..."],"frictionPoints":["..."],"learnings":["...", "..."],"performanceReviewNotes":["...", "..."],"nextChapter":["...", "..."],"themes":["..."]}

Opening: at least 2 natural sentences. Use the opening scaffold below as structure only (top repo, two work themes, date span, concrete outcome)—rewrite in natural language; do not copy it verbatim if it reads stiff.

When activityCounts.total in the distilled JSON is 8 or more:
- topProjects: 2–3 strings; each must begin with a repo name from topRepositories.
- keyMoments: 3–5 strings; problemsSolved: at least 2; learnings: at least 2; performanceReviewNotes: at least 2; nextChapter: at least 2 (each one full sentence, roughly 12+ words).
- frictionPoints: optional; max 5 sentences if present.

Banned phrases: growth and progress, journey of growth, as I reflect, final stretch, steady execution, adaptive problem solving, dominant thread, event-level shifts, code fragments, diverse contributors, intersection of build and design.`

	openingScaffold := BuildStage3OpeningScaffold(stage2, prepared)
	header := fmt.Sprintf(
		"Write the final engineering journal.\nDate range: %s to %s\n\n%s\n\nDistilled context (JSON — only source of repo names, themes, counts, and evidence lines):\n",
		tr.From.Format("2006-01-02"),
		tr.To.Format("2006-01-02"),
		openingScaffold,
	)

	const reserve = 56
	userBudget := stage3TotalPromptMax - len(systemPrompt) - reserve
	if userBudget < 1400 {
		userBudget = 1400
	}
	jsonBudget := userBudget - len(header) - len(schema) - 32
	if jsonBudget < 400 {
		jsonBudget = 400
	}
	jsonBytes, evCount, topRepoCount, jsonBefore, jsonAfter := compactStage3PayloadForBudget(prepared, stage1, stage2, jsonBudget)
	if jsonBefore > jsonAfter {
		log.Printf("katha ollama stage3:story prompt JSON compact: charsBefore=%d charsAfter=%d", jsonBefore, jsonAfter)
	}
	baseUserPrompt := header + string(jsonBytes) + "\n\n" + schema
	if len(baseUserPrompt) > userBudget {
		log.Printf("katha ollama stage3:story user prompt over budget: len=%d budget=%d (truncating)", len(baseUserPrompt), userBudget)
		baseUserPrompt = truncatePrompt(baseUserPrompt, userBudget)
	}
	for len(systemPrompt)+len(baseUserPrompt) > stage3TotalPromptMax {
		allow := stage3TotalPromptMax - len(systemPrompt) - 8
		if allow < 600 {
			allow = 600
		}
		next := truncatePrompt(baseUserPrompt, allow)
		if len(next) >= len(baseUserPrompt) {
			log.Printf("katha ollama stage3: combined prompt still over hard cap: total=%d cap=%d", len(systemPrompt)+len(baseUserPrompt), stage3TotalPromptMax)
			break
		}
		baseUserPrompt = next
	}

	stageName := "stage3:story"
	keepAliveStage3 := any("0s")
	raw, diag, err := g.executeStage(ctx, modelName, stageName, systemPrompt, baseUserPrompt, userBudget, keepAliveStage3, ollamaStage3Timeout, topRepoCount, evCount, func(text string) error {
		parsed, parseErr := parseFinalStory(text, debug)
		if parseErr != nil {
			return parseErr
		}
		if strings.TrimSpace(parsed.Title) == "" || strings.TrimSpace(parsed.Opening) == "" {
			return errors.New("missing required fields")
		}
		if strings.TrimSpace(parsed.Subtitle) == "" && strings.TrimSpace(parsed.Summary) == "" {
			return errors.New("missing subtitle or summary")
		}
		return nil
	})
	diag.PromptChars += len(systemPrompt)
	diag.PromptCharsBeforeCompact += len(systemPrompt)
	diag.PromptCharsAfterCompact += len(systemPrompt)
	if err != nil {
		return finalStoryDraft{}, diag, "", nil, err
	}
	hints := StoryQualityHints{PeriodSummary: stage2.PeriodSummary, Themes: stage2.DominantThemes}
	parsed, _ := parseFinalStory(raw, debug)
	parsed.Opening = patchOpeningIfThin(parsed.Opening, stage2, prepared)
	clampFinalStoryDraft(&parsed)
	activityTotal := prepared.ActivitySummary.Total
	reasons := validateStoryQuality(parsed, activityTotal, knownRepos, hints)
	if len(reasons) > 0 {
		refBytes, _, _, _, _ := compactStage3PayloadForBudget(prepared, stage1, stage2, min(2400, userBudget-1200))
		prevSnip := strings.TrimSpace(raw)
		if len(prevSnip) > 4500 {
			prevSnip = prevSnip[:4500] + "\n...[truncated previous JSON]"
		}
		repairUser := "You already produced JSON for Katha, but it failed validation.\n\n" +
			"Validation issues (repair these; keep valid fields unchanged):\n- " +
			strings.Join(reasons, "\n- ") +
			"\n\nDistilled context (JSON):\n" + string(refBytes) +
			"\n\nPrevious JSON (return the FULL corrected single JSON object only, same flat schema, no markdown):\n" + prevSnip +
			"\n\nRules: meet required counts; arrays of strings only; opening at least 2 sentences grounded in the distilled JSON; no trailing commas; no text after the closing brace."
		repairSystem := kathaSystemPrompt + "\n\nRepair task: output one corrected JSON object only. Merge fixes into the previous JSON; keep the same flat string-array schema."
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
		p2, perr := parseFinalStory(res2.text, debug)
		var parseErr error
		if perr != nil {
			parseErr = perr
		} else if strings.TrimSpace(p2.Title) == "" || strings.TrimSpace(p2.Opening) == "" {
			parseErr = errors.New("missing required fields")
		} else if strings.TrimSpace(p2.Subtitle) == "" && strings.TrimSpace(p2.Summary) == "" {
			parseErr = errors.New("missing subtitle or summary")
		}
		if parseErr != nil {
			diag.ErrorType = "json_parse_failed"
			diag.ParseError = sanitizeRawError(parseErr)
			return finalStoryDraft{}, diag, "", nil, &GenerationError{Code: "json_parse_failed", Reason: "Response format invalid.", Cause: parseErr}
		}
		parsed2, _ := parseFinalStory(res2.text, debug)
		parsed2.Opening = patchOpeningIfThin(parsed2.Opening, stage2, prepared)
		clampFinalStoryDraft(&parsed2)
		if reasons2 := validateStoryQuality(parsed2, activityTotal, knownRepos, hints); len(reasons2) > 0 {
			msg := "quality checks still failing after retry: " + strings.Join(reasons2, "; ")
			diag.ErrorType = "quality_check_failed"
			diag.RawError = msg
			return finalStoryDraft{}, diag, "failed", reasons2, &GenerationError{
				Code:   "quality_check_failed",
				Reason: "Output did not meet Katha's grounded-writing rules.",
				Cause:  errors.New(msg),
			}
		}
		diag.FinalResult = "success"
		return parsed2, diag, "passed_after_retry", nil, nil
	}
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
		diag.ErrorType = "json_parse_failed"
		diag.ParseError = sanitizeRawError(parseErr)
		if diag.RetryCount < parseRetryLimit {
			diag.Retried = true
			diag.RetryCount++
			retryPrompt := prompt + "\n\nYour previous response was invalid JSON. Return only corrected valid JSON for the same schema. No markdown. No prose before or after the JSON object."
			retryStart := time.Now()
			retryResult, retryErr := g.callOllama(ctx, modelName, systemPrompt, truncatePrompt(retryPrompt, maxChars), keepAlive, ollamaTimeout)
			diag.DurationMs += time.Since(retryStart).Milliseconds()
			diag.ResponseStatus = retryResult.status
			if retryErr != nil {
				return "", diag, classifyGenerationError(retryErr)
			}
			if retryParseErr := validate(retryResult.text); retryParseErr != nil {
				diag.ParseError = sanitizeRawError(retryParseErr)
				return "", diag, &GenerationError{Code: "json_parse_failed", Reason: "Response format invalid.", Cause: retryParseErr}
			}
			diag.FinalResult = "success"
			return retryResult.text, diag, nil
		}
		return "", diag, &GenerationError{Code: "json_parse_failed", Reason: "Response format invalid.", Cause: parseErr}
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

func parseModelOutput(raw string, debug bool) (finalStoryDraft, error) {
	jsonBlock, err := extractJSONObject(raw)
	if err != nil {
		logStoryParseFailure(debug, raw, "", err)
		return finalStoryDraft{}, err
	}
	var m map[string]interface{}
	if err := json.Unmarshal([]byte(jsonBlock), &m); err != nil {
		fixed := repairLooseJSON(jsonBlock)
		if err2 := json.Unmarshal([]byte(fixed), &m); err2 != nil {
			logStoryParseFailure(debug, raw, jsonBlock, err)
			return finalStoryDraft{}, err2
		}
		jsonBlock = fixed
	}
	out := finalStoryDraftFromMap(m)
	if strings.TrimSpace(out.Title) == "" || strings.TrimSpace(out.Opening) == "" {
		err := errors.New("missing required fields in model JSON")
		logStoryParseFailure(debug, raw, jsonBlock, err)
		return finalStoryDraft{}, err
	}
	if strings.TrimSpace(out.Subtitle) == "" && strings.TrimSpace(out.Summary) == "" {
		err := errors.New("missing subtitle or summary in model JSON")
		logStoryParseFailure(debug, raw, jsonBlock, err)
		return finalStoryDraft{}, err
	}
	return out, nil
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

func parseFinalStory(raw string, debug bool) (finalStoryDraft, error) {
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

func toKathaFromModel(model finalStoryDraft, rangeActivity domain.RangeActivity, weekly domain.WeeklyActivity, prepared preparedInput, modelName string) domain.Katha {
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
	return domain.Katha{
		ID:                     fmt.Sprintf("katha-%d", time.Now().UnixNano()),
		CreatedAt:              time.Now(),
		Range:                  rangeActivity.Range,
		Title:                  strings.TrimSpace(model.Title),
		Summary:                summaryOut,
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
