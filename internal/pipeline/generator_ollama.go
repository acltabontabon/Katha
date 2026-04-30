package pipeline

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"sort"
	"strings"
	"time"

	"Katha/internal/bootstrap"
	"Katha/internal/domain"
)

const (
	ollamaGenerateEndpoint = "http://127.0.0.1:11434/api/generate"
	fallbackNote           = "Local AI generation failed, so Katha used a simpler fallback."
	maxActivitiesTotal     = 120
	maxActivitiesPerRepo   = 20
)

type OllamaJournalGenerator struct {
	httpClient *http.Client
}

func NewOllamaJournalGenerator() OllamaJournalGenerator {
	return OllamaJournalGenerator{
		httpClient: &http.Client{Timeout: 30 * time.Second},
	}
}

func (g OllamaJournalGenerator) Generate(ctx context.Context, rangeActivity domain.RangeActivity, weekly domain.WeeklyActivity, rawActivities []domain.RawActivity, req domain.GenerationRequest) (domain.Katha, error) {
	modelName := strings.TrimSpace(req.ModelName)
	if modelName == "" {
		modelName = bootstrap.DefaultModel
	}
	prepared := prepareModelInput(rangeActivity, rawActivities)
	systemPrompt, userPrompt := buildPrompts(prepared)

	response, err := g.callOllama(ctx, modelName, systemPrompt, userPrompt)
	if err != nil {
		return domain.Katha{}, err
	}
	parsed, parseErr := parseModelOutput(response)
	if parseErr != nil {
		retryPrompt := userPrompt + "\n\nReturn valid JSON only."
		retryResponse, retryErr := g.callOllama(ctx, modelName, systemPrompt, retryPrompt)
		if retryErr != nil {
			return domain.Katha{}, fmt.Errorf("ollama retry failed after parse error: %w", retryErr)
		}
		parsed, parseErr = parseModelOutput(retryResponse)
		if parseErr != nil {
			return domain.Katha{}, fmt.Errorf("ollama response parse failed after retry: %w", parseErr)
		}
	}

	return toKathaFromModel(parsed, rangeActivity, weekly, prepared, modelName), nil
}

type ollamaGenerateResponse struct {
	Response string `json:"response"`
}

type modelTopProject struct {
	Repo          string   `json:"repo"`
	Summary       string   `json:"summary"`
	ActivityCount int      `json:"activityCount"`
	Themes        []string `json:"themes"`
}

type modelEvidence struct {
	Label string `json:"label"`
	Repo  string `json:"repo"`
	Type  string `json:"type"`
	URL   string `json:"url"`
}

type modelOutput struct {
	Title                  string            `json:"title"`
	Summary                string            `json:"summary"`
	Opening                string            `json:"opening"`
	TopProjects            []modelTopProject `json:"topProjects"`
	Workstreams            []string          `json:"workstreams"`
	KeyMoments             []string          `json:"keyMoments"`
	ProblemsSolved         []string          `json:"problemsSolved"`
	FrictionPoints         []string          `json:"frictionPoints"`
	Learnings              []string          `json:"learnings"`
	PerformanceReviewNotes []string          `json:"performanceReviewNotes"`
	NextChapter            []string          `json:"nextChapter"`
	Themes                 []string          `json:"themes"`
	Evidence               []modelEvidence   `json:"evidence"`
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

func buildPrompts(input preparedInput) (string, string) {
	activityJSON, _ := json.MarshalIndent(input.ActivitiesByRepo, "", "  ")
	summaryJSON, _ := json.MarshalIndent(input.ActivitySummary, "", "  ")
	topReposJSON, _ := json.MarshalIndent(input.TopRepositories, "", "  ")
	activitiesJSON, _ := json.MarshalIndent(input.Activities, "", "  ")
	schema := `{
  "title": "string",
  "summary": "string",
  "opening": "string",
  "topProjects": [{"repo":"string","summary":"string","activityCount":0,"themes":["string"]}],
  "workstreams": ["string"],
  "keyMoments": ["string"],
  "problemsSolved": ["string"],
  "frictionPoints": ["string"],
  "learnings": ["string"],
  "performanceReviewNotes": ["string"],
  "nextChapter": ["string"],
  "themes": ["string"],
  "evidence": [{"label":"string","repo":"string","type":"commit|pull_request|issue","url":"string"}]
}`

	systemPrompt := "You are Katha, a local engineering journal writer. Katha means: your work, told as a story.\n\nYour job is to turn raw GitHub activity into a clear, honest, human-readable engineering journal.\nYou must be specific, grounded, and useful for reflection and performance reviews.\nDo not exaggerate. Do not invent impact. Do not use corporate fluff."
	userPrompt := fmt.Sprintf(
		"Generate a Katha for this activity.\n\nDate range:\n%s to %s\n\nActivity summary:\n%s\n\nTop repositories:\n%s\n\nActivities by repository:\n%s\n\nActivities:\n%s\n\nOutput valid JSON only using this schema:\n%s\n\nWriting guidance:\n- Write like a reflective engineering journal.\n- Make the opening paragraph feel like a real story of the period.\n- Identify actual themes from commit messages and repo names.\n- Create specific key moments based on actual activity.\n- Problems solved should describe what the work appears to have resolved.\n- Friction points should be honest but not dramatic.\n- Learnings should be practical and inferred only from the data.\n- Performance review notes should be evidence-based and useful.\n- Next chapter should suggest concrete follow-up focus.\n- If the data only shows commits, do not pretend there were PRs or issues.\n- If activity is too generic, say the story is limited by commit message detail.\n- Avoid generic phrases like steady execution, adaptive problem solving, dominant thread, event-level shifts, code fragments.",
		input.DateRange.From,
		input.DateRange.To,
		string(summaryJSON),
		string(topReposJSON),
		string(activityJSON),
		string(activitiesJSON),
		schema,
	)
	return systemPrompt, userPrompt
}

func (g OllamaJournalGenerator) callOllama(ctx context.Context, modelName string, systemPrompt string, userPrompt string) (string, error) {
	payload := map[string]any{
		"model":  modelName,
		"stream": false,
		"system": systemPrompt,
		"prompt": userPrompt,
	}
	body, _ := json.Marshal(payload)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, ollamaGenerateEndpoint, bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	res, err := g.httpClient.Do(req)
	if err != nil {
		return "", err
	}
	defer res.Body.Close()
	if res.StatusCode < 200 || res.StatusCode > 299 {
		responseBody, _ := io.ReadAll(io.LimitReader(res.Body, 2048))
		return "", fmt.Errorf("ollama generate status %d: %s", res.StatusCode, strings.TrimSpace(string(responseBody)))
	}
	var parsed ollamaGenerateResponse
	if err := json.NewDecoder(res.Body).Decode(&parsed); err != nil {
		return "", err
	}
	if strings.TrimSpace(parsed.Response) == "" {
		return "", errors.New("ollama returned an empty response")
	}
	return parsed.Response, nil
}

func parseModelOutput(raw string) (modelOutput, error) {
	trimmed := strings.TrimSpace(raw)
	trimmed = strings.TrimPrefix(trimmed, "```json")
	trimmed = strings.TrimPrefix(trimmed, "```")
	trimmed = strings.TrimSuffix(trimmed, "```")
	trimmed = strings.TrimSpace(trimmed)
	start := strings.Index(trimmed, "{")
	end := strings.LastIndex(trimmed, "}")
	if start < 0 || end < 0 || end <= start {
		return modelOutput{}, errors.New("no valid JSON object found in model response")
	}
	trimmed = trimmed[start : end+1]
	var out modelOutput
	if err := json.Unmarshal([]byte(trimmed), &out); err != nil {
		return modelOutput{}, err
	}
	if strings.TrimSpace(out.Title) == "" || strings.TrimSpace(out.Summary) == "" || strings.TrimSpace(out.Opening) == "" {
		return modelOutput{}, errors.New("missing required fields in model JSON")
	}
	return out, nil
}

func toKathaFromModel(model modelOutput, rangeActivity domain.RangeActivity, weekly domain.WeeklyActivity, prepared preparedInput, modelName string) domain.Katha {
	topProjects := make([]domain.TopProject, 0, len(model.TopProjects))
	for _, item := range model.TopProjects {
		if strings.TrimSpace(item.Repo) == "" {
			continue
		}
		topProjects = append(topProjects, domain.TopProject{
			Repo:          strings.TrimSpace(item.Repo),
			Summary:       strings.TrimSpace(item.Summary),
			ActivityCount: item.ActivityCount,
			Themes:        trimList(item.Themes),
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

	nextChapter := ""
	if len(model.NextChapter) > 0 {
		nextChapter = strings.TrimSpace(model.NextChapter[0])
	}

	return domain.Katha{
		ID:                     fmt.Sprintf("katha-%d", time.Now().UnixNano()),
		CreatedAt:              time.Now(),
		Range:                  rangeActivity.Range,
		Title:                  strings.TrimSpace(model.Title),
		Summary:                strings.TrimSpace(model.Summary),
		Opening:                strings.TrimSpace(model.Opening),
		TopProjects:            topProjects,
		Workstreams:            trimList(model.Workstreams),
		KeyMoments:             trimList(model.KeyMoments),
		ProblemsSolved:         trimList(model.ProblemsSolved),
		FrictionPoints:         trimList(model.FrictionPoints),
		Learnings:              trimList(model.Learnings),
		Evidence:               evidence,
		PerformanceReviewNotes: trimList(model.PerformanceReviewNotes),
		NextChapter:            nextChapter,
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
