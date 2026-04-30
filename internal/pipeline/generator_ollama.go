package pipeline

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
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

const (
	ollamaGenerateEndpoint = "http://127.0.0.1:11434/api/generate"
	maxActivitiesTotal     = 200
	maxActivitiesPerRepo   = 45
	stage1CommitLimit      = 20
	stage1WorkerCount      = 3
	stage1PromptMaxChars   = 8000
	stage2PromptMaxChars   = 14000
	stage3PromptMaxChars   = 22000
	transientRetryLimit    = 1
	parseRetryLimit        = 1
	filterVersion          = "v2"
)

type OllamaJournalGenerator struct {
	httpClient *http.Client
	cacheMu    sync.RWMutex
	stage1     map[string]repoInterpretation
}

func NewOllamaJournalGenerator() OllamaJournalGenerator {
	return OllamaJournalGenerator{
		httpClient: &http.Client{Timeout: 30 * time.Second},
		stage1:     map[string]repoInterpretation{},
	}
}

func (g OllamaJournalGenerator) Generate(ctx context.Context, rangeActivity domain.RangeActivity, weekly domain.WeeklyActivity, rawActivities []domain.RawActivity, req domain.GenerationRequest) (domain.Katha, error) {
	modelName := strings.TrimSpace(req.ModelName)
	if modelName == "" {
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

	repoSummaries, stage1Diag, err := g.runStage1(ctx, modelName, rangeActivity.Range, repoEvidenceList, req.Debug)
	diag.Stages = append(diag.Stages, stage1Diag...)
	if err != nil {
		return domain.Katha{}, g.wrapStageFailure(diag, startedAt, "stage1", err)
	}
	synthesis, stage2Diag, err := g.runStage2(ctx, modelName, rangeActivity.Range, prepared, repoSummaries, req.Debug)
	diag.Stages = append(diag.Stages, stage2Diag)
	if err != nil {
		return domain.Katha{}, g.wrapStageFailure(diag, startedAt, "stage2", err)
	}
	story, stage3Diag, err := g.runStage3(ctx, modelName, rangeActivity.Range, repoSummaries, synthesis, prepared, req.Debug)
	diag.Stages = append(diag.Stages, stage3Diag)
	if err != nil {
		return domain.Katha{}, g.wrapStageFailure(diag, startedAt, "stage3", err)
	}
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
	WhatHappened    string   `json:"whatHappened"`
	WhyItMattered   string   `json:"whyItMattered"`
	EvidenceCommits []string `json:"evidenceCommits"`
	ActivityCount   int      `json:"activityCount"`
	Themes          []string `json:"themes"`
}

type modelEvidence struct {
	Label string `json:"label"`
	Repo  string `json:"repo"`
	Type  string `json:"type"`
	URL   string `json:"url"`
}

type finalStoryDraft struct {
	Title                  string            `json:"title"`
	Summary                string            `json:"summary"`
	Opening                string            `json:"opening"`
	OpeningEvidence        []string          `json:"-"`
	Narrative              string            `json:"narrative"`
	TopProjects            []finalTopProject `json:"topProjects"`
	Workstreams            []string          `json:"workstreams"`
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
	Evidence               []modelEvidence   `json:"evidence"`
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
	Repo                   string   `json:"repo"`
	PlainEnglishSummary    string   `json:"plainEnglishSummary"`
	Themes                 []string `json:"themes"`
	NotableChanges         []string `json:"notableChanges"`
	EvidenceCommitMessages []string `json:"evidenceCommitMessages"`
	PossibleProblemsSolved []string `json:"possibleProblemsSolved"`
	PossibleFriction       []string `json:"possibleFriction"`
}

type crossRepoSynthesis struct {
	OverallSummary     string   `json:"overallSummary"`
	CrossCuttingThemes []string `json:"crossCuttingThemes"`
	TopRepos           []string `json:"topRepos"`
	Workstreams        []string `json:"workstreams"`
	KeyMoments         []string `json:"keyMoments"`
	ProblemsSolved     []string `json:"problemsSolved"`
	FrictionPoints     []string `json:"frictionPoints"`
	Learnings          []string `json:"learnings"`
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
		return "The generated journal was too generic after a retry. Try generating again or use a larger model."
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
	selected := make([]domain.RawActivity, 0, minInt(len(filtered), maxActivitiesTotal))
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
	limit := minInt(len(repos), 8)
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

func (g OllamaJournalGenerator) runStage1(ctx context.Context, modelName string, tr domain.TimeRange, inputs []repoEvidence, debug bool) ([]repoInterpretation, []domain.GenerationStageDiagnostics, error) {
	type stage1Out struct {
		summary repoInterpretation
		diag    domain.GenerationStageDiagnostics
		err     error
	}
	workerCount := minInt(stage1WorkerCount, len(inputs))
	if workerCount < 1 {
		workerCount = 1
	}
	jobs := make(chan repoEvidence)
	results := make(chan stage1Out, len(inputs))
	var wg sync.WaitGroup
	for w := 0; w < workerCount; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for input := range jobs {
				out, diag, err := g.runStage1Repo(ctx, modelName, tr, input, debug)
				results <- stage1Out{summary: out, diag: diag, err: err}
			}
		}()
	}
	for _, input := range inputs {
		jobs <- input
	}
	close(jobs)
	wg.Wait()
	close(results)

	summaries := make([]repoInterpretation, 0, len(inputs))
	diags := make([]domain.GenerationStageDiagnostics, 0, len(inputs))
	for item := range results {
		diags = append(diags, item.diag)
		if item.err != nil {
			return nil, diags, item.err
		}
		summaries = append(summaries, item.summary)
	}
	sort.Slice(summaries, func(i, j int) bool {
		return summaries[i].Repo < summaries[j].Repo
	})
	sort.Slice(diags, func(i, j int) bool {
		return diags[i].Stage < diags[j].Stage
	})
	return summaries, diags, nil
}

func (g OllamaJournalGenerator) runStage1Repo(ctx context.Context, modelName string, tr domain.TimeRange, input repoEvidence, debug bool) (repoInterpretation, domain.GenerationStageDiagnostics, error) {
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
	systemPrompt := "You interpret one repository's engineering activity using only the provided evidence (commit messages, PR titles, issue titles). Output structured JSON for a later journal pass. Be factual and concrete. No inspirational filler."
	repoJSON, _ := json.Marshal(input)
	userPrompt := fmt.Sprintf(
		"Date range (overall window): %s to %s\n\nRepository evidence (JSON):\n%s\n\nReturn JSON only:\n{\"repo\":\"%s\",\"plainEnglishSummary\":\"...\",\"themes\":[\"...\"],\"notableChanges\":[\"...\"],\"evidenceCommitMessages\":[\"...\"],\"possibleProblemsSolved\":[\"...\"],\"possibleFriction\":[\"...\"]}\nRules:\n- plainEnglishSummary must reference concrete items from commitMessages, prTitles, or issueTitles when any exist.\n- If commit messages are vague or very few, explicitly say evidence is limited.\n- Do not use phrases like: growth and progress, journey of learning, final stretch, diverse contributors, steady execution, adaptive problem solving, dominant thread, code fragments, event-level shifts.\n- notableChanges: max 5 strings, each traceable to evidence.\n- evidenceCommitMessages: copy 2-8 exact strings from input commitMessages when possible.\n- possibleFriction: only when suggested by patterns (retries, fixes, refactors, parsing, setup) in the evidence.",
		tr.From.Format("2006-01-02"),
		tr.To.Format("2006-01-02"),
		truncatePrompt(string(repoJSON), stage1PromptMaxChars-512),
		strings.ReplaceAll(input.Repo, `"`, `'`),
	)
	stageName := "stage1:" + input.Repo
	raw, diag, err := g.executeStage(ctx, modelName, stageName, systemPrompt, userPrompt, stage1PromptMaxChars, func(text string) error {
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

func (g OllamaJournalGenerator) runStage2(ctx context.Context, modelName string, tr domain.TimeRange, prepared preparedInput, interpretations []repoInterpretation, debug bool) (crossRepoSynthesis, domain.GenerationStageDiagnostics, error) {
	systemPrompt := "You synthesize cross-repository engineering patterns using repo interpretations that already cite commits. Be specific. Name repositories when helpful."
	interpJSON, _ := json.Marshal(interpretations)
	activitySummaryJSON, _ := json.Marshal(prepared.ActivitySummary)
	userPrompt := fmt.Sprintf(
		"Synthesize these per-repo interpretations.\nDate range: %s to %s\nTotals:\n%s\nInterpretations:\n%s\n\nReturn JSON only:\n{\"overallSummary\":\"...\",\"crossCuttingThemes\":[\"...\"],\"topRepos\":[\"...\"],\"workstreams\":[\"...\"],\"keyMoments\":[\"...\"],\"problemsSolved\":[\"...\"],\"frictionPoints\":[\"...\"],\"learnings\":[\"...\"]}\nRules:\n- overallSummary must reference concrete repo work, not generic date-range commentary.\n- Commits count as real engineering activity; do not complain about zero PRs/issues unless that absence is analytically important.\n- Avoid banned filler: growth and progress, journey, diverse contributors, steady execution, dominant thread, code fragments, event-level shifts, adaptive problem solving, final stretch.",
		tr.From.Format("2006-01-02"),
		tr.To.Format("2006-01-02"),
		truncatePrompt(string(activitySummaryJSON), stage2PromptMaxChars/4),
		truncatePrompt(string(interpJSON), stage2PromptMaxChars),
	)
	stageName := "stage2:synthesis"
	raw, diag, err := g.executeStage(ctx, modelName, stageName, systemPrompt, userPrompt, stage2PromptMaxChars, func(text string) error {
		parsed, parseErr := parseCrossRepoSynthesis(text, debug)
		if parseErr != nil {
			return parseErr
		}
		if strings.TrimSpace(parsed.OverallSummary) == "" {
			return errors.New("missing overall summary")
		}
		return nil
	})
	if err != nil {
		return crossRepoSynthesis{}, diag, err
	}
	parsed, _ := parseCrossRepoSynthesis(raw, debug)
	return parsed, diag, nil
}

func (g OllamaJournalGenerator) runStage3(ctx context.Context, modelName string, tr domain.TimeRange, stage1 []repoInterpretation, stage2 crossRepoSynthesis, prepared preparedInput, debug bool) (finalStoryDraft, domain.GenerationStageDiagnostics, error) {
	systemPrompt := "You are Katha: your work, told as a story. Write like a senior engineer reflecting on real work—natural, specific, grounded in commits and repos. Not poetry. Not a performance review cliché machine."
	stage1Compact := selectStage3Interpretations(stage1, modelName)
	stage1JSON, _ := json.Marshal(stage1Compact)
	stage2JSON, _ := json.Marshal(stage2)
	schema := `Return JSON only with this shape:
{"title":"...","summary":"...","opening":"... or {\"text\":\"...\",\"evidence\":[\"commit line\",...]}","narrative":"...",
"topProjects":[{"repo":"...","summary":"one-line optional","whatHappened":"...","whyItMattered":"...","evidenceCommits":["..."],"activityCount":0,"themes":["..."]}],
"workstreams":["..."],
"keyMoments":[{"text":"...","evidence":["commit or PR"]}] or string[],
"problemsSolved":[{"text":"...","evidence":[]}] or string[],
"frictionPoints":[{"text":"...","evidence":[]}] or string[],
"learnings":[{"text":"...","evidence":[]}] or string[],
"performanceReviewNotes":[{"text":"...","evidence":[]}] or string[],
"nextChapter":["2-4 concrete follow-ups"],
"themes":["..."],
"evidence":[{"label":"...","repo":"...","type":"commit|pull_request|issue","url":"..."}]}
Rules:
- Opening: 2-4 sentences (or two paragraphs / semicolon-separated clauses if you skip periods). Name 2-3 concrete work areas from evidence (repos, features, fixes).
- Top projects: each needs whatHappened, whyItMattered, and evidenceCommits (subset of real commits).
- Key moments: 3-5 items when activity supports it; each item needs text plus evidence array when possible.
- Problems solved: 2-4 specific items; do not invent business impact.
- Friction: 1-3 honest items from patterns in evidence (fixes, refactors, parsing, setup).
- Learnings: 2-4 practical items.
- Performance review notes: 2-4 evidence-backed bullets; no exaggeration.
- Every section item should include evidence strings when you have matching commit/PR/issue lines.
- Strict JSON only, no markdown fences, no commentary.
- Do not summarize the date range generically.
- Do not use: growth and progress, journey of learning, final stretch, diverse contributors, intersection of build and design, steady execution, dominant thread, code fragments, event-level shifts, adaptive problem solving, I am reminded, unless literally justified by evidence (almost never).`

	baseUserPrompt := fmt.Sprintf(
		"Write the final Katha engineering journal.\nDate range: %s to %s\n\nPer-repo interpretations (grounded in commits):\n%s\n\nCross-repo synthesis:\n%s\n\n%s",
		tr.From.Format("2006-01-02"),
		tr.To.Format("2006-01-02"),
		truncatePrompt(string(stage1JSON), stage3PromptMaxChars/2),
		truncatePrompt(string(stage2JSON), stage3PromptMaxChars/3),
		schema,
	)
	stageName := "stage3:story"
	raw, diag, err := g.executeStage(ctx, modelName, stageName, systemPrompt, baseUserPrompt, stage3PromptMaxChars, func(text string) error {
		parsed, parseErr := parseFinalStory(text, debug)
		if parseErr != nil {
			return parseErr
		}
		if strings.TrimSpace(parsed.Title) == "" || strings.TrimSpace(parsed.Opening) == "" || strings.TrimSpace(parsed.Summary) == "" {
			return errors.New("missing required fields")
		}
		return nil
	})
	if err != nil {
		return finalStoryDraft{}, diag, err
	}
	parsed, _ := parseFinalStory(raw, debug)
	activityTotal := prepared.ActivitySummary.Total
	if reasons := softenQualityReasons(modelName, parsed, validateStoryQuality(parsed, activityTotal)); len(reasons) > 0 {
		retrySuffix := "\n\nYour previous answer failed quality checks:\n- " + strings.Join(reasons, "\n- ") +
			"\n\nYour previous answer was too generic. Rewrite the ENTIRE JSON using the provided commit messages and repo interpretations as evidence. Keep the same schema. Ground every section."
		retryPrompt := truncatePrompt(baseUserPrompt+retrySuffix, stage3PromptMaxChars)
		diag.Retried = true
		diag.RetryCount++
		retryStart := time.Now()
		res2, err2 := g.callOllama(ctx, modelName, systemPrompt, retryPrompt)
		diag.DurationMs += time.Since(retryStart).Milliseconds()
		diag.PromptChars += len(retryPrompt)
		diag.ResponseStatus = res2.status
		if err2 != nil {
			return finalStoryDraft{}, diag, classifyGenerationError(err2)
		}
		p2, perr := parseFinalStory(res2.text, debug)
		var parseErr error
		if perr != nil {
			parseErr = perr
		} else if strings.TrimSpace(p2.Title) == "" || strings.TrimSpace(p2.Opening) == "" || strings.TrimSpace(p2.Summary) == "" {
			parseErr = errors.New("missing required fields")
		}
		if parseErr != nil {
			diag.ErrorType = "json_parse_failed"
			diag.ParseError = sanitizeRawError(parseErr)
			return finalStoryDraft{}, diag, &GenerationError{Code: "json_parse_failed", Reason: "Response format invalid.", Cause: parseErr}
		}
		parsed2, _ := parseFinalStory(res2.text, debug)
		if reasons2 := softenQualityReasons(modelName, parsed2, validateStoryQuality(parsed2, activityTotal)); len(reasons2) > 0 {
			msg := "quality checks still failing after retry: " + strings.Join(reasons2, "; ")
			diag.ErrorType = "quality_check_failed"
			diag.RawError = msg
			return finalStoryDraft{}, diag, &GenerationError{
				Code:   "quality_check_failed",
				Reason: "quality_check_failed",
				Cause:  errors.New(msg),
			}
		}
		diag.FinalResult = "success"
		return parsed2, diag, nil
	}
	return parsed, diag, nil
}

func (g OllamaJournalGenerator) executeStage(ctx context.Context, modelName string, stageName string, systemPrompt string, userPrompt string, maxChars int, validate func(string) error) (string, domain.GenerationStageDiagnostics, error) {
	prompt := truncatePrompt(userPrompt, maxChars)
	if len(prompt) > maxChars {
		err := &GenerationError{Code: "prompt_too_large", Reason: "Prompt too large.", Cause: errors.New("prompt exceeds stage budget")}
		return "", domain.GenerationStageDiagnostics{Stage: stageName, StartedAt: time.Now().Format(time.RFC3339), PromptChars: len(prompt), ErrorType: err.Code, RawError: err.Cause.Error(), FinalResult: "failed"}, err
	}
	diag := domain.GenerationStageDiagnostics{
		Stage:       stageName,
		StartedAt:   time.Now().Format(time.RFC3339),
		PromptChars: len(prompt),
		FinalResult: "failed",
	}
	start := time.Now()
	result, err := g.callOllama(ctx, modelName, systemPrompt, prompt)
	diag.DurationMs = time.Since(start).Milliseconds()
	diag.ResponseStatus = result.status
	if err != nil {
		genErr := classifyGenerationError(err)
		if isTransientError(genErr.Code) && diag.RetryCount < transientRetryLimit {
			diag.Retried = true
			diag.RetryCount++
			retryStart := time.Now()
			result, err = g.callOllama(ctx, modelName, systemPrompt, prompt)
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
			retryPrompt := prompt + "\n\nReturn valid JSON only. No markdown. No explanation."
			retryStart := time.Now()
			retryResult, retryErr := g.callOllama(ctx, modelName, systemPrompt, truncatePrompt(retryPrompt, maxChars))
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

func (g OllamaJournalGenerator) callOllama(ctx context.Context, modelName string, systemPrompt string, userPrompt string) (stageResult, error) {
	payload := map[string]any{
		"model":  modelName,
		"stream": false,
		"system": systemPrompt,
		"prompt": userPrompt,
	}
	body, _ := json.Marshal(payload)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, ollamaGenerateEndpoint, bytes.NewReader(body))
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

func parseModelOutput(raw string, debug bool) (finalStoryDraft, error) {
	jsonBlock, err := extractJSONObject(raw)
	if err != nil {
		logStoryParseFailure(debug, raw, "", err)
		return finalStoryDraft{}, err
	}
	var m map[string]interface{}
	if err := json.Unmarshal([]byte(jsonBlock), &m); err != nil {
		logStoryParseFailure(debug, raw, jsonBlock, err)
		return finalStoryDraft{}, err
	}
	out := finalStoryDraftFromMap(m)
	if strings.TrimSpace(out.Title) == "" || strings.TrimSpace(out.Summary) == "" || strings.TrimSpace(out.Opening) == "" {
		err := errors.New("missing required fields in model JSON")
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
	if strings.TrimSpace(out.OverallSummary) == "" {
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

func toKathaFromModel(model finalStoryDraft, rangeActivity domain.RangeActivity, weekly domain.WeeklyActivity, prepared preparedInput, modelName string) domain.Katha {
	topProjects := make([]domain.TopProject, 0, len(model.TopProjects))
	for _, item := range model.TopProjects {
		if strings.TrimSpace(item.Repo) == "" {
			continue
		}
		wh := strings.TrimSpace(item.WhatHappened)
		su := strings.TrimSpace(item.Summary)
		topProjects = append(topProjects, domain.TopProject{
			Repo:            strings.TrimSpace(item.Repo),
			Summary:         firstNonEmpty(su, wh),
			WhatHappened:    wh,
			WhyItMattered:   strings.TrimSpace(item.WhyItMattered),
			EvidenceCommits: trimList(item.EvidenceCommits),
			ActivityCount:   item.ActivityCount,
			Themes:          trimList(item.Themes),
		})
	}
	if len(topProjects) == 0 {
		topProjects = buildTopProjects(rangeActivity.WorkstreamStats, weekly.Themes)
	}

	evidence := make([]domain.EvidenceItem, 0, len(model.Evidence))
	for _, item := range model.Evidence {
		if strings.TrimSpace(item.Label) == "" {
			continue
		}
		evidence = append(evidence, domain.EvidenceItem{
			Label: strings.TrimSpace(item.Label),
			Repo:  strings.TrimSpace(item.Repo),
			Type:  strings.TrimSpace(item.Type),
			URL:   strings.TrimSpace(item.URL),
		})
	}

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

	return domain.Katha{
		ID:                     fmt.Sprintf("katha-%d", time.Now().UnixNano()),
		CreatedAt:              time.Now(),
		Range:                  rangeActivity.Range,
		Title:                  strings.TrimSpace(model.Title),
		Summary:                strings.TrimSpace(model.Summary),
		Opening:                strings.TrimSpace(model.Opening),
		OpeningEvidence:        openingEv,
		TopProjects:            topProjects,
		Workstreams:            trimList(model.Workstreams),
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
		Narrative:              firstNonEmpty(strings.TrimSpace(model.Narrative), strings.TrimSpace(model.Opening)),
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
	keepPrefix := regexp.MustCompile(`^(feat|fix|refactor|perf|docs|test|chore)(\(|:|\s)`)
	if keepPrefix.MatchString(lower) {
		return trimmed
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

func selectStage3Interpretations(items []repoInterpretation, modelName string) []repoInterpretation {
	limit := 6
	if strings.Contains(strings.ToLower(modelName), "3b") {
		limit = 4
	}
	if len(items) <= limit {
		return trimInterpretations(items)
	}
	return trimInterpretations(items[:limit])
}

func trimInterpretations(items []repoInterpretation) []repoInterpretation {
	out := make([]repoInterpretation, 0, len(items))
	for _, it := range items {
		c := it
		if len(c.NotableChanges) > 4 {
			c.NotableChanges = c.NotableChanges[:4]
		}
		if len(c.EvidenceCommitMessages) > 6 {
			c.EvidenceCommitMessages = c.EvidenceCommitMessages[:6]
		}
		if len(c.PossibleProblemsSolved) > 3 {
			c.PossibleProblemsSolved = c.PossibleProblemsSolved[:3]
		}
		if len(c.PossibleFriction) > 3 {
			c.PossibleFriction = c.PossibleFriction[:3]
		}
		out = append(out, c)
	}
	return out
}

func softenQualityReasons(modelName string, draft finalStoryDraft, reasons []string) []string {
	if len(reasons) == 0 {
		return reasons
	}
	lowerModel := strings.ToLower(strings.TrimSpace(modelName))
	if !strings.Contains(lowerModel, "3b") {
		return reasons
	}
	filtered := make([]string, 0, len(reasons))
	for _, reason := range reasons {
		switch reason {
		case "opening must be at least 2 sentences with concrete work":
			op := strings.TrimSpace(draft.Opening)
			if len(op) >= 140 {
				continue
			}
			if len(op) >= 80 && openingHasConcreteWorkSignals(op) {
				continue
			}
		case "too many one-line bullets in key sections":
			if len(draft.KeyMoments) >= 3 && len(draft.ProblemsSolved) >= 2 {
				continue
			}
		}
		filtered = append(filtered, reason)
	}
	return filtered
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
