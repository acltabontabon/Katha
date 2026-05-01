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
	"Katha/internal/ollama"
)

var (
	conventionalCommitPrefix = regexp.MustCompile(`(?i)^(feat|fix|refactor|perf|docs|test|chore)(\(|:|\s)`)
	// RE2 has no \b; anchor bump-noise at start (optionally "bump version") then word break via space/end.
	bumpVersionNoise = regexp.MustCompile(`(?i)^bump(\s+version)?(\s|$|[/:])`)
)

// thinkingTraceRE strips Qwen-style reasoning wrappers that break naive {…} extraction.
var thinkingTraceRE = regexp.MustCompile(
	`(?is)\x3cthink\x3e.*?\x3c/think\x3e|` +
		`\x3cthinking\x3e.*?\x3c/thinking\x3e|` +
		`\x3credacted\x5fthinking\x3e.*?\x3c/redacted\x5fthinking\x3e`,
)

// stripThinkingTraces removes common reasoning wrappers and fenced "thinking" blocks before JSON parse.
func stripThinkingTraces(s string) string {
	s = strings.TrimSpace(s)
	s = thinkingTraceRE.ReplaceAllString(s, "")
	s = strings.TrimSpace(s)
	low := strings.ToLower(s)
	for _, key := range []string{"```thinking", "```reasoning"} {
		idx := strings.Index(low, key)
		if idx < 0 {
			continue
		}
		rest := s[idx+len(key):]
		closeIdx := strings.Index(rest, "```")
		if closeIdx < 0 {
			continue
		}
		s = strings.TrimSpace(rest[closeIdx+3:])
		low = strings.ToLower(s)
	}
	return strings.TrimSpace(s)
}

const (
	maxActivitiesTotal   = 200
	maxActivitiesPerRepo = 45
	stage1CommitLimit    = 15
	stage1PromptMaxChars = 6000
	stage2PromptMaxChars = 4500
	// stage3TotalPromptMax is the combined budget for system + user prompts sent to Ollama for the final story.
	stage3TotalPromptMax           = 9600
	ollamaStage1Timeout            = 90 * time.Second
	ollamaStage2TimeoutPrimary     = 75 * time.Second
	ollamaStage2TimeoutCompact     = 55 * time.Second
	ollamaStage3Timeout            = 180 * time.Second
	transientRetryLimit            = 1
	parseRetryLimit                = 1
	filterVersion                  = "v4"
	ollamaMaxGenerateResponseBytes = 32 << 20 // cap non-streaming /api/generate body (avoid unbounded read)
)

func ollamaCloneInferenceOptions() map[string]any {
	return map[string]any{
		"temperature":    0.5,
		"top_p":          0.85,
		"repeat_penalty": 1.1,
		"num_ctx":        8192,
	}
}

// ollamaInferenceOptions returns sampling options; Qwen3 uses slightly tighter defaults, and stage1-small tighter still.
func ollamaInferenceOptions(modelName string, opts ollamaCallOpts) map[string]any {
	o := ollamaCloneInferenceOptions()
	if !ollamaThinkFalseForModel(modelName) {
		return o
	}
	if opts.Stage1InferenceTight {
		o["temperature"] = 0.2
		o["top_p"] = 0.8
		o["repeat_penalty"] = 1.1
		return o
	}
	if opts.QwenStage1Small {
		o["temperature"] = 0.3
		o["top_p"] = 0.8
		return o
	}
	if opts.Stage2CompactPlan {
		o["temperature"] = 0.32
		o["top_p"] = 0.85
		o["repeat_penalty"] = 1.1
		o["num_predict"] = 720
		return o
	}
	if opts.Stage2Narrative {
		o["temperature"] = 0.38
		o["top_p"] = 0.85
		o["repeat_penalty"] = 1.1
		o["num_predict"] = 768
		return o
	}
	if opts.Stage3Narrative {
		o["temperature"] = 0.52
		o["top_p"] = 0.88
		o["repeat_penalty"] = 1.1
		return o
	}
	o["temperature"] = 0.35
	o["top_p"] = 0.82
	return o
}

// ollamaCallOpts configures a single /api/generate call (structured JSON format; Qwen3-specific sampling and optional native reasoning).
type ollamaCallOpts struct {
	Format     any // json.RawMessage JSON Schema, or string "json" for plain JSON mode
	ThinkFalse bool
	// QwenStage1Small uses tighter sampling for very thin per-repo evidence (fewer malformed JSON runs).
	QwenStage1Small bool
	// Stage1InferenceTight applies stricter sampling for Stage 1 (qwen3 only).
	Stage1InferenceTight bool
	// Stage2Narrative / Stage3Narrative set sampling for synthesis and final writing (qwen3 only).
	Stage2Narrative bool
	// Stage2CompactPlan uses a small token budget and tighter temperature for fast narrative planning JSON.
	Stage2CompactPlan bool
	Stage3Narrative   bool
	// QwenAllowPrivateReasoning skips Ollama "think":false for qwen3 so the model can use native reasoning;
	// output is still stripped and JSON-parsed. Stage 1 and repair paths keep suppression off by default.
	QwenAllowPrivateReasoning bool
}

// qwen3JSONHardInstructions is prepended to the user prompt for qwen3 models (JSON-only discipline).
const qwen3JSONHardInstructions = `Reason privately if needed, but do not reveal your reasoning. Return only the requested JSON object. No markdown, no code fences, no explanation, no prose outside JSON.

Return only valid JSON.
Do not include <think> blocks.
Do not include chain-of-thought in the output.
Do not wrap JSON in code fences.
Do not include prose before or after the JSON.

Your response must start with { and end with }.`

func qwenUserPromptOverhead() int {
	return len(qwen3JSONHardInstructions) + 2
}

func wrapQwen3UserIfNeeded(modelName, user string) string {
	if !ollamaThinkFalseForModel(modelName) {
		return user
	}
	return qwen3JSONHardInstructions + "\n" + strings.TrimSpace(user)
}

func wrapQwen3SystemIfNeeded(modelName, system string) string {
	if !ollamaThinkFalseForModel(modelName) {
		return strings.TrimSpace(system)
	}
	return strings.TrimSpace(system)
}

func repoEvidenceIsSmall(ev repoEvidence) bool {
	n := len(ev.CommitMessages) + len(ev.PRTitles) + len(ev.IssueTitles)
	return ev.ActivityCount <= 3 && n <= 3
}

func ollamaThinkFalseForModel(modelName string) bool {
	m := strings.ToLower(strings.TrimSpace(modelName))
	return strings.HasPrefix(m, "qwen3") || strings.Contains(m, "qwen3:")
}

func ollamaFormatIsJSONObject(f any) bool {
	switch x := f.(type) {
	case json.RawMessage:
		s := bytes.TrimSpace(x)
		return len(s) > 0 && s[0] == '{'
	default:
		return false
	}
}

const kathaSystemPrompt = `You are Katha, a personal engineering journal writer.
Katha means: your work, told as a story—reflective and human, never a dashboard or commit recap.
You are not writing a summary or a changelog. You write a reflective engineering journal from the evidence.
Write as a thoughtful engineer journaling: honest, professional, readable. A little subtle personality is welcome when it serves the story—never loud or performative.
Use only the provided evidence. Do not invent impact. Avoid report-style tally language.

You are writing only the core Katha story. Return a short chapter title, storyParagraphs, tags, and repoMentions. Do not write optional cards. The application will build supporting sections separately from your source evidence (commits, PRs/MRs, issues).

Write in Katha’s fixed reflective tone. It should feel like a thoughtful developer looking back on the work: grounded, human, lightly expressive, and readable.

Every active repository in repoInventory must be represented either in storyParagraphs or repoMentions. Do not omit active repositories. Do not force them into the title.

Do not pad. If there is not enough evidence for another paragraph, stop.
Do not repeat ideas. Each paragraph must add something new.

Output discipline: reason privately if you need to, but never reveal reasoning in the output. Return only the final JSON object. Do not emit <think> blocks, chain-of-thought, markdown fences, or prose before or after the JSON.
Return valid JSON only.`

// stage3SchemaCompact keeps Stage 3 user prompts compact for small-context reliability with local models.
const stage3SchemaCompact = `Return JSON only. No markdown, comments, or prose outside JSON. No newlines inside strings.
Shape: {"title":"string","storyType":"focused_chapter|multi_repo_chapter","storyParagraphs":["string"],"tags":["string"],"repoMentions":[{"repo":"string","mention":"string"}]}
Required: title, storyType, storyParagraphs. Optional: tags, repoMentions (may be empty arrays).
Return storyParagraphs as the only main story body. Do not return opening, summary, narrativeSummary, storyHook, storyReflection, or storyMeaning.

storyParagraphs roles:
For focused_chapter:
- 2 to 3 paragraphs
- paragraph 1: what changed
- paragraph 2: why it mattered
- paragraph 3: what it sets up next, only if supported

For multi_repo_chapter:
- 2 to 3 paragraphs
- paragraph 1: main thread
- paragraph 2: supporting repositories/workstreams
- paragraph 3: reflection or next direction, only if supported

Title: Create a short, creative, story-like title. Preferred style: "The Boring Work That Matters", "Making the Machine Behave", "The Setup Arc". Max 12 words. No pipes or slashes. Not a summary of every repo.`

// stage3SchemaShortNote is used when narrativePlan.storyType is short_note: one body paragraph only.
const stage3SchemaShortNote = `Return JSON only. No markdown, comments, or prose outside JSON. No newlines inside strings.
Shape: {"title":"string","storyType":"short_note","storyParagraphs":["string"],"tags":["string"],"repoMentions":[{"repo":"string","mention":"string"}]}
Required: title, storyType, storyParagraphs. Optional: tags, repoMentions (may be empty arrays).
Return storyParagraphs as the only main story body. Do not return opening, summary, narrativeSummary, storyHook, storyReflection, or storyMeaning.
storyParagraphs: exactly 1 paragraph, 2 to 4 sentences. Use when activity is tiny.
Title: short, creative title.`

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
	short := synthesisIsShortNote(stage2)
	return StoryQualityHints{
		PeriodSummary:   stage2.PeriodSummary,
		Themes:          stage2.DominantThemes,
		RepoCount:       len(knownRepos),
		SelectedCommits: prepared.ActivitySummary.Commits,
		PRCount:         prepared.ActivitySummary.PRs,
		IssueCount:      prepared.ActivitySummary.Issues,
		ShortNote:       short,
	}
}

func synthesisIsShortNote(s crossRepoSynthesis) bool {
	return strings.EqualFold(strings.TrimSpace(s.StoryType), "short_note")
}

// synthesisUsesFullStoryBeats is true for chapter-style JSON (three or four beats).
func synthesisUsesFullStoryBeats(s crossRepoSynthesis) bool {
	st := strings.ToLower(strings.TrimSpace(s.StoryType))
	if st == StoryTypeShortNote {
		return false
	}
	if st == StoryTypeFocusedChapter || st == StoryTypeMultiRepoChapter {
		return true
	}
	// Legacy model output
	return st == "chapter" || st == ""
}

// applyDeterministicStage2Overrides sets storyType and full repo coverage from app-owned inventory.
func applyDeterministicStage2Overrides(inv []RepoInventoryEntry, detStoryType string, s *crossRepoSynthesis) {
	if s == nil {
		return
	}
	s.StoryType = detStoryType
	s.AllReposAccountedFor = mergeAllReposAccountedFor(inv, s.AllReposAccountedFor)
}

func formatStage2PlanForStage3(s crossRepoSynthesis) string {
	var b strings.Builder
	b.WriteString("narrativePlan:\n")
	b.WriteString("- storyType: ")
	b.WriteString(strings.TrimSpace(s.StoryType))
	b.WriteString("\n")
	appendLine := func(label, val string) {
		v := strings.TrimSpace(val)
		if v == "" {
			return
		}
		b.WriteString("- ")
		b.WriteString(label)
		b.WriteString(": ")
		b.WriteString(truncateRunes(v, 360))
		b.WriteString("\n")
	}
	appendLine("mainThread", s.MainThread)
	appendLine("tensionOrFriction", s.TensionOrFriction)
	appendLine("whatChanged", s.WhatChanged)
	appendLine("whyItMatters", s.NarrativeWhyItMatters)
	appendLine("concreteEvidence", s.ConcreteEvidence)
	appendLine("avoidOverstating", s.AvoidOverstating)
	appendLine("paragraphPlan", s.ParagraphPlan)
	if pt := strings.TrimSpace(s.PrimaryThread.Repo); pt != "" {
		appendLine("primaryThread.repo", pt)
		appendLine("primaryThread.whyPrimary", s.PrimaryThread.WhyPrimary)
		appendLine("primaryThread.mainWork", s.PrimaryThread.MainWork)
	}
	for i, th := range s.SupportingThreads {
		if i >= 4 {
			break
		}
		line := th.Repo + " — " + strings.TrimSpace(th.RoleInStory)
		appendLine("supportingThread", line)
	}
	if len(s.AllReposAccountedFor) > 0 {
		b.WriteString("- allReposAccountedFor:\n")
		for _, ar := range s.AllReposAccountedFor {
			if strings.TrimSpace(ar.Repo) == "" {
				continue
			}
			b.WriteString("  - ")
			b.WriteString(ar.Repo)
			b.WriteString(" (")
			b.WriteString(ar.Role)
			b.WriteString("): ")
			b.WriteString(truncateRunes(strings.TrimSpace(ar.SuggestedMention), 200))
			b.WriteString("\n")
		}
	}
	if na := strings.TrimSpace(s.NarrativeArc.WhatHappened); na != "" {
		appendLine("narrativeArc.whatHappened", s.NarrativeArc.WhatHappened)
		appendLine("narrativeArc.whyItMattered", s.NarrativeArc.WhyItMattered)
		appendLine("narrativeArc.whatChanged", s.NarrativeArc.WhatChanged)
		appendLine("narrativeArc.whatComesNext", s.NarrativeArc.WhatComesNext)
	}
	if td := strings.TrimSpace(s.TitleDirection); td != "" {
		appendLine("titleDirection", td)
	}
	if ra := strings.TrimSpace(s.ReflectionAngle); ra != "" {
		appendLine("reflectionAngle", ra)
	}
	if len(s.TitleSeeds) > 0 {
		b.WriteString("- titleSeeds: ")
		b.WriteString(truncateRunes(strings.Join(capStrings(s.TitleSeeds, 5, 72), ", "), 360))
		b.WriteString("\n")
	}
	b.WriteString("- repoCoverageNote: Put repository coverage in story beats, topProjects, highlights, or snapshot—not in the title.\n")
	return strings.TrimSpace(b.String())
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
		Endpoint:      ollama.APIURL("/api/generate"),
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
	repoInventory := BuildRepoInventory(repoEvidenceList)
	repoInventory = MergeRepoInventoryHints(repoInventory, req.RepoInventoryHints)
	detStoryType := ComputeDeterministicStoryType(diag.SelectedCommits, prepared.ActivitySummary.Total, len(repoInventory))

	if len(rawActivities) <= 2 || diag.SelectedCommits <= 2 {
		katha, tinyDiag, tinyCanon, err := g.runTinyDirectJournal(ctx, modelName, rangeActivity, weekly, prepared, repoInventory, detStoryType)
		diag.Stages = append(diag.Stages, tinyDiag)
		if err != nil {
			return domain.Katha{}, g.wrapStageFailure(diag, startedAt, "direct", err)
		}
		diag.DurationMs = time.Since(startedAt).Milliseconds()
		diag.FinalResult = "success"
		diag.PromptChars = tinyDiag.PromptChars
		diag.ResponseStatus = tinyDiag.ResponseStatus
		diag.Retried = tinyDiag.Retried
		diag.RetryCount = tinyDiag.RetryCount
		diag.StoryCanonical = &tinyCanon
		if req.Debug {
			diag.DebugSummary = "tiny_direct_journal"
		}
		if b, errTr := json.Marshal(buildNarrativeTraceMap(repoInventory, detStoryType, crossRepoSynthesis{}, finalStoryDraft{}, katha.Title, req.RecentTitles, nil, nil, false)); errTr == nil {
			diag.NarrativeTrace = b
		}
		katha.Generation.Provider = "ollama"
		katha.Generation.ModelName = modelName
		katha.Generation.Tone = string(domain.ToneReflective)
		katha.Generation.Diagnostics = diag
		return katha, nil
	}

	repoSummaries, stage1Diag, err := g.runStage1(ctx, modelName, rangeActivity.Range, repoEvidenceList, req)
	diag.Stages = append(diag.Stages, stage1Diag...)
	if err != nil {
		return domain.Katha{}, g.wrapStageFailure(diag, startedAt, "stage1", err)
	}
	synthesis, stage2Diag, err := g.runStage2(ctx, modelName, rangeActivity.Range, prepared, repoSummaries, repoInventory, detStoryType, req)
	diag.Stages = append(diag.Stages, stage2Diag)
	if err != nil {
		return domain.Katha{}, g.wrapStageFailure(diag, startedAt, "stage2", err)
	}
	story, stage3Diag, validationResult, validationReasons, narrativeTrace, err := g.runStage3(ctx, modelName, rangeActivity.Range, repoSummaries, synthesis, prepared, req, knownRepos, repoInventory, detStoryType)
	diag.Stages = append(diag.Stages, stage3Diag)
	diag.FatalErrors = append([]string(nil), stage3Diag.FatalErrors...)
	diag.RepairableIssues = append([]string(nil), stage3Diag.RepairableIssues...)
	diag.Warnings = append([]string(nil), stage3Diag.Warnings...)
	diag.OptionalBackfillApplied = stage3Diag.OptionalBackfillApplied
	diag.HiddenOptionalSections = append([]string(nil), stage3Diag.HiddenOptionalSections...)
	diag.MissingOptionalSections = append([]string(nil), stage3Diag.MissingOptionalSections...)
	diag.CoreStoryValid = stage3Diag.CoreStoryValid
	diag.GenerationSucceededWithWarnings = stage3Diag.GenerationSucceededWithWarnings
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
	if len(narrativeTrace) > 0 {
		diag.NarrativeTrace = narrativeTrace
		var trace map[string]interface{}
		if errT := json.Unmarshal(narrativeTrace, &trace); errT == nil {
			if ar, ok := trace["activeRepos"].([]interface{}); ok {
				for _, v := range ar {
					if s, ok := v.(string); ok {
						diag.ActiveRepos = append(diag.ActiveRepos, s)
					}
				}
			}
			if ms, ok := trace["reposMentionedInStory"].([]interface{}); ok {
				for _, v := range ms {
					if s, ok := v.(string); ok {
						diag.ReposMentionedInStory = append(diag.ReposMentionedInStory, s)
					}
				}
			}
			if mb, ok := trace["missingReposBeforeRepair"].([]interface{}); ok {
				for _, v := range mb {
					if s, ok := v.(string); ok {
						diag.MissingReposBeforeRepair = append(diag.MissingReposBeforeRepair, s)
					}
				}
			}
			if ma, ok := trace["missingReposAfterRepair"].([]interface{}); ok {
				for _, v := range ma {
					if s, ok := v.(string); ok {
						diag.MissingReposAfterRepair = append(diag.MissingReposAfterRepair, s)
					}
				}
			}
		}
	}
	out, sc := toKathaFromModel(story, rangeActivity, weekly, prepared, modelName, detStoryType, knownRepos)
	diag.StoryCanonical = &sc

	// Final Rendered Sections
	if len(out.TopProjects) > 0 {
		diag.FinalRenderedSections = append(diag.FinalRenderedSections, "topProjects")
	}
	if len(out.KeyMoments) > 0 {
		diag.FinalRenderedSections = append(diag.FinalRenderedSections, "highlights")
	}
	if len(out.ProblemsSolved) > 0 {
		diag.FinalRenderedSections = append(diag.FinalRenderedSections, "problemsSolved")
	}
	if len(out.Learnings) > 0 {
		diag.FinalRenderedSections = append(diag.FinalRenderedSections, "learnings")
	}
	if len(out.NotesForLater) > 0 {
		diag.FinalRenderedSections = append(diag.FinalRenderedSections, "notesForLater")
	}
	if len(out.NextChapter) > 0 {
		diag.FinalRenderedSections = append(diag.FinalRenderedSections, "nextChapter")
	}
	if len(out.RepoMentions) > 0 {
		diag.ReposMentionedInRepoMentions = make([]string, 0, len(out.RepoMentions))
		for _, rm := range out.RepoMentions {
			diag.ReposMentionedInRepoMentions = append(diag.ReposMentionedInRepoMentions, rm.Repo)
		}
	}

	out.Generation.Diagnostics = diag
	return out, nil
}

type ollamaGenerateResponse struct {
	Response string `json:"response"`
	Thinking string `json:"thinking,omitempty"`
}

// ParseOllamaGenerateEnvelope decodes the Ollama /api/generate JSON envelope and returns the model "response" field.
// Never treat the full HTTP body as stage output JSON.
func ParseOllamaGenerateEnvelope(body []byte) (string, error) {
	var parsed ollamaGenerateResponse
	if err := json.Unmarshal(body, &parsed); err != nil {
		return "", err
	}
	return strings.TrimSpace(parsed.Response), nil
}

type finalTopProject struct {
	Repo            string   `json:"repo"`
	Summary         string   `json:"summary"`
	WhyItMatters    string   `json:"whyItMatters"`
	EvidenceCommits []string `json:"evidence"`
	ActivityCount   int      `json:"activityCount"`
	Themes          []string `json:"themes,omitempty"`
}

type repoMentionS3 struct {
	Repo    string `json:"repo"`
	Mention string `json:"mention"`
}

type stage3StoryPayload struct {
	Title           string          `json:"title"`
	StoryType       string          `json:"storyType"`
	StoryParagraphs []string        `json:"storyParagraphs"`
	Tags            []string        `json:"tags"`
	RepoMentions    []repoMentionS3 `json:"repoMentions"`
}

type finalStoryDraft struct {
	Title                    string                           `json:"title"`
	StoryType                string                           `json:"storyType"`
	StoryParagraphs          []string                         `json:"storyParagraphs"`
	Themes                   []string                         `json:"themes"`
	RepoMentions             []repoMentionS3                  `json:"repoMentions"`
	TopProjects              []finalTopProject                `json:"topProjects"`
	OtherRepositoriesSummary *domain.OtherRepositoriesSummary `json:"otherRepositoriesSummary,omitempty"`
	KeyMoments               []string                         `json:"keyMoments"`
	ProblemsSolved           []string                         `json:"problemsSolved"`
	FrictionPoints           []string                         `json:"frictionPoints"`
	Learnings                []string                         `json:"learnings"`
	NotesForLater            []string                         `json:"notesForLater"`
	NextChapter              []string                         `json:"nextChapter"`

	// Internal evidence fields
	OpeningEvidence        []string   `json:"-"`
	KeyMomentsEvidence     [][]string `json:"-"`
	ProblemsSolvedEvidence [][]string `json:"-"`
	FrictionEvidence       [][]string `json:"-"`
	LearningsEvidence      [][]string `json:"-"`
	PerformanceReviewNotes []string   `json:"performanceReviewNotes"`
	PerformanceEvidence    [][]string `json:"-"`

	// Legacy fields (kept for compatibility during refactor if needed, but will be empty from model)
	Subtitle         string `json:"subtitle,omitempty"`
	Story            string `json:"story,omitempty"`
	Intro            string `json:"intro,omitempty"`
	NarrativeSummary string `json:"narrativeSummary,omitempty"`
	Summary          string `json:"summary,omitempty"`
	StoryHook        string `json:"storyHook,omitempty"`
	StoryExecution   string `json:"storyExecution,omitempty"`
	StoryReflection  string `json:"storyReflection,omitempty"`
	StoryMeaning     string `json:"storyMeaning,omitempty"`
	Opening          string `json:"opening,omitempty"`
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

// narrativePrimaryThreadS2 is Stage 2 narrative planning (model output).
type narrativePrimaryThreadS2 struct {
	Repo       string `json:"repo"`
	WhyPrimary string `json:"whyPrimary"`
	MainWork   string `json:"mainWork"`
}

// narrativeSupportingThreadS2 describes how a non-primary repo fits the story.
type narrativeSupportingThreadS2 struct {
	Repo         string   `json:"repo"`
	RoleInStory  string   `json:"roleInStory"`
	Evidence     []string `json:"evidence"`
	MentionStyle string   `json:"mentionStyle"` // supporting | brief
}

// narrativeArcS2 is Stage 2 reflection scaffolding.
type narrativeArcS2 struct {
	WhatHappened  string `json:"whatHappened"`
	WhyItMattered string `json:"whyItMattered"`
	WhatChanged   string `json:"whatChanged"`
	WhatComesNext string `json:"whatComesNext"`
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
	// Narrative plan (Stage 2). storyType is set deterministically by the app (short_note | focused_chapter | multi_repo_chapter).
	StoryType             string                        `json:"storyType"`
	MainThread            string                        `json:"mainThread"`
	TensionOrFriction     string                        `json:"tensionOrFriction"`
	WhatChanged           string                        `json:"whatChanged"`
	NarrativeWhyItMatters string                        `json:"narrativeWhyItMatters"`
	ConcreteEvidence      string                        `json:"concreteEvidence"`
	AvoidOverstating      string                        `json:"avoidOverstating"`
	ParagraphPlan         string                        `json:"paragraphPlan"`
	PrimaryThread         narrativePrimaryThreadS2      `json:"primaryThread"`
	SupportingThreads     []narrativeSupportingThreadS2 `json:"supportingThreads"`
	AllReposAccountedFor  []RepoAccountedFor            `json:"allReposAccountedFor"`
	NarrativeArc          narrativeArcS2                `json:"narrativeArc"`
	TitleSeeds            []string                      `json:"titleSeeds"`
	AvoidTitlePatterns    []string                      `json:"avoidTitlePatterns"`
	// Compact Stage 2 plan fields (optional; used for title polish and narrative trace).
	TitleDirection  string `json:"titleDirection,omitempty"`
	ReflectionAngle string `json:"reflectionAngle,omitempty"`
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
	rawBody  []byte // full HTTP JSON body when envelope parse fails (for diagnostics)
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
		return "Katha received valid JSON, but could not find a usable story paragraph."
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
	if strings.TrimSpace(base.ParseError) == "" && (genErr.Code == "json_parse_failed" || genErr.Code == "story_incomplete") {
		base.ParseError = sanitizeRawError(genErr.Cause)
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
		case domain.ActivityFeature:
			commits++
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

type tinyJournalJSON struct {
	Title         string   `json:"title"`
	Story         string   `json:"story"`
	Themes        []string `json:"themes"`
	Highlights    []string `json:"highlights"`
	TopProjects   []string `json:"topProjects"`
	NotesForLater []string `json:"notesForLater"`
}

func tinyJournalToDomainKatha(parsed tinyJournalJSON, rangeActivity domain.RangeActivity, weekly domain.WeeklyActivity, prepared preparedInput) domain.Katha {
	story := strings.TrimSpace(parsed.Story)
	title := strings.TrimSpace(parsed.Title)
	themes := trimList(parsed.Themes)
	highlights := trimList(parsed.Highlights)
	raw := make([]string, 0, len(prepared.Activities))
	timeline := make([]domain.Timeline, 0, len(prepared.Activities))
	for _, item := range prepared.Activities {
		raw = append(raw, fmt.Sprintf("[%s] %s", item.Type, item.Title))
		occurredAt, err := time.Parse(time.RFC3339, item.Timestamp)
		if err != nil {
			occurredAt = time.Now()
		}
		timeline = append(timeline, domain.Timeline{Label: item.Title, At: occurredAt, Kind: item.Type})
	}
	sort.Slice(timeline, func(i, j int) bool {
		return timeline[i].At.Before(timeline[j].At)
	})

	topProjects := make([]domain.TopProject, 0, len(parsed.TopProjects))
	for _, line := range trimList(parsed.TopProjects) {
		repo, summary := line, line
		if idx := strings.Index(line, " "); idx > 0 {
			prefix := strings.TrimSpace(line[:idx])
			if strings.Contains(prefix, "/") {
				repo = prefix
				summary = strings.TrimSpace(line[idx+1:])
				if summary == "" {
					summary = line
				}
			}
		}
		topProjects = append(topProjects, domain.TopProject{
			Repo:            repo,
			Summary:         summary,
			WhatHappened:    summary,
			WhyItMattered:   "",
			EvidenceCommits: nil,
			ActivityCount:   1,
			Themes:          themes,
		})
	}
	summaryOut := story
	if len(summaryOut) > 220 {
		summaryOut = summaryOut[:220] + "…"
	}
	workstreams := trimList(weekly.Themes)
	if len(workstreams) == 0 {
		workstreams = themes
	}
	return domain.Katha{
		ID:                     fmt.Sprintf("katha-%d", time.Now().UnixNano()),
		CreatedAt:              time.Now(),
		Range:                  rangeActivity.Range,
		Title:                  title,
		Summary:                summaryOut,
		Opening:                story,
		Narrative:              story,
		Workstreams:            workstreams,
		TopProjects:            topProjects,
		KeyMoments:             highlights,
		ProblemsSolved:         nil,
		FrictionPoints:         nil,
		Learnings:              nil,
		PerformanceReviewNotes: nil,
		NextChapter:            trimList(parsed.NotesForLater),
		Themes:                 themes,
		Evidence:               nil,
		Raw:                    raw,
		Timeline:               timeline,
		Generation:             domain.GenerationInfo{},
	}
}

func (g OllamaJournalGenerator) runTinyDirectJournal(ctx context.Context, modelName string, rangeActivity domain.RangeActivity, weekly domain.WeeklyActivity, prepared preparedInput, repoInventory []RepoInventoryEntry, detStoryType string) (domain.Katha, domain.GenerationStageDiagnostics, domain.StoryCanonicalDiagnostics, error) {
	stageName := "direct:mini"
	systemPrompt := kathaSystemPrompt + "\n\nTiny journal path: minimal evidence (at most two activities or two commits). Write one short_note: exactly one paragraph in \"story\"—no multi-paragraph arc, no recap paragraph, no performance-review tone. Do not invent impact. Lists: prefer 0–2 items each; empty arrays are fine.\n" + KathaFinalWritingToneInstruction
	prepJSON, _ := json.Marshal(prepared)
	inv := RepoInventoryJSONForPrompt(repoInventory, 1800)
	userPrompt := fmt.Sprintf(
		"Date range: %s to %s\nDeterministic storyType: %q\nrepoInventory (every listed repository must appear in story, highlights, or topProjects):\n%s\nPrepared activity (JSON):\n%s\n\nReturn JSON only with keys: title, story, themes, highlights, topProjects, notesForLater.\nRules:\n- story: exactly one paragraph (2–4 short sentences) grounded only in the evidence; do not split into multiple paragraphs; do not repeat the same idea in compressed form at the end.\n- topProjects: strings like \"owner/repo — short note\" for each active repo when multiple repos exist; weave briefly—no checklist tone.\n",
		rangeActivity.Range.From.Format("2006-01-02"),
		rangeActivity.Range.To.Format("2006-01-02"),
		detStoryType,
		inv,
		truncatePrompt(string(prepJSON), stage1PromptMaxChars-900),
	)
	var parsed tinyJournalJSON
	var normPayload domain.NormalizationDiagnostics
	keepAlive := any("0s")
	_, diag, err := g.executeStage(ctx, modelName, stageName, systemPrompt, userPrompt, stage1PromptMaxChars, keepAlive, ollamaStage1Timeout, prepared.ActivitySummary.RepoSize, prepared.ActivitySummary.Total, ollamaCallOpts{Format: ollamaTinyJournalJSONSchema, ThinkFalse: true, Stage1InferenceTight: true}, func(text string) error {
		m, _, exErr := ParseModelJSONObjectFromModelText(text)
		if exErr != nil {
			return exErr
		}
		normPayload = NormalizeKathaPayload(m)
		b, err := json.Marshal(m)
		if err != nil {
			return err
		}
		return json.Unmarshal(b, &parsed)
	})
	if err != nil {
		return domain.Katha{}, diag, domain.StoryCanonicalDiagnostics{}, err
	}
	if NormalizationDiagnosticsSignificant(normPayload) {
		nd := normPayload
		diag.Normalization = &nd
	}
	k := tinyJournalToDomainKatha(parsed, rangeActivity, weekly, prepared)
	knownTiny := make([]string, 0, len(repoInventory))
	for _, e := range repoInventory {
		if strings.TrimSpace(e.RepoName) != "" {
			knownTiny = append(knownTiny, e.RepoName)
		}
	}
	st := strings.TrimSpace(parsed.Story)
	draft := finalStoryDraft{Story: st, Opening: st}
	meta := EvidenceMeta{
		KnownRepos:      knownTiny,
		SelectedCommits: prepared.ActivitySummary.Commits,
		ActivityTotal:   prepared.ActivitySummary.Total,
		UniqueRepoCount: prepared.ActivitySummary.RepoSize,
	}
	sc := ApplyCanonicalStoryToKatha(&k, &draft, detStoryType, meta)
	return k, diag, sc, nil
}

func (g OllamaJournalGenerator) buildSupportingSections(draft *finalStoryDraft, repoInventory []RepoInventoryEntry, synthesis crossRepoSynthesis) bool {
	if draft == nil {
		return false
	}
	var backfill bool
	// 1. topProjects: derive from repoInventory
	if len(draft.TopProjects) == 0 {
		limit := 5
		if len(repoInventory) <= 5 {
			limit = len(repoInventory)
		}
		for i := 0; i < limit; i++ {
			e := repoInventory[i]
			summary := firstNonEmpty(strings.Join(e.StrongestSignals, ", "), "Active development.")
			draft.TopProjects = append(draft.TopProjects, finalTopProject{
				Repo:          e.RepoName,
				Summary:       summary,
				WhyItMatters:  strings.Join(e.DetectedThemes, ", "),
				ActivityCount: e.TotalActivityCount,
				Themes:        e.DetectedThemes,
			})
		}
		if len(repoInventory) > 5 {
			var others []string
			for i := 5; i < len(repoInventory); i++ {
				others = append(others, repoInventory[i].RepoName)
			}
			draft.OtherRepositoriesSummary = &domain.OtherRepositoriesSummary{
				Count:        len(others),
				Repositories: append([]string(nil), others...),
				Summary:      "Smaller updates also appeared across additional repositories in this range.",
			}
		}
		backfill = true
	}

	// 2. highlights: derive from strongest commit messages/themes
	if len(draft.KeyMoments) == 0 {
		for _, e := range repoInventory {
			if len(draft.KeyMoments) >= 3 {
				break
			}
			if len(e.TopCommitMessages) > 0 {
				msg := strings.TrimSpace(normalizeCommitMessage(e.TopCommitMessages[0]))
				if len(msg) >= 4 {
					draft.KeyMoments = append(draft.KeyMoments, fmt.Sprintf("In %s: %s", e.RepoName, msg))
					backfill = true
				}
			}
		}
	}
	if len(draft.KeyMoments) == 0 {
		for _, e := range repoInventory {
			if len(draft.KeyMoments) >= 3 {
				break
			}
			t := firstNonEmpty(strings.Join(e.DetectedThemes, ", "), strings.Join(e.StrongestSignals, ", "))
			t = strings.TrimSpace(t)
			if len(t) >= 3 {
				draft.KeyMoments = append(draft.KeyMoments, fmt.Sprintf("Worked on %s in %s.", t, e.RepoName))
				backfill = true
			}
		}
	}

	// 3. problemsSolved: only include when evidence supports fix/cleanup/refactor/removal/error handling
	if len(draft.ProblemsSolved) == 0 {
		for _, e := range repoInventory {
			if len(draft.ProblemsSolved) >= 3 {
				break
			}
			for _, msg := range e.TopCommitMessages {
				l := strings.ToLower(msg)
				if strings.Contains(l, "fix") || strings.Contains(l, "cleanup") || strings.Contains(l, "refactor") ||
					strings.Contains(l, "remove") || strings.Contains(l, "error") || strings.Contains(l, "handle") {
					m := strings.TrimSpace(normalizeCommitMessage(msg))
					if len(m) > 12 {
						draft.ProblemsSolved = append(draft.ProblemsSolved, fmt.Sprintf("Addressed in %s: %s", e.RepoName, m))
						backfill = true
						break
					}
				}
			}
		}
	}

	// 4. learnings: derive from synthesis or plan if meaningful
	if len(draft.Learnings) == 0 && len(synthesis.Learnings) > 0 {
		draft.Learnings = trimList(synthesis.Learnings)
		backfill = true
	}

	// 5. notesForLater: optional backfill
	if len(draft.NotesForLater) == 0 && len(draft.PerformanceReviewNotes) > 0 {
		draft.NotesForLater = trimList(draft.PerformanceReviewNotes)
		backfill = true
	}

	// 6. nextChapter: infer from synthesis
	if len(draft.NextChapter) == 0 && len(synthesis.NextFocus) > 0 {
		draft.NextChapter = trimList(synthesis.NextFocus)
		backfill = true
	}
	return backfill
}

func (g OllamaJournalGenerator) repairMissingRepoMentions(draft *finalStoryDraft, missing []string) {
	if draft == nil || len(missing) == 0 {
		return
	}
	for _, repo := range missing {
		already := false
		for _, m := range draft.RepoMentions {
			if strings.EqualFold(m.Repo, repo) {
				already = true
				break
			}
		}
		if already {
			continue
		}
		draft.RepoMentions = append(draft.RepoMentions, repoMentionS3{
			Repo:    repo,
			Mention: "Contributed to " + repo + ".",
		})
	}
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
	small := repoEvidenceIsSmall(input)
	systemPrompt := kathaSystemPrompt + "\n\nStage 1: summarize one repository from curated evidence only (commit messages, PR titles, issue titles). Extract evidence only. Do not interpret beyond the provided activity. Return JSON only. Be factual and concrete. No poetic language."
	if small {
		systemPrompt += "\n\nMinimal-evidence mode: at most a handful of signals; keep plainEnglishSummary to 1–2 sentences grounded in those signals only. Arrays may be empty when nothing applies."
	}
	repoJSON, _ := json.Marshal(input)
	rules := "- plainEnglishSummary must reference concrete items from commitMessages, prTitles, or issueTitles when any exist.\n- If commit messages are vague or very few, explicitly say evidence is limited.\n- Do not use phrases like: growth and progress, journey of learning, final stretch, diverse contributors, steady execution, adaptive problem solving, dominant thread, code fragments, event-level shifts, as I reflect.\n- notableChanges: max 5 strings, each traceable to evidence.\n- evidence: copy up to 8 exact strings from input commitMessages when possible.\n- frictionSignals: only when suggested by patterns (retries, fixes, refactors, parsing, setup) in the evidence."
	if small {
		rules = "- Very little activity: plainEnglishSummary is 1–2 sentences naming the repo and what the commit(s)/titles show; if only one commit message exists, quote or paraphrase it.\n- themes: 0–1 short grounded phrases, or empty.\n- notableChanges, problemsSuggestedByActivity, frictionSignals, evidence: use empty arrays if nothing applies; do not invent work.\n- Do not use banned filler phrases (growth and progress, final stretch, as I reflect, etc.)."
	}
	userPrompt := fmt.Sprintf(
		"Date range (overall window): %s to %s\n\nRepository evidence (JSON):\n%s\n\nReturn JSON only:\n{\"repo\":\"%s\",\"plainEnglishSummary\":\"...\",\"themes\":[\"...\"],\"notableChanges\":[\"...\"],\"problemsSuggestedByActivity\":[\"...\"],\"frictionSignals\":[\"...\"],\"evidence\":[\"commit message 1\", \"commit message 2\"]}\nRules:\n%s",
		tr.From.Format("2006-01-02"),
		tr.To.Format("2006-01-02"),
		truncatePrompt(string(repoJSON), stage1PromptMaxChars-512),
		strings.ReplaceAll(input.Repo, `"`, `'`),
		rules,
	)
	stageName := "stage1:" + input.Repo
	evidenceInPrompt := len(input.CommitMessages)
	keepAliveStage1 := any("0s")
	stageCallOpts := ollamaCallOpts{Format: ollamaStage1JSONSchema, ThinkFalse: true, QwenStage1Small: small, Stage1InferenceTight: true}
	var parsed repoInterpretation
	var normPayload domain.NormalizationDiagnostics
	_, diag, err := g.executeStage(ctx, modelName, stageName, systemPrompt, userPrompt, stage1PromptMaxChars, keepAliveStage1, ollamaStage1Timeout, 1, evidenceInPrompt, stageCallOpts, func(text string) error {
		var parseErr error
		parsed, normPayload, parseErr = parseRepoInterpretation(text, debug)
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
	if NormalizationDiagnosticsSignificant(normPayload) {
		nd := normPayload
		diag.Normalization = &nd
	}
	g.cacheMu.Lock()
	g.stage1[cacheKey] = parsed
	g.cacheMu.Unlock()
	return parsed, diag, nil
}

func stage2ModelErrorRecoverable(err error) bool {
	if err == nil {
		return false
	}
	switch classifyGenerationError(err).Code {
	case "timeout", "json_parse_failed", "story_incomplete", "empty_response":
		return true
	default:
		return false
	}
}

func errorIndicatesTimeout(err error) bool {
	return err != nil && classifyGenerationError(err).Code == "timeout"
}

func (g OllamaJournalGenerator) runStage2(ctx context.Context, modelName string, tr domain.TimeRange, prepared preparedInput, interpretations []repoInterpretation, repoInventory []RepoInventoryEntry, detStoryType string, req domain.GenerationRequest) (crossRepoSynthesis, domain.GenerationStageDiagnostics, error) {
	debug := req.Debug
	if req.OnGenerationProgress != nil {
		req.OnGenerationProgress(domain.GenerationProgress{
			Stage:    "synthesis",
			Label:    "Finding themes across your work...",
			Progress: 56,
			Detail:   "",
		})
	}
	systemPrompt := kathaSystemPrompt + "\n\nStage 2 (PLAN ONLY): Return one compact JSON narrative plan. Do not write final story prose, multi-paragraph reasoning, or changelog-style repo lists. Do not invent repositories outside repoInventory. Keep each string short (roughly one clause or one line). The application sets authoritative storyType from inventory—echo the given storyType exactly. Repository coverage belongs in Stage 3 body and cards; the title direction should aim at a single narrative center, not every theme. Return JSON only."
	invJSON := RepoInventoryJSONForPrompt(repoInventory, 1400)
	compactJSON := compactStage2EvidenceJSON(repoInventory, interpretations, 3200)
	recentTitlesJSON, _ := json.Marshal(capStrings(req.RecentTitles, 5, 120))
	supportCap := len(repoInventory)
	if supportCap < 1 {
		supportCap = 1
	}
	if supportCap > 12 {
		supportCap = 12
	}
	userPrompt := fmt.Sprintf(
		"Date range: %s to %s\nDeterministic storyType (echo exactly in JSON storyType field): %q\nrecentTitles (avoid repeating or mimicking):\n%s\nrepoInventory:\n%s\nrepoEvidence (curated per repository):\n%s\n\nReturn JSON ONLY with keys: storyType, mainThread, primaryRepo, supportingRepoMentions, mustMentionRepos, keyEvidence, reflectionAngle, avoidOverstating, titleDirection, titleSeeds.\nLimits: titleSeeds max 5; keyEvidence max 6; avoidOverstating max 3; supportingRepoMentions max %d (one per supporting/minor repo when present); each string short; no paragraphs; no prose outside JSON.\nRules:\n- primaryRepo must match a repoName from repoInventory.\n- mainThread: one or two short sentences naming the spine of the work.\n- mustMentionRepos lists repos that must appear somewhere in the eventual story body or cards (can be all active repos).\n- Banned tone in strings: growth and progress, sprint report voice, pipe-separated title mashups.\n",
		tr.From.Format("2006-01-02"),
		tr.To.Format("2006-01-02"),
		detStoryType,
		string(recentTitlesJSON),
		invJSON,
		compactJSON,
		supportCap,
	)
	stageName := "stage2:synthesis"
	interpEvidence := 0
	for _, it := range interpretations {
		interpEvidence += len(it.Evidence)
	}
	keepAliveStage2 := any("0s")
	var parsed crossRepoSynthesis
	var normPayload domain.NormalizationDiagnostics
	validate := func(text string) error {
		var parseErr error
		parsed, normPayload, parseErr = parseCrossRepoSynthesis(text, debug, repoInventory, interpretations)
		if parseErr != nil {
			return parseErr
		}
		if strings.TrimSpace(parsed.PeriodSummary) == "" {
			return errors.New("missing period summary")
		}
		return nil
	}
	callOpts := ollamaCallOpts{Format: ollamaStage2JSONSchema, ThinkFalse: true, Stage2CompactPlan: true, QwenAllowPrivateReasoning: false}
	text, diag, err := g.executeStage(ctx, modelName, stageName, systemPrompt, userPrompt, stage2PromptMaxChars, keepAliveStage2, ollamaStage2TimeoutPrimary, len(interpretations), interpEvidence, callOpts, validate)
	diag.Stage2InputChars = len(systemPrompt) + diag.PromptCharsBeforeCompact
	if diag.Retried {
		diag.Stage2RetryUsed = true
	}
	if text != "" {
		diag.Stage2OutputChars = len(text)
	}
	if err != nil && errorIndicatesTimeout(err) {
		diag.Stage2TimedOut = true
		userPromptCompact := fmt.Sprintf(
			"Date range: %s to %s\nstoryType (echo): %q\nrecentTitles: %s\nrepoInventory:\n%s\nTOP-REPO-ONLY evidence JSON:\n%s\n\nReturn the SAME compact Stage 2 JSON schema as the full prompt (storyType, mainThread, primaryRepo, supportingRepoMentions, mustMentionRepos, keyEvidence, reflectionAngle, avoidOverstating, titleDirection, titleSeeds). Shorter strings; mainThread one sentence; titleSeeds 3–5 fragments only.\n",
			tr.From.Format("2006-01-02"),
			tr.To.Format("2006-01-02"),
			detStoryType,
			string(recentTitlesJSON),
			RepoInventoryJSONForPrompt(repoInventory, 900),
			compactStage2EvidenceJSONTopRepoOnly(repoInventory, interpretations, 1600),
		)
		text2, diag2, err2 := g.executeStage(ctx, modelName, stageName, systemPrompt, userPromptCompact, stage2PromptMaxChars/2, keepAliveStage2, ollamaStage2TimeoutCompact, len(interpretations), interpEvidence, callOpts, validate)
		mergeStage2Diagnostics(&diag, diag2)
		diag.Stage2CompactedRetryUsed = true
		diag.Stage2InputChars += len(systemPrompt) + diag2.PromptCharsBeforeCompact
		if text2 != "" {
			diag.Stage2OutputChars += len(text2)
		}
		if err2 == nil {
			err = nil
			text = text2
		} else {
			err = err2
			if errorIndicatesTimeout(err2) {
				diag.Stage2TimedOut = true
			}
		}
	}
	if err != nil {
		if stage2ModelErrorRecoverable(err) {
			parsed = deterministicNarrativePlanFromInventory(repoInventory, interpretations, detStoryType)
			applyDeterministicStage2Overrides(repoInventory, detStoryType, &parsed)
			diag.Stage2PlanFallbackUsed = true
			diag.FinalResult = "success"
			diag.ErrorType = ""
			diag.RawError = ""
			diag.ParseError = ""
			diag.ResponseStatus = 200
			return parsed, diag, nil
		}
		return crossRepoSynthesis{}, diag, err
	}
	applyDeterministicStage2Overrides(repoInventory, detStoryType, &parsed)
	if NormalizationDiagnosticsSignificant(normPayload) {
		nd := normPayload
		diag.Normalization = &nd
	}
	return parsed, diag, nil
}

func recordTitleDiagnosticsOnDiag(diag *domain.GenerationStageDiagnostics, raw, final string, recent []string) {
	if diag == nil {
		return
	}
	diag.RawGeneratedTitle = strings.TrimSpace(raw)
	diag.FinalTitle = strings.TrimSpace(final)
	diag.RecentTitlesCompared = len(capStrings(recent, 5, 120))
	diag.TitleLength = len([]rune(diag.FinalTitle))
	diag.TitleWordCount = countTitleWords(diag.FinalTitle)
	diag.TitleRejectedPatterns = rejectedTitlePatterns(raw)
}

func (g OllamaJournalGenerator) resolveChapterTitleReasons(ctx context.Context, modelName string, draft *finalStoryDraft, stage2 crossRepoSynthesis, seed Stage3TitleSeed, recent []string, diag *domain.GenerationStageDiagnostics, titleReasons []string) {
	if diag == nil || len(titleReasons) == 0 {
		return
	}
	before := strings.TrimSpace(draft.Title)
	c1 := deterministicChapterTitleRepair(before, stage2, seed)
	low := strings.ToLower(c1)
	if len(chapterTitleHardRuleFailures(c1, recent)) == 0 && !isGenericTitle(low) && titleHasLetter(c1) {
		draft.Title = truncateRunes(c1, chapterTitleMaxRunes)
		diag.TitleRepairApplied = true
		diag.TitleRepairReason = strings.Join(titleReasons, "; ")
		return
	}
	fixed, miniDiag, err := g.repairStage3TitleChapterJSON(ctx, modelName, before, seed, recent, stage2)
	diag.PromptChars += miniDiag.PromptChars
	diag.DurationMs += miniDiag.DurationMs
	if err == nil && strings.TrimSpace(fixed) != "" {
		diag.RetryCount++
		cand := strings.TrimSpace(fixed)
		draft.Title = truncateRunes(cand, chapterTitleMaxRunes)
		diag.TitleRepairApplied = true
		diag.TitleRepairReason = strings.Join(titleReasons, "; ")
		return
	}
	draft.Title = truncateRunes(truncateChapterTitleWords(firstNonEmpty(c1, before), chapterTitleMaxWordsAbs), chapterTitleMaxRunes)
	diag.TitleRepairApplied = true
	diag.TitleRepairReason = strings.Join(titleReasons, "; ")
}

func (g OllamaJournalGenerator) repairStage3TitleChapterJSON(ctx context.Context, modelName string, badTitle string, seed Stage3TitleSeed, recentTitles []string, stage2 crossRepoSynthesis) (string, domain.GenerationStageDiagnostics, error) {
	seedBytes, _ := json.Marshal(seed)
	recentJSON, _ := json.Marshal(capStrings(recentTitles, 5, 120))
	themes := strings.Join(capStrings(stage2.DominantThemes, 5, 48), ", ")
	pr := strings.TrimSpace(stage2.PrimaryThread.Repo)
	user := fmt.Sprintf(
		"Rewrite only the title. Make it short, specific, and chapter-like. Do not mention every repository. Do not use pipe separators. Do not sound like a Jira summary. Prefer at most %d words and %d characters. Return JSON only: {\"title\":\"...\"}\n\nCurrent bad title: %q\nstoryType: %q\nprimaryRepo: %q\nmainThread: %q\ntitleDirection (plan): %q\nsupporting themes: %s\nrecentTitles: %s\ntitleSeed JSON: %s\n\n%s",
		chapterTitleMaxWordsPref,
		chapterTitleMaxRunes,
		strings.TrimSpace(badTitle),
		strings.TrimSpace(stage2.StoryType),
		pr,
		truncateRunes(strings.TrimSpace(stage2.MainThread), 220),
		truncateRunes(strings.TrimSpace(stage2.TitleDirection), 140),
		themes,
		string(recentJSON),
		string(seedBytes),
		titleRepairExamplesBlock(),
	)
	system := narrativeSystemPrompt(kathaSystemPrompt, "Return one JSON object with only the key title. No markdown or explanations.")
	const reserve = 48
	maxUser := stage3TotalPromptMax - len(system) - reserve
	if maxUser < 320 {
		maxUser = 320
	}
	user = truncatePrompt(user, maxUser)
	start := time.Now()
	res, err := g.callOllama(ctx, modelName, system, user, any("0s"), 42*time.Second, "repair:title_chapter", ollamaCallOpts{Format: ollamaRepairTitleJSONSchema, ThinkFalse: true})
	diag := domain.GenerationStageDiagnostics{
		Stage:                    "stage3:title_chapter_repair",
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
	m, extDiag, exErr := ParseModelJSONObjectFromModelText(res.text)
	if exErr != nil {
		diag.FinalResult = "failed"
		diag.ErrorType = "json_parse_failed"
		diag.ParseError = sanitizeRawError(exErr)
		ApplyJSONExtractionToStageDiagnostics(&diag, res.text, extDiag, "")
		return "", diag, exErr
	}
	norm := NormalizeKathaPayload(m)
	if NormalizationDiagnosticsSignificant(norm) {
		diag.Normalization = &norm
	}
	t := strings.TrimSpace(stringFromAny(m["title"]))
	if t == "" {
		diag.FinalResult = "failed"
		diag.ErrorType = "empty_response"
		return "", diag, errors.New("empty title in chapter title repair response")
	}
	return t, diag, nil
}

func clampFinalStoryDraft(d *finalStoryDraft) {
	if len(d.TopProjects) > 5 {
		d.TopProjects = d.TopProjects[:5]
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
	if len(d.ProblemsSolved) > 2 {
		d.ProblemsSolved = d.ProblemsSolved[:2]
	}
	if len(d.ProblemsSolvedEvidence) > 2 {
		d.ProblemsSolvedEvidence = d.ProblemsSolvedEvidence[:2]
	}
	if len(d.FrictionPoints) > 3 {
		d.FrictionPoints = d.FrictionPoints[:3]
	}
	if len(d.FrictionEvidence) > 3 {
		d.FrictionEvidence = d.FrictionEvidence[:3]
	}
	if len(d.Learnings) > 2 {
		d.Learnings = d.Learnings[:2]
	}
	if len(d.LearningsEvidence) > 2 {
		d.LearningsEvidence = d.LearningsEvidence[:2]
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

func (g OllamaJournalGenerator) repairStage3TitleJSON(ctx context.Context, modelName string, seed Stage3TitleSeed, currentTitle string, recentTitles []string, titleSeeds []string) (string, domain.GenerationStageDiagnostics, error) {
	seedBytes, _ := json.Marshal(seed)
	user := "The title is too generic or conflicts with recent chapters. Create a better theme-based title using titleSeed:\n" + string(seedBytes)
	if len(titleSeeds) > 0 {
		user += "\nPreferred titleSeeds from narrative planning (pick one or improve distinctly): " + strings.Join(capStrings(titleSeeds, 5, 96), ", ")
	}
	if len(recentTitles) > 0 {
		rt, _ := json.Marshal(capStrings(recentTitles, 5, 120))
		user += "\nrecentTitles (do not match exactly; avoid close paraphrase): " + string(rt)
	}
	if strings.TrimSpace(currentTitle) != "" {
		user += "\nCurrent title (replace): " + strings.TrimSpace(currentTitle)
	}
	user += "\nReturn JSON only: {\"title\":\"...\"}"
	system := narrativeSystemPrompt(kathaSystemPrompt, "Return one JSON object with only the key title. No markdown or explanations.")
	const reserve = 48
	maxUser := stage3TotalPromptMax - len(system) - reserve
	if maxUser < 320 {
		maxUser = 320
	}
	user = truncatePrompt(user, maxUser)
	start := time.Now()
	res, err := g.callOllama(ctx, modelName, system, user, any("0s"), 45*time.Second, "repair:title", ollamaCallOpts{Format: ollamaRepairTitleJSONSchema, ThinkFalse: true})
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
	m, extDiag, exErr := ParseModelJSONObjectFromModelText(res.text)
	if exErr != nil {
		diag.FinalResult = "failed"
		diag.ErrorType = "json_parse_failed"
		diag.ParseError = sanitizeRawError(exErr)
		ApplyJSONExtractionToStageDiagnostics(&diag, res.text, extDiag, "")
		return "", diag, exErr
	}
	norm := NormalizeKathaPayload(m)
	if NormalizationDiagnosticsSignificant(norm) {
		diag.Normalization = &norm
	}
	t := strings.TrimSpace(stringFromAny(m["title"]))
	if t == "" {
		diag.FinalResult = "failed"
		diag.ErrorType = "empty_response"
		return "", diag, errors.New("empty title in title repair response")
	}
	return t, diag, nil
}

func (g OllamaJournalGenerator) repairStage3StoryHookJSON(ctx context.Context, modelName string, seed StoryHookSeed, currentHook string, validationIssues string, contextJSON []byte) (string, domain.GenerationStageDiagnostics, error) {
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
	system := narrativeSystemPrompt(kathaSystemPrompt, "Return one JSON object with only the key storyHook. No markdown or explanations.")
	const reserve = 48
	maxUser := stage3TotalPromptMax - len(system) - reserve
	if maxUser < 400 {
		maxUser = 400
	}
	user = truncatePrompt(user, maxUser)
	start := time.Now()
	res, err := g.callOllama(ctx, modelName, system, user, any("0s"), 60*time.Second, "repair:storyHook", ollamaCallOpts{Format: ollamaRepairStoryHookJSONSchema, ThinkFalse: true})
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
	m, extDiag, exErr := ParseModelJSONObjectFromModelText(res.text)
	if exErr != nil {
		diag.FinalResult = "failed"
		diag.ErrorType = "json_parse_failed"
		diag.ParseError = sanitizeRawError(exErr)
		ApplyJSONExtractionToStageDiagnostics(&diag, res.text, extDiag, "")
		return "", diag, exErr
	}
	norm := NormalizeKathaPayload(m)
	if NormalizationDiagnosticsSignificant(norm) {
		diag.Normalization = &norm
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

func (g OllamaJournalGenerator) repairStage3StoryReflectionJSON(ctx context.Context, modelName string, current string, validationIssues string, contextJSON []byte) (string, domain.GenerationStageDiagnostics, error) {
	refBytes := contextJSON
	if len(refBytes) > 2400 {
		refBytes = append([]byte(nil), contextJSON[:2400]...)
	}
	user := "storyReflection failed validation.\nIssues:\n" + strings.TrimSpace(validationIssues) +
		"\n\nCurrent storyReflection (replace entirely):\n" + strings.TrimSpace(current) +
		"\n\nContext (distilled JSON, trimmed):\n" + string(refBytes) +
		"\n\nReturn JSON only: {\"storyReflection\":\"...\"}"
	system := narrativeSystemPrompt(kathaSystemPrompt, "Return one JSON object with only the key storyReflection. Insight or tension—not a recap of storyHook or storyExecution. No markdown or explanations.")
	const reserve = 48
	maxUser := stage3TotalPromptMax - len(system) - reserve
	if maxUser < 400 {
		maxUser = 400
	}
	user = truncatePrompt(user, maxUser)
	start := time.Now()
	res, err := g.callOllama(ctx, modelName, system, user, any("0s"), 60*time.Second, "repair:storyReflection", ollamaCallOpts{Format: ollamaRepairStoryReflectionJSONSchema, ThinkFalse: true})
	diag := domain.GenerationStageDiagnostics{
		Stage:                    "stage3:storyReflection_repair",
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
	m, extDiag, exErr := ParseModelJSONObjectFromModelText(res.text)
	if exErr != nil {
		diag.FinalResult = "failed"
		diag.ErrorType = "json_parse_failed"
		diag.ParseError = sanitizeRawError(exErr)
		ApplyJSONExtractionToStageDiagnostics(&diag, res.text, extDiag, "")
		return "", diag, exErr
	}
	norm := NormalizeKathaPayload(m)
	if NormalizationDiagnosticsSignificant(norm) {
		diag.Normalization = &norm
	}
	refl, _ := splitAnchoredField(m["storyReflection"])
	refl = strings.TrimSpace(refl)
	if refl == "" {
		diag.FinalResult = "failed"
		diag.ErrorType = "empty_response"
		return "", diag, errors.New("empty storyReflection in repair response")
	}
	return refl, diag, nil
}

func (g OllamaJournalGenerator) repairStage3StoryMeaningJSON(ctx context.Context, modelName string, current string, validationIssues string, contextJSON []byte) (string, domain.GenerationStageDiagnostics, error) {
	refBytes := contextJSON
	if len(refBytes) > 2400 {
		refBytes = append([]byte(nil), contextJSON[:2400]...)
	}
	user := "storyMeaning failed validation.\nIssues:\n" + strings.TrimSpace(validationIssues) +
		"\n\nCurrent storyMeaning (replace entirely):\n" + strings.TrimSpace(current) +
		"\n\nContext (distilled JSON, trimmed):\n" + string(refBytes) +
		"\n\nReturn JSON only: {\"storyMeaning\":\"...\"}"
	system := narrativeSystemPrompt(kathaSystemPrompt, "Return one JSON object with only the key storyMeaning. Forward intent or takeaway—not a recap of storyReflection. No markdown or explanations.")
	const reserve = 48
	maxUser := stage3TotalPromptMax - len(system) - reserve
	if maxUser < 400 {
		maxUser = 400
	}
	user = truncatePrompt(user, maxUser)
	start := time.Now()
	res, err := g.callOllama(ctx, modelName, system, user, any("0s"), 60*time.Second, "repair:storyMeaning", ollamaCallOpts{Format: ollamaRepairStoryMeaningJSONSchema, ThinkFalse: true})
	diag := domain.GenerationStageDiagnostics{
		Stage:                    "stage3:storyMeaning_repair",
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
	m, extDiag, exErr := ParseModelJSONObjectFromModelText(res.text)
	if exErr != nil {
		diag.FinalResult = "failed"
		diag.ErrorType = "json_parse_failed"
		diag.ParseError = sanitizeRawError(exErr)
		ApplyJSONExtractionToStageDiagnostics(&diag, res.text, extDiag, "")
		return "", diag, exErr
	}
	norm := NormalizeKathaPayload(m)
	if NormalizationDiagnosticsSignificant(norm) {
		diag.Normalization = &norm
	}
	mean, _ := splitAnchoredField(m["storyMeaning"])
	mean = strings.TrimSpace(mean)
	if mean == "" {
		diag.FinalResult = "failed"
		diag.ErrorType = "empty_response"
		return "", diag, errors.New("empty storyMeaning in repair response")
	}
	return mean, diag, nil
}

func appendStage3ExtraReasons(d finalStoryDraft, repoInventory []RepoInventoryEntry, req domain.GenerationRequest) []string {
	var extra []string
	extra = append(extra, missingRepoCoverageReasons(repoInventory, d)...)
	if r := titleExactRecentConflict(d.Title, req.RecentTitles); r != "" {
		extra = append(extra, r)
	}
	if r := genericTitleRepairReason(d.Title); r != "" {
		extra = append(extra, r)
	}
	extra = append(extra, chapterTitleHardRuleFailures(d.Title, req.RecentTitles)...)
	extra = append(extra, titleKnownRepoLaundryListFailures(d.Title, RepoNamesFromInventory(repoInventory))...)
	return extra
}

// stage3ActionableWithExtras returns validation issues that may trigger repair or failure (excludes warnings).
func stage3ActionableWithExtras(d finalStoryDraft, activityTotal int, knownRepos []string, hints StoryQualityHints, repoInventory []RepoInventoryEntry, req domain.GenerationRequest) ([]string, StoryValidationResult) {
	vr := validateStoryQuality(d, activityTotal, knownRepos, hints)
	out := append([]string(nil), vr.ActionableReasons()...)
	out = append(out, appendStage3ExtraReasons(d, repoInventory, req)...)
	return out, vr
}

func draftHasNonEmptyLine(ss []string) bool {
	for _, s := range ss {
		if strings.TrimSpace(s) != "" {
			return true
		}
	}
	return false
}

// optionalSupportingSectionsMeta lists which optional cards would render vs stay hidden (developer diagnostics).
func optionalSupportingSectionsMeta(d finalStoryDraft) (hidden, missing, rendered []string) {
	add := func(name string, ok bool) {
		if ok {
			rendered = append(rendered, name)
		} else {
			hidden = append(hidden, name)
			missing = append(missing, name)
		}
	}
	add("highlights", draftHasNonEmptyLine(d.KeyMoments))
	notesOK := draftHasNonEmptyLine(d.NotesForLater) || draftHasNonEmptyLine(d.PerformanceReviewNotes)
	add("notesForLater", notesOK)
	add("problemsSolved", draftHasNonEmptyLine(d.ProblemsSolved))
	add("learnings", draftHasNonEmptyLine(d.Learnings))
	add("frictionPoints", draftHasNonEmptyLine(d.FrictionPoints))
	add("nextChapter", draftHasNonEmptyLine(d.NextChapter))
	return hidden, missing, rendered
}

func applyStage3ValidationDiagnostics(stage *domain.GenerationStageDiagnostics, vr StoryValidationResult, d finalStoryDraft, knownRepos []string, optionalBackfill bool, successWithWarnings bool, repairDbg *domain.Stage3ValidationDebug) {
	if stage == nil {
		return
	}
	stage.FatalErrors = append([]string(nil), vr.FatalErrors...)
	stage.RepairableIssues = append([]string(nil), vr.RepairableIssues...)
	stage.Warnings = append([]string(nil), vr.Warnings...)
	stage.OptionalBackfillApplied = optionalBackfill
	hidden, missing, rendered := optionalSupportingSectionsMeta(d)
	stage.HiddenOptionalSections = hidden
	stage.MissingOptionalSections = missing
	stage.FinalRenderedSections = rendered
	stage.CoreStoryValid = !vr.HasFatal()
	stage.GenerationSucceededWithWarnings = successWithWarnings && len(vr.Warnings) > 0

	dbg := domain.Stage3ValidationDebug{
		AllowedRepositories: append([]string(nil), knownRepos...),
	}
	if repairDbg != nil {
		dbg.SyntheticRollupsDetected = append([]string(nil), repairDbg.SyntheticRollupsDetected...)
		dbg.MovedSyntheticRollupsToSummary = repairDbg.MovedSyntheticRollupsToSummary
		dbg.TopProjectsCount = repairDbg.TopProjectsCount
		dbg.OtherRepositoriesSummaryCount = repairDbg.OtherRepositoriesSummaryCount
	}
	for _, tp := range d.TopProjects {
		if r := strings.TrimSpace(tp.Repo); r != "" {
			dbg.TopProjectsReturned = append(dbg.TopProjectsReturned, r)
		}
	}
	dbg.InvalidTopProjects = append([]string(nil), unknownTopProjectRepos(d.TopProjects, knownRepos)...)
	dbg.FatalErrors = append([]string(nil), vr.FatalErrors...)
	dbg.OptionalWarnings = append([]string(nil), vr.Warnings...)
	stage.Stage3ValidationDebug = &dbg
}

func (g OllamaJournalGenerator) tryRepairReflectionAndMeaningOnly(
	ctx context.Context,
	modelName string,
	draft *finalStoryDraft,
	prepared preparedInput,
	stage1 []repoInterpretation,
	stage2 crossRepoSynthesis,
	activityTotal int,
	knownRepos []string,
	hints StoryQualityHints,
	userBudget int,
	diag *domain.GenerationStageDiagnostics,
	reasons []string,
) []string {
	if len(reasons) == 0 || !reasonsAreOnlyReflectionOrMeaningFailures(reasons) {
		return reasons
	}
	refMini, _, _, _, _ := compactStage3PayloadForBudget(prepared, stage1, stage2, min(1800, userBudget-1400))
	hasRefl := false
	hasMean := false
	for _, r := range reasons {
		if r == reasonStoryReflectionInsight {
			hasRefl = true
		}
		if r == reasonStoryMeaningTakeaway {
			hasMean = true
		}
	}
	if hasRefl {
		issues := strings.Join(reasons, "\n")
		fixed, miniDiag, errR := g.repairStage3StoryReflectionJSON(ctx, modelName, draft.StoryReflection, issues, refMini)
		diag.PromptChars += miniDiag.PromptChars
		diag.DurationMs += miniDiag.DurationMs
		if errR == nil && strings.TrimSpace(fixed) != "" {
			diag.Retried = true
			diag.RetryCount++
			draft.StoryReflection = strings.TrimSpace(fixed)
			clampFinalStoryDraft(draft)
			finalNarrativeSanitize(draft, stage2, prepared, knownRepos, hints)
			reasons = validateStoryQuality(*draft, activityTotal, knownRepos, hints).ActionableReasons()
		}
	}
	if hasMean {
		if !reasonsAreOnlyReflectionOrMeaningFailures(reasons) {
			return reasons
		}
		stillMean := false
		for _, r := range reasons {
			if r == reasonStoryMeaningTakeaway {
				stillMean = true
				break
			}
		}
		if !stillMean {
			return reasons
		}
		issues := strings.Join(reasons, "\n")
		fixedM, miniDiagM, errM := g.repairStage3StoryMeaningJSON(ctx, modelName, draft.StoryMeaning, issues, refMini)
		diag.PromptChars += miniDiagM.PromptChars
		diag.DurationMs += miniDiagM.DurationMs
		if errM == nil && strings.TrimSpace(fixedM) != "" {
			diag.Retried = true
			diag.RetryCount++
			draft.StoryMeaning = strings.TrimSpace(fixedM)
			clampFinalStoryDraft(draft)
			finalNarrativeSanitize(draft, stage2, prepared, knownRepos, hints)
			reasons = validateStoryQuality(*draft, activityTotal, knownRepos, hints).ActionableReasons()
		}
	}
	return reasons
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
) []string {
	if len(reasons) == 0 || !reasonsAreOnlyStoryHookReasons(reasons) || strings.TrimSpace(hookSeed.PrimaryRepo) == "" {
		return reasons
	}
	refMini, _, _, _, _ := compactStage3PayloadForBudget(prepared, stage1, stage2, min(1800, userBudget-1400))
	fixed, miniDiag, errHook := g.repairStage3StoryHookJSON(ctx, modelName, hookSeed, draft.StoryHook, strings.Join(reasons, "\n"), refMini)
	diag.PromptChars += miniDiag.PromptChars
	diag.DurationMs += miniDiag.DurationMs
	if errHook == nil && strings.TrimSpace(fixed) != "" {
		diag.Retried = true
		diag.RetryCount++
		draft.StoryHook = strings.TrimSpace(fixed)
		clampFinalStoryDraft(draft)
		finalNarrativeSanitize(draft, stage2, prepared, knownRepos, hints)
		reasons = validateStoryQuality(*draft, activityTotal, knownRepos, hints).ActionableReasons()
	}
	if len(reasons) > 0 && reasonsAreOnlyStoryHookReasons(reasons) {
		if det := DeterministicStoryHookFromSeed(hookSeed); det != "" {
			draft.StoryHook = det
			clampFinalStoryDraft(draft)
			finalNarrativeSanitize(draft, stage2, prepared, knownRepos, hints)
			reasons = validateStoryQuality(*draft, activityTotal, knownRepos, hints).ActionableReasons()
		}
	}
	return reasons
}

func (g OllamaJournalGenerator) ensureStage3Title(ctx context.Context, modelName string, draft *finalStoryDraft, seed Stage3TitleSeed, stage3Diag *domain.GenerationStageDiagnostics, recentTitles []string, titleSeeds []string) error {
	t := strings.TrimSpace(draft.Title)
	low := strings.ToLower(t)
	needs := t == "" || isGenericTitle(low)
	if !needs {
		draft.Title = truncateRunes(t, chapterTitleMaxRunes)
		return nil
	}
	if seed.hasMaterial() {
		if det := DeterministicTitleFromSeed(seed); det != "" {
			draft.Title = truncateRunes(strings.TrimSpace(det), chapterTitleMaxRunes)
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
	title2, miniDiag, err := g.repairStage3TitleJSON(ctx, modelName, seed, draft.Title, recentTitles, titleSeeds)
	stage3Diag.PromptChars += miniDiag.PromptChars
	stage3Diag.DurationMs += miniDiag.DurationMs
	if err == nil && strings.TrimSpace(title2) != "" {
		stage3Diag.RetryCount++
		cand := strings.TrimSpace(title2)
		if !isGenericTitle(strings.ToLower(cand)) {
			draft.Title = truncateRunes(cand, chapterTitleMaxRunes)
			return nil
		}
	}
	if det := DeterministicTitleFromSeed(seed); det != "" {
		draft.Title = truncateRunes(strings.TrimSpace(det), chapterTitleMaxRunes)
		return nil
	}
	if strings.TrimSpace(draft.Title) == "" {
		return errors.New("could not produce a concrete title")
	}
	return nil
}

func (g OllamaJournalGenerator) runStage3(ctx context.Context, modelName string, tr domain.TimeRange, stage1 []repoInterpretation, stage2 crossRepoSynthesis, prepared preparedInput, req domain.GenerationRequest, knownRepos []string, repoInventory []RepoInventoryEntry, detStoryType string) (finalStoryDraft, domain.GenerationStageDiagnostics, string, []string, json.RawMessage, error) {
	debug := req.Debug
	if req.OnGenerationProgress != nil {
		req.OnGenerationProgress(domain.GenerationProgress{
			Stage:    "final_story",
			Label:    "Writing your Katha...",
			Progress: 72,
			Detail:   "",
		})
	}
	shortNote := synthesisIsShortNote(stage2)
	var systemPrompt string
	if shortNote {
		systemPrompt = narrativeSystemPrompt(kathaSystemPrompt, "Stage 3 (short_note): One JSON object from titleSeed + distilled context + narrativePlan. Return storyParagraphs as the only main story body: exactly one string (2–4 sentences). Do not return opening, summary, narrativeSummary, storyHook, storyReflection, or storyMeaning. The application renders storyParagraphs as the chapter body. Ground repo names in topRepositories or repoMentions.")
	} else if strings.EqualFold(strings.TrimSpace(stage2.StoryType), StoryTypeMultiRepoChapter) {
		systemPrompt = narrativeSystemPrompt(kathaSystemPrompt, "Stage 3 (multi_repo_chapter): One JSON object from titleSeed + distilled context + narrativePlan. Return storyParagraphs as the only main story body (2–4 paragraphs). Do not return opening, summary, narrativeSummary, storyHook, storyReflection, or storyMeaning. Follow the narrative plan: main thread, supporting repos, reflection/next when evidence supports it. Every repository in allReposAccountedFor must appear in storyParagraphs or repoMentions. topProjects: at most 5 objects; each repo must exactly match an allowedRepositories path from evidenceConstraints—never use synthetic labels like \"Other repositories\". If more than five repositories had activity, add otherRepositoriesSummary with count, repositories (full paths), and one short summary line. Title: short, clever, thematic—never a checklist of repo names or pipe-separated themes.")
	} else {
		systemPrompt = narrativeSystemPrompt(kathaSystemPrompt, "Stage 3 (focused_chapter): One JSON object from titleSeed + distilled context + narrativePlan. Return storyParagraphs as the only main story body. Do not return opening, summary, narrativeSummary, storyHook, storyReflection, or storyMeaning. Deepen a single repository arc when evidence supports it.")
	}

	titleSeed := BuildStage3TitleSeed(stage2, prepared)
	openingSeed := BuildStage3OpeningSeed(stage2, prepared)
	hookSeed := BuildStoryHookSeed(prepared, stage2, repoInventory)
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
	if plan := formatStage2PlanForStage3(stage2); plan != "" {
		header += plan + "\n"
	}
	header += "context:\n"

	const reserve = 80
	userBudget := stage3TotalPromptMax - len(systemPrompt) - reserve
	if userBudget < 1200 {
		userBudget = 1200
	}
	var schema string
	var stage3Format any
	if shortNote {
		schema = stage3SchemaShortNote
		stage3Format = ollamaStage3ShortNoteJSONSchema
	} else {
		schema = stage3SchemaCompact
		stage3Format = ollamaStage3JSONSchema
	}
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
	stage3NarrativeClose := "\n\n" + KathaFinalWritingToneInstruction + "\n\nNarrative discipline: use the narrative plan. Do not invent a new structure. Each storyParagraphs entry is one paragraph. Paragraph roles when you have room: (1) what happened, (2) why it mattered, (3) what changed or what comes next. Do not write a second paragraph that summarizes the first. If there is not enough evidence for another paragraph, stop.\n\nEvery repository listed in allReposAccountedFor must appear in storyParagraphs or repoMentions. Do not invent equal importance. Do not omit a repository that had activity.\n\nGenerate candidate titles internally; pick the one most specific and least similar to recentTitles; return only the chosen title in JSON title field."
	if shortNote {
		stage3NarrativeClose = "\n\n" + KathaFinalWritingToneInstruction + "\n\nshort_note: follow narrativePlan only. storyParagraphs must contain exactly one paragraph (2–4 sentences). Mention every repository from allReposAccountedFor at least once in storyParagraphs or repoMentions.\n\nTitle: pick the most specific title; avoid repeating recentTitles."
	}
	baseUserPrompt = truncatePrompt(baseUserPrompt+stage3NarrativeClose, max(480, stage3TotalPromptMax-len(systemPrompt)-reserve))
	combined := len(systemPrompt) + len(baseUserPrompt)
	log.Printf("katha ollama stage3:story combined prompt chars=%d (cap=%d)", combined, stage3TotalPromptMax)

	stageName := "stage3:story"
	keepAliveStage3 := any("0s")
	var stage3SchemaNormalized bool
	var stage3PayloadNorm domain.NormalizationDiagnostics
	raw, diag, err := g.executeStage(ctx, modelName, stageName, systemPrompt, baseUserPrompt, userBudget, keepAliveStage3, ollamaStage3Timeout, topRepoCount, evCount, ollamaCallOpts{Format: stage3Format, ThinkFalse: true, Stage3Narrative: true, QwenAllowPrivateReasoning: true}, func(text string) error {
		_, schemaNorm, payloadNorm, parseErr := parseModelOutput(text, debug, shortNote)
		stage3PayloadNorm = payloadNorm
		if parseErr != nil {
			return parseErr
		}
		stage3SchemaNormalized = schemaNorm
		return nil
	})
	diag.PromptChars += len(systemPrompt)
	diag.PromptCharsBeforeCompact += len(systemPrompt)
	diag.PromptCharsAfterCompact += len(systemPrompt)
	if err != nil {
		return finalStoryDraft{}, diag, "", nil, nil, err
	}
	if NormalizationDiagnosticsSignificant(stage3PayloadNorm) {
		nd := stage3PayloadNorm
		diag.Normalization = &nd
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
	var tpRepair *domain.Stage3ValidationDebug
	parsed, _, _, err := parseModelOutput(raw, debug, shortNote)
	if err != nil {
		return finalStoryDraft{}, diag, "", nil, nil, err
	}
	activityTotal := prepared.ActivitySummary.Total
	if !storyBeatsComplete(&parsed) {
		openBase := strings.TrimSpace(parsed.Opening)
		if openBase == "" {
			openBase = joinParagraphBlocks(trimParagraphList(parsed.StoryParagraphs))
		}
		patched := patchOpeningIfThin(openBase, stage2, prepared, activityTotal)
		parsed.Opening = patched
		if len(trimParagraphList(parsed.StoryParagraphs)) > 0 {
			parsed.StoryParagraphs = trimParagraphList(splitParagraphBlocks(patched))
		}
	}
	patchThinProblemsSolvedFromCommits(&parsed, prepared, activityTotal, hints, len(knownRepos))
	RepairStoryBeatLongSentences(&parsed)
	clampFinalStoryDraft(&parsed)
	finalNarrativeSanitize(&parsed, stage2, prepared, knownRepos, hints)
	if err := g.ensureStage3Title(ctx, modelName, &parsed, titleSeed, &diag, req.RecentTitles, stage2.TitleSeeds); err != nil {
		return finalStoryDraft{}, diag, "failed", []string{err.Error()}, nil, &GenerationError{
			Code:   "quality_check_failed",
			Reason: err.Error(),
			Cause:  err,
		}
	}
	rawGeneratedTitle := strings.TrimSpace(parsed.Title)
	for pass := 0; pass < 3; pass++ {
		var tit []string
		tit = append(tit, chapterTitleHardRuleFailures(parsed.Title, req.RecentTitles)...)
		if r := titleExactRecentConflict(parsed.Title, req.RecentTitles); r != "" {
			tit = append(tit, r)
		}
		if r := genericTitleRepairReason(parsed.Title); r != "" {
			tit = append(tit, r)
		}
		if len(tit) == 0 {
			break
		}
		g.resolveChapterTitleReasons(ctx, modelName, &parsed, stage2, titleSeed, req.RecentTitles, &diag, tit)
		clampFinalStoryDraft(&parsed)
		finalNarrativeSanitize(&parsed, stage2, prepared, knownRepos, hints)
	}
	recordTitleDiagnosticsOnDiag(&diag, rawGeneratedTitle, strings.TrimSpace(parsed.Title), req.RecentTitles)
	applySoftPhraseSoftening(&parsed)

	optionalBackfillApplied := g.buildSupportingSections(&parsed, repoInventory, stage2)
	tpRepair = repairTopProjectsRollup(&parsed, "", knownRepos, repoInventory)

	missBefore := missingReposInDraft(repoInventory, parsed)

	coverageRepairApplied := false
	actionable, vr := stage3ActionableWithExtras(parsed, activityTotal, knownRepos, hints, repoInventory, req)
	actionable = g.tryRepairStoryHookOnly(ctx, modelName, &parsed, hookSeed, prepared, stage1, stage2, activityTotal, knownRepos, hints, userBudget, &diag, actionable)
	actionable, vr = stage3ActionableWithExtras(parsed, activityTotal, knownRepos, hints, repoInventory, req)
	actionable = g.tryRepairReflectionAndMeaningOnly(ctx, modelName, &parsed, prepared, stage1, stage2, activityTotal, knownRepos, hints, userBudget, &diag, actionable)
	actionable, vr = stage3ActionableWithExtras(parsed, activityTotal, knownRepos, hints, repoInventory, req)
	_, nonTitleActionable := splitTitleRepairReasons(actionable)

	if vr.HasFatal() || len(nonTitleActionable) > 0 {
		coverageRepairApplied = len(missingRepoCoverageReasons(repoInventory, parsed)) > 0
		refBytes, _, _, _, _ := compactStage3PayloadForBudget(prepared, stage1, stage2, min(2400, userBudget-1200))
		prevSnip := strings.TrimSpace(raw)
		if len(prevSnip) > 4500 {
			prevSnip = prevSnip[:4500] + "\n...[truncated previous JSON]"
		}
		repairUser := "The previous JSON failed quality validation.\n\n" +
			"Validation issues (repair these; keep valid fields unchanged):\n- " +
			strings.Join(vr.All(), "\n- ") +
			"\n\nRepositories that must appear somewhere in the output (name each naturally; do not invent others): " + strings.Join(RepoNamesFromInventory(repoInventory), ", ") + "." +
			"\n\nRepair only the fields tied to those issues; keep all other fields semantically stable." +
			"\n\ntitleSeed: " + titleSeed.TitleSeedJSON() +
			"\n\nOpening seed:\n" + openingSeed +
			"\n\nstoryHookSeed: " + hookSeed.StoryHookSeedJSON() +
			fmt.Sprintf("\nstoryHookConstraint: first sentence of storyHook must include exact primary repository string %q and a theme from storyHookSeed.themes.", strings.TrimSpace(hookSeed.PrimaryRepo)) +
			"\n\nDistilled context (JSON):\n" + string(refBytes) +
			"\n\nPrevious JSON (return the FULL corrected single JSON object only, same flat schema, no markdown):\n" + prevSnip +
			"\n\n" + truncateRunes(strings.TrimSpace(FormatStage3EvidenceConstraints(knownRepos, prepared, stage2)), 1100) +
			"\n\n" + KathaFinalWritingToneInstruction +
			"\n\nRules: meet required counts from evidenceConstraints; topProjects at most 5 entries, each repo an exact allowedRepositories path (no synthetic rollup labels); use otherRepositoriesSummary for overflow repos; title short and thematic; arrays of strings only; storyHook names real repo or work area; storyExecution is concrete work only; storyReflection and storyMeaning must not recap earlier beats; each beat is one paragraph (no embedded blank lines), 2–3 sentences, sentences roughly 25–35 words (avoid >45 word chains); keyMoments at most 3 items; problemsSolved at most 2 items; learnings at most 2 items; other string list fields at most 3 items — extra detail in storyReflection/storyMeaning; no trailing commas; no text after the closing brace."
		repairSystem := narrativeSystemPrompt(kathaSystemPrompt, "Repair task: output one corrected JSON object only. Same schema as Stage 3 (see rules in previous user message).")
		repairAllow := stage3TotalPromptMax - len(repairSystem) - reserve
		if repairAllow < 1200 {
			repairAllow = 1200
		}
		repairPrompt := truncatePrompt(repairUser, repairAllow)
		diag.Retried = true
		diag.RetryCount++
		retryStart := time.Now()
		res2, err2 := g.callOllama(ctx, modelName, repairSystem, repairPrompt, keepAliveStage3, ollamaStage3Timeout, "stage3:repair", ollamaCallOpts{Format: stage3Format, ThinkFalse: true})
		diag.DurationMs += time.Since(retryStart).Milliseconds()
		diag.PromptChars += len(repairSystem) + len(repairPrompt)
		diag.ResponseStatus = res2.status
		if err2 != nil {
			return finalStoryDraft{}, diag, "", nil, nil, classifyGenerationError(err2)
		}
		parsed2, normRepair, normRepairPayload, perr := parseModelOutput(res2.text, debug, shortNote)
		if perr != nil {
			code := "json_parse_failed"
			if isStoryIncompleteError(perr) {
				code = "story_incomplete"
				if se := storyIncompleteContractFromError(perr); se != nil {
					diag.StoryIncompleteContract = se
				}
			}
			diag.ErrorType = code
			diag.ParseError = sanitizeRawError(perr)
			return finalStoryDraft{}, diag, "", nil, nil, &GenerationError{Code: code, Reason: "Response format invalid.", Cause: perr}
		}
		if normRepair {
			diag.SchemaRecovery = "schema_normalization_needed"
		}
		if NormalizationDiagnosticsSignificant(normRepairPayload) {
			nd := normRepairPayload
			diag.Normalization = &nd
		}
		if !storyBeatsComplete(&parsed2) {
			openBase := strings.TrimSpace(parsed2.Opening)
			if openBase == "" {
				openBase = joinParagraphBlocks(trimParagraphList(parsed2.StoryParagraphs))
			}
			patched := patchOpeningIfThin(openBase, stage2, prepared, activityTotal)
			parsed2.Opening = patched
			if len(trimParagraphList(parsed2.StoryParagraphs)) > 0 {
				parsed2.StoryParagraphs = trimParagraphList(splitParagraphBlocks(patched))
			}
		}
		patchThinProblemsSolvedFromCommits(&parsed2, prepared, activityTotal, hints, len(knownRepos))
		RepairStoryBeatLongSentences(&parsed2)
		clampFinalStoryDraft(&parsed2)
		finalNarrativeSanitize(&parsed2, stage2, prepared, knownRepos, hints)
		if err := g.ensureStage3Title(ctx, modelName, &parsed2, titleSeed, &diag, req.RecentTitles, stage2.TitleSeeds); err != nil {
			return finalStoryDraft{}, diag, "failed", []string{err.Error()}, nil, &GenerationError{
				Code:   "quality_check_failed",
				Reason: err.Error(),
				Cause:  err,
			}
		}
		rawGeneratedTitle2 := strings.TrimSpace(parsed2.Title)
		for pass := 0; pass < 3; pass++ {
			var tit []string
			tit = append(tit, chapterTitleHardRuleFailures(parsed2.Title, req.RecentTitles)...)
			if r := titleExactRecentConflict(parsed2.Title, req.RecentTitles); r != "" {
				tit = append(tit, r)
			}
			if r := genericTitleRepairReason(parsed2.Title); r != "" {
				tit = append(tit, r)
			}
			if len(tit) == 0 {
				break
			}
			g.resolveChapterTitleReasons(ctx, modelName, &parsed2, stage2, titleSeed, req.RecentTitles, &diag, tit)
			clampFinalStoryDraft(&parsed2)
			finalNarrativeSanitize(&parsed2, stage2, prepared, knownRepos, hints)
		}
		recordTitleDiagnosticsOnDiag(&diag, rawGeneratedTitle2, strings.TrimSpace(parsed2.Title), req.RecentTitles)
		applySoftPhraseSoftening(&parsed2)
		if b2 := g.buildSupportingSections(&parsed2, repoInventory, stage2); b2 {
			optionalBackfillApplied = true
		}
		tpRepair = repairTopProjectsRollup(&parsed2, "", knownRepos, repoInventory)
		actionable2, vr2 := stage3ActionableWithExtras(parsed2, activityTotal, knownRepos, hints, repoInventory, req)
		actionable2 = g.tryRepairStoryHookOnly(ctx, modelName, &parsed2, hookSeed, prepared, stage1, stage2, activityTotal, knownRepos, hints, userBudget, &diag, actionable2)
		actionable2, vr2 = stage3ActionableWithExtras(parsed2, activityTotal, knownRepos, hints, repoInventory, req)
		actionable2 = g.tryRepairReflectionAndMeaningOnly(ctx, modelName, &parsed2, prepared, stage1, stage2, activityTotal, knownRepos, hints, userBudget, &diag, actionable2)
		actionable2, vr2 = stage3ActionableWithExtras(parsed2, activityTotal, knownRepos, hints, repoInventory, req)
		FinalizeSupportingCards(&parsed2, stage2, repoInventory, prepared, hints)
		clampFinalStoryDraft(&parsed2)
		_, nonTitle2 := splitTitleRepairReasons(actionable2)
		if len(nonTitle2) > 0 {
			if reasonsAreOnlyNarrativeEchoReasons(actionable2) {
				narrativeEchoFallback(&parsed2, stage2, prepared, knownRepos, hints)
				FinalizeSupportingCards(&parsed2, stage2, repoInventory, prepared, hints)
				clampFinalStoryDraft(&parsed2)
				actionable3, vr3 := stage3ActionableWithExtras(parsed2, activityTotal, knownRepos, hints, repoInventory, req)
				_, nonTitle3 := splitTitleRepairReasons(actionable3)
				if !vr3.HasFatal() && len(nonTitle3) == 0 {
					finalNarrativeSanitize(&parsed2, stage2, prepared, knownRepos, hints)
					diag.FinalResult = "success"
					tpRepair = repairTopProjectsRollup(&parsed2, "", knownRepos, repoInventory)
					_, vr3b := stage3ActionableWithExtras(parsed2, activityTotal, knownRepos, hints, repoInventory, req)
					applyStage3ValidationDiagnostics(&diag, vr3b, parsed2, knownRepos, optionalBackfillApplied, true, tpRepair)
					narrTrace := BuildStage3NarrativeTraceBytes(repoInventory, detStoryType, stage2, parsed2, req.RecentTitles, missBefore, coverageRepairApplied, scanStylePhraseWarnings(parsed2), titleSimilarityWarning(parsed2.Title, req.RecentTitles))
					return parsed2, diag, "passed_after_retry_echo_fallback", nil, narrTrace, nil
				}
				if reasonsAreOnlyNarrativeEchoReasons(actionable3) {
					parsed2.NarrativeSummary = ""
					FinalizeSupportingCards(&parsed2, stage2, repoInventory, prepared, hints)
					clampFinalStoryDraft(&parsed2)
					finalNarrativeSanitize(&parsed2, stage2, prepared, knownRepos, hints)
					actionable4, vr4 := stage3ActionableWithExtras(parsed2, activityTotal, knownRepos, hints, repoInventory, req)
					_, nonTitle4 := splitTitleRepairReasons(actionable4)
					if !vr4.HasFatal() && len(nonTitle4) == 0 {
						diag.FinalResult = "success"
						tpRepair = repairTopProjectsRollup(&parsed2, "", knownRepos, repoInventory)
						_, vr4b := stage3ActionableWithExtras(parsed2, activityTotal, knownRepos, hints, repoInventory, req)
						applyStage3ValidationDiagnostics(&diag, vr4b, parsed2, knownRepos, optionalBackfillApplied, true, tpRepair)
						narrTrace := BuildStage3NarrativeTraceBytes(repoInventory, detStoryType, stage2, parsed2, req.RecentTitles, missBefore, coverageRepairApplied, scanStylePhraseWarnings(parsed2), titleSimilarityWarning(parsed2.Title, req.RecentTitles))
						return parsed2, diag, "passed_after_retry_echo_fallback", nil, narrTrace, nil
					}
				}
			}
			failLines := append([]string(nil), actionable2...)
			msg := "quality checks still failing after retry: " + strings.Join(actionable2, "; ")
			annotated := prependValidationFailureContext(failLines, prepared, knownRepos)
			applyStage3ValidationDiagnostics(&diag, vr2, parsed2, knownRepos, optionalBackfillApplied, false, tpRepair)
			diag.ErrorType = "quality_check_failed"
			diag.RawError = annotated[0] + " " + msg
			return finalStoryDraft{}, diag, "failed", annotated, nil, &GenerationError{
				Code:   "quality_check_failed",
				Reason: "Output did not meet Katha's grounded-writing rules.",
				Cause:  errors.New(msg),
			}
		}
		finalNarrativeSanitize(&parsed2, stage2, prepared, knownRepos, hints)
		diag.FinalResult = "success"
		tpRepair = repairTopProjectsRollup(&parsed2, "", knownRepos, repoInventory)
		_, vr2b := stage3ActionableWithExtras(parsed2, activityTotal, knownRepos, hints, repoInventory, req)
		applyStage3ValidationDiagnostics(&diag, vr2b, parsed2, knownRepos, optionalBackfillApplied, true, tpRepair)
		narrTrace := BuildStage3NarrativeTraceBytes(repoInventory, detStoryType, stage2, parsed2, req.RecentTitles, missBefore, coverageRepairApplied, scanStylePhraseWarnings(parsed2), titleSimilarityWarning(parsed2.Title, req.RecentTitles))
		return parsed2, diag, "passed_after_retry", nil, narrTrace, nil
	}
	FinalizeSupportingCards(&parsed, stage2, repoInventory, prepared, hints)
	clampFinalStoryDraft(&parsed)
	tpRepair = repairTopProjectsRollup(&parsed, "", knownRepos, repoInventory)
	finalNarrativeSanitize(&parsed, stage2, prepared, knownRepos, hints)
	_, vr = stage3ActionableWithExtras(parsed, activityTotal, knownRepos, hints, repoInventory, req)
	diag.FinalResult = "success"
	applyStage3ValidationDiagnostics(&diag, vr, parsed, knownRepos, optionalBackfillApplied, true, tpRepair)
	narrTrace := BuildStage3NarrativeTraceBytes(repoInventory, detStoryType, stage2, parsed, req.RecentTitles, missBefore, coverageRepairApplied, scanStylePhraseWarnings(parsed), titleSimilarityWarning(parsed.Title, req.RecentTitles))
	return parsed, diag, "passed", nil, narrTrace, nil
}

func (g OllamaJournalGenerator) executeStage(ctx context.Context, modelName string, stageName string, systemPrompt string, userPrompt string, maxChars int, keepAlive any, ollamaTimeout time.Duration, repoCount int, evidenceCount int, callOpts ollamaCallOpts, validate func(string) error) (string, domain.GenerationStageDiagnostics, error) {
	if callOpts.Format == nil {
		callOpts.Format = "json"
	}
	if !callOpts.ThinkFalse {
		callOpts.ThinkFalse = true
	}
	budget := maxChars
	if ollamaThinkFalseForModel(modelName) && maxChars > qwenUserPromptOverhead()+256 {
		budget = maxChars - qwenUserPromptOverhead()
	}
	prompt := truncatePrompt(userPrompt, budget)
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
	result, err := g.callOllama(ctx, modelName, systemPrompt, prompt, keepAlive, ollamaTimeout, stageName, callOpts)
	diag.DurationMs = time.Since(start).Milliseconds()
	diag.ResponseStatus = result.status
	if err != nil {
		genErr := classifyGenerationError(err)
		if isTransientError(genErr.Code) && diag.RetryCount < transientRetryLimit {
			diag.Retried = true
			diag.RetryCount++
			retryStart := time.Now()
			result, err = g.callOllama(ctx, modelName, systemPrompt, prompt, keepAlive, ollamaTimeout, stageName, callOpts)
			diag.DurationMs += time.Since(retryStart).Milliseconds()
			diag.ResponseStatus = result.status
		}
		if err != nil {
			genErr = classifyGenerationError(err)
			diag.ErrorType = genErr.Code
			diag.RawError = sanitizeRawError(genErr.Cause)
			if len(result.rawBody) > 0 {
				diag.RawModelOutputPreview = previewRunes(string(result.rawBody), ollamaLogPreviewRunes)
			}
			return "", diag, genErr
		}
	}
	if parseErr := validate(result.text); parseErr != nil {
		structural := isStoryIncompleteError(parseErr)
		if structural {
			diag.ErrorType = "story_incomplete"
			if se := storyIncompleteContractFromError(parseErr); se != nil {
				diag.StoryIncompleteContract = se
			}
		} else {
			diag.ErrorType = "json_parse_failed"
		}
		diag.ParseError = sanitizeRawError(parseErr)
		logOllamaModelJSONFailure(stageName, result.status, result.text, parseErr)
		extJ, extDiag, _ := extractJSONFromModelOutput(result.text)
		ApplyJSONExtractionToStageDiagnostics(&diag, result.text, extDiag, extJ)
		if diag.RetryCount < parseRetryLimit {
			diag.Retried = true
			diag.RetryCount++
			var retrySuffix string
			if structural {
				retrySuffix = "\n\nYour previous response was valid JSON but missing a usable story body. Return one complete JSON object with non-empty title, storyType, and storyParagraphs (array of strings). Do not return opening, summary, narrativeSummary, storyHook, storyReflection, or storyMeaning. JSON only. No markdown or prose outside the object."
			} else if strings.HasPrefix(stageName, "stage1:") {
				retrySuffix = "\n\nYour previous response was not valid JSON. Return only the JSON object. No markdown. No explanation."
			} else {
				retrySuffix = "\n\nYour previous response was invalid JSON. Return the same content as valid JSON only. No comments. No markdown. No explanations. No prose before or after the JSON object."
			}
			retryPrompt := prompt + retrySuffix
			retryStart := time.Now()
			retryBudget := maxChars
			if ollamaThinkFalseForModel(modelName) && maxChars > qwenUserPromptOverhead()+256 {
				retryBudget = maxChars - qwenUserPromptOverhead()
			}
			retryPromptFinal := truncatePrompt(retryPrompt, retryBudget)
			retryResult, retryErr := g.callOllama(ctx, modelName, systemPrompt, retryPromptFinal, keepAlive, ollamaTimeout, stageName, callOpts)
			diag.DurationMs += time.Since(retryStart).Milliseconds()
			diag.ResponseStatus = retryResult.status
			if retryErr != nil {
				if len(retryResult.rawBody) > 0 {
					diag.RawModelOutputPreview = previewRunes(string(retryResult.rawBody), ollamaLogPreviewRunes)
				}
				return "", diag, classifyGenerationError(retryErr)
			}
			if retryParseErr := validate(retryResult.text); retryParseErr != nil {
				diag.ParseError = sanitizeRawError(retryParseErr)
				rj, rdiag, _ := extractJSONFromModelOutput(retryResult.text)
				ApplyJSONExtractionToStageDiagnostics(&diag, retryResult.text, rdiag, rj)
				logOllamaModelJSONFailure(stageName, retryResult.status, retryResult.text, retryParseErr)
				retryCode := "json_parse_failed"
				if isStoryIncompleteError(retryParseErr) {
					retryCode = "story_incomplete"
					if se := storyIncompleteContractFromError(retryParseErr); se != nil {
						diag.StoryIncompleteContract = se
					}
				}
				return "", diag, &GenerationError{Code: retryCode, Reason: "Response format invalid.", Cause: retryParseErr}
			}
			clearStageJSONParseDebug(&diag)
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

func (g OllamaJournalGenerator) callOllama(ctx context.Context, modelName string, systemPrompt string, userPrompt string, keepAlive any, requestTimeout time.Duration, stageName string, opts ollamaCallOpts) (stageResult, error) {
	systemPrompt = wrapQwen3SystemIfNeeded(modelName, systemPrompt)
	userPrompt = wrapQwen3UserIfNeeded(modelName, userPrompt)
	callCtx, cancel := context.WithTimeout(ctx, requestTimeout)
	defer cancel()

	format := opts.Format
	if format == nil {
		format = "json"
	}
	apiThinkFalse := opts.ThinkFalse && ollamaThinkFalseForModel(modelName) && !opts.QwenAllowPrivateReasoning
	useSchema := ollamaFormatIsJSONObject(format)

	type attempt struct {
		thinkFalseAPI bool
		fmt           any
	}
	var seq []attempt
	seq = append(seq, attempt{apiThinkFalse, format})
	if apiThinkFalse {
		seq = append(seq, attempt{false, format})
	}
	if useSchema {
		seq = append(seq, attempt{apiThinkFalse, "json"})
		if apiThinkFalse {
			seq = append(seq, attempt{false, "json"})
		}
	}

	var last stageResult
	var lastCode int
	var lastBody string
	inf := ollamaInferenceOptions(modelName, opts)
	for i, a := range seq {
		sr, code, body, err := g.postOllamaGenerate(callCtx, modelName, systemPrompt, userPrompt, keepAlive, a.thinkFalseAPI, a.fmt, inf, stageName)
		if err != nil {
			return sr, err
		}
		if code >= 200 && code < 300 {
			return sr, nil
		}
		last, lastCode, lastBody = sr, code, body
		if code != http.StatusBadRequest || i == len(seq)-1 {
			break
		}
		log.Printf("katha ollama: generate retry after HTTP %d", code)
	}
	return last, fmt.Errorf("ollama generate status %d: %s", lastCode, strings.TrimSpace(lastBody))
}

// ollamaNewGeneratePayload builds the JSON body for POST /api/generate (used by tests and postOllamaGenerate).
func ollamaNewGeneratePayload(modelName, systemPrompt, userPrompt string, keepAlive any, thinkFalse bool, format any, inference map[string]any) map[string]any {
	payload := map[string]any{
		"model":   modelName,
		"stream":  false,
		"system":  systemPrompt,
		"prompt":  userPrompt,
		"options": inference,
	}
	if keepAlive != nil {
		payload["keep_alive"] = keepAlive
	}
	if format != nil {
		payload["format"] = format
	}
	if thinkFalse && ollamaThinkFalseForModel(modelName) {
		payload["think"] = false
	}
	return payload
}

func logOllamaEnvelopeFailure(stage string, httpStatus int, rawBody []byte, parsed *ollamaGenerateResponse, modelText string, parseErr error) {
	bp := previewRunes(string(rawBody), ollamaLogPreviewRunes)
	ext := ""
	if parsed != nil {
		ext = fmt.Sprintf("response_field_len=%d response_preview=%q ", len(parsed.Response), previewRunes(parsed.Response, ollamaLogPreviewRunes))
	}
	mt := modelText
	if mt == "" && parsed != nil {
		mt = parsed.Response
	}
	log.Printf("katha ollama: parse_failure stage=%s http_status=%d body_len=%d raw_http_preview=%q %sredacted_thinking=%v markdown_fence=%v starts_json_delim=%v err=%v",
		stage, httpStatus, len(rawBody), bp, ext,
		modelTextHasRedactedThinking(mt), modelTextHasMarkdownFence(mt), modelTextStartsWithJSONDelim(mt), parseErr)
}

func logOllamaModelJSONFailure(stage string, httpStatus int, modelText string, parseErr error) {
	log.Printf("katha ollama: model_json_parse_failure stage=%s http_status=%d model_text_len=%d preview=%q redacted_thinking=%v markdown_fence=%v starts_json_delim=%v err=%v",
		stage, httpStatus, len(modelText), previewRunes(modelText, ollamaLogPreviewRunes),
		modelTextHasRedactedThinking(modelText), modelTextHasMarkdownFence(modelText), modelTextStartsWithJSONDelim(modelText), parseErr)
}

func clearStageJSONParseDebug(diag *domain.GenerationStageDiagnostics) {
	if diag == nil {
		return
	}
	diag.RawModelOutputPreview = ""
	diag.ExtractedJSONPreview = ""
	diag.DetectedThinkingBlock = ""
	diag.DetectedMarkdownFence = ""
	diag.DetectedJSONCandidate = ""
}

// postOllamaGenerate performs one non-streaming /api/generate request.
func (g OllamaJournalGenerator) postOllamaGenerate(ctx context.Context, modelName, systemPrompt, userPrompt string, keepAlive any, thinkFalse bool, format any, inference map[string]any, stage string) (stageResult, int, string, error) {
	payload := ollamaNewGeneratePayload(modelName, systemPrompt, userPrompt, keepAlive, thinkFalse, format, inference)
	body, err := json.Marshal(payload)
	if err != nil {
		return stageResult{}, 0, "", err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, ollama.APIURL("/api/generate"), bytes.NewReader(body))
	if err != nil {
		return stageResult{}, 0, "", err
	}
	req.Header.Set("Content-Type", "application/json")
	started := time.Now()
	res, err := g.httpClient.Do(req)
	if err != nil {
		return stageResult{}, 0, "", err
	}
	defer res.Body.Close()
	httpStatus := res.StatusCode
	limited := http.MaxBytesReader(nil, res.Body, int64(ollamaMaxGenerateResponseBytes))
	responseBody, errRead := io.ReadAll(limited)
	bodyStr := string(responseBody)
	if errRead != nil {
		logOllamaEnvelopeFailure(stage, httpStatus, responseBody, nil, "", errRead)
		return stageResult{status: httpStatus, duration: time.Since(started), rawBody: responseBody}, httpStatus, bodyStr, errRead
	}
	if httpStatus < 200 || httpStatus > 299 {
		logOllamaEnvelopeFailure(stage, httpStatus, responseBody, nil, "", fmt.Errorf("http status %d", httpStatus))
		return stageResult{status: httpStatus, duration: time.Since(started), rawBody: responseBody}, httpStatus, bodyStr, nil
	}
	var parsed ollamaGenerateResponse
	if err := json.Unmarshal(responseBody, &parsed); err != nil {
		logOllamaEnvelopeFailure(stage, httpStatus, responseBody, nil, "", err)
		return stageResult{status: httpStatus, duration: time.Since(started), rawBody: responseBody}, httpStatus, bodyStr, err
	}
	outText := strings.TrimSpace(parsed.Response)
	rawModel := outText
	if outText == "" {
		e := errors.New("ollama returned an empty response")
		logOllamaEnvelopeFailure(stage, httpStatus, responseBody, &parsed, rawModel, e)
		return stageResult{status: httpStatus, duration: time.Since(started), rawBody: responseBody}, httpStatus, bodyStr, e
	}
	outText = stripThinkingTraces(outText)
	if outText == "" {
		e := errors.New("ollama returned an empty response")
		logOllamaEnvelopeFailure(stage, httpStatus, responseBody, &parsed, rawModel, e)
		return stageResult{status: httpStatus, duration: time.Since(started), rawBody: responseBody}, httpStatus, bodyStr, e
	}
	return stageResult{text: outText, status: httpStatus, duration: time.Since(started)}, httpStatus, "", nil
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
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, ollama.APIURL("/api/generate"), bytes.NewReader(body))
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

func parseModelOutput(raw string, debug bool, shortNote bool) (finalStoryDraft, bool, domain.NormalizationDiagnostics, error) {
	var emptyNorm domain.NormalizationDiagnostics
	m, _, err := ParseModelJSONObjectFromModelText(raw)
	if err != nil {
		logStoryParseFailure(debug, raw, "", err)
		return finalStoryDraft{}, false, emptyNorm, err
	}
	norm := NormalizeKathaPayload(m)
	out := finalStoryDraftFromMap(m)
	if shortNote {
		out.StoryExecution = ""
		out.StoryReflection = ""
		out.StoryMeaning = ""
	}
	normalized, mappingUsed := normalizeStage3FinalDraft(&out, shortNote, m)
	rescueUsed := false
	if err := validateStage3StoryContract(&out, m, mappingUsed, false); err != nil {
		if len(trimParagraphList(out.StoryParagraphs)) == 0 && proseRescueFromRawMap(&out, m) {
			rescueUsed = true
			defaultStage3StoryType(&out, shortNote)
			if m2, _ := ensureCanonicalStoryParagraphs(&out, m); m2 != "" {
				mappingUsed = m2
			}
			err = validateStage3StoryContract(&out, m, mappingUsed, rescueUsed)
		}
		if err != nil {
			logStoryParseFailure(debug, raw, "", err)
			return finalStoryDraft{}, normalized, norm, err
		}
	}
	return out, normalized, norm, nil
}

func parseRepoInterpretation(raw string, debug bool) (repoInterpretation, domain.NormalizationDiagnostics, error) {
	var emptyNorm domain.NormalizationDiagnostics
	m, _, err := ParseModelJSONObjectFromModelText(raw)
	if err != nil {
		logStageParseFailure("stage1", debug, raw, "", err)
		return repoInterpretation{}, emptyNorm, err
	}
	norm := NormalizeKathaPayload(m)
	out := repoInterpretationFromMap(m)
	if strings.TrimSpace(out.Repo) == "" || strings.TrimSpace(out.PlainEnglishSummary) == "" {
		err := errors.New("missing required fields in stage1 JSON")
		logStageParseFailure("stage1", debug, raw, "", err)
		return repoInterpretation{}, norm, err
	}
	return out, norm, nil
}

func parseCrossRepoSynthesis(raw string, debug bool, inv []RepoInventoryEntry, interpretations []repoInterpretation) (crossRepoSynthesis, domain.NormalizationDiagnostics, error) {
	var emptyNorm domain.NormalizationDiagnostics
	m, _, err := ParseModelJSONObjectFromModelText(raw)
	if err != nil {
		logStageParseFailure("stage2", debug, raw, "", err)
		return crossRepoSynthesis{}, emptyNorm, err
	}
	norm := NormalizeKathaPayload(m)
	var out crossRepoSynthesis
	if isCompactStage2JSON(m) {
		out = hydrateCrossRepoSynthesisFromCompactMap(m, inv, interpretations)
	} else {
		out = crossRepoSynthesisFromMap(m)
	}
	if strings.TrimSpace(out.PeriodSummary) == "" {
		err := errors.New("missing required fields in stage2 JSON")
		logStageParseFailure("stage2", debug, raw, "", err)
		return crossRepoSynthesis{}, norm, err
	}
	return out, norm, nil
}

func parseFinalStory(raw string, debug bool) (finalStoryDraft, bool, domain.NormalizationDiagnostics, error) {
	return parseModelOutput(raw, debug, false)
}

func extractJSONObject(raw string) (string, error) {
	j, _, err := extractJSONFromModelOutput(raw)
	if err != nil {
		return "", err
	}
	j = strings.TrimSpace(j)
	if len(j) == 0 || j[0] != '{' {
		return "", errors.New("expected JSON object in model response")
	}
	return j, nil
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

func toKathaFromModel(model finalStoryDraft, rangeActivity domain.RangeActivity, weekly domain.WeeklyActivity, prepared preparedInput, modelName string, detStoryType string, knownRepos []string) (domain.Katha, domain.StoryCanonicalDiagnostics) {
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
	var otherSum *domain.OtherRepositoriesSummary
	if model.OtherRepositoriesSummary != nil {
		cp := *model.OtherRepositoriesSummary
		if len(model.OtherRepositoriesSummary.Repositories) > 0 {
			cp.Repositories = append([]string(nil), model.OtherRepositoriesSummary.Repositories...)
		}
		otherSum = &cp
	}
	k := domain.Katha{
		ID:                       fmt.Sprintf("katha-%d", time.Now().UnixNano()),
		CreatedAt:                time.Now(),
		Range:                    rangeActivity.Range,
		Title:                    strings.TrimSpace(model.Title),
		Summary:                  summaryOut,
		NarrativeSummary:         narrativeSummaryOut,
		StoryHook:                strings.TrimSpace(model.StoryHook),
		StoryExecution:           strings.TrimSpace(model.StoryExecution),
		StoryReflection:          strings.TrimSpace(model.StoryReflection),
		StoryMeaning:             strings.TrimSpace(model.StoryMeaning),
		Opening:                  strings.TrimSpace(model.Opening),
		OpeningEvidence:          openingEv,
		TopProjects:              topProjects,
		OtherRepositoriesSummary: otherSum,
		Workstreams:              workstreams,
		KeyMoments:               km,
		KeyMomentsEvidence:       kme,
		ProblemsSolved:           ps,
		ProblemsSolvedEvidence:   pse,
		FrictionPoints:           fp,
		FrictionEvidence:         fe,
		Learnings:                lr,
		LearningsEvidence:        le,
		Evidence:                 evidence,
		PerformanceReviewNotes:   pr,
		NotesForLater:            trimList(model.NotesForLater),
		PerformanceEvidence:      pe,
		NextChapter:              nextItems,
		Themes:                   trimList(model.Themes),
		Tags:                     trimList(model.Themes),
		RepoMentions:             toDomainRepoMentions(model.RepoMentions),
		Narrative:                strings.TrimSpace(model.Opening),
		Raw:                      raw,
		Timeline:                 timeline,
		Generation: domain.GenerationInfo{
			Provider:  "ollama",
			ModelName: modelName,
			Tone:      string(domain.ToneReflective),
		},
	}
	meta := EvidenceMeta{
		KnownRepos:      append([]string(nil), knownRepos...),
		SelectedCommits: prepared.ActivitySummary.Commits,
		ActivityTotal:   prepared.ActivitySummary.Total,
		UniqueRepoCount: prepared.ActivitySummary.RepoSize,
	}
	sc := ApplyCanonicalStoryToKatha(&k, &model, detStoryType, meta)
	return k, sc
}

func toDomainRepoMentions(ms []repoMentionS3) []domain.RepoMention {
	out := make([]domain.RepoMention, 0, len(ms))
	for _, m := range ms {
		out = append(out, domain.RepoMention{
			Repo:    m.Repo,
			Mention: m.Mention,
		})
	}
	return out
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
