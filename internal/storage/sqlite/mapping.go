package sqlite

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"Katha/internal/domain"
)

// StoryCanonicalJSON is the canonical story payload stored in story_json (spec §5).
type StoryCanonicalJSON struct {
	Title           string               `json:"title"`
	DateLabel       string               `json:"dateLabel"`
	StoryType       string               `json:"storyType"`
	StoryParagraphs []string             `json:"storyParagraphs"`
	Tags            []string             `json:"tags"`
	RepoMentions    []domain.RepoMention `json:"repoMentions"`
	TopProjects     []domain.TopProject  `json:"topProjects"`
	Highlights      []string             `json:"highlights"`
	ProblemsSolved  []string             `json:"problemsSolved"`
	Learnings       []string             `json:"learnings"`
	NotesForLater   []string             `json:"notesForLater"`
	NextChapter     []string             `json:"nextChapter"`
	FrictionPoints  []string             `json:"frictionPoints"`
	// OtherRepositoriesSummary lists repos beyond topProjects for multi-repo ranges.
	OtherRepositoriesSummary *domain.OtherRepositoriesSummary `json:"otherRepositoriesSummary,omitempty"`
}

// SupportingSectionsJSON holds additional chapter fields for UI round-trip.
type SupportingSectionsJSON struct {
	Summary                string                `json:"summary"`
	NarrativeSummary       string                `json:"narrativeSummary,omitempty"`
	StoryHook              string                `json:"storyHook,omitempty"`
	StoryExecution         string                `json:"storyExecution,omitempty"`
	StoryReflection        string                `json:"storyReflection,omitempty"`
	StoryMeaning           string                `json:"storyMeaning,omitempty"`
	Opening                string                `json:"opening"`
	OpeningEvidence        []string              `json:"openingEvidence,omitempty"`
	Narrative              string                `json:"narrative"`
	Workstreams            []string              `json:"workstreams"`
	KeyMoments             []string              `json:"keyMoments"`
	KeyMomentsEvidence     [][]string            `json:"keyMomentsEvidence,omitempty"`
	ProblemsSolvedEvidence [][]string            `json:"problemsSolvedEvidence,omitempty"`
	FrictionEvidence       [][]string            `json:"frictionEvidence,omitempty"`
	LearningsEvidence      [][]string            `json:"learningsEvidence,omitempty"`
	Themes                 []string              `json:"themes"`
	Evidence               []domain.EvidenceItem `json:"evidence"`
	Timeline               []domain.Timeline     `json:"timeline"`
	PerformanceReviewNotes []string              `json:"performanceReviewNotes"`
	Raw                    []string              `json:"raw"`
	Generation             generationPersistJSON `json:"generation"`
}

type generationPersistJSON struct {
	Provider    string                       `json:"provider"`
	ModelName   string                       `json:"modelName"`
	Tone        string                       `json:"tone,omitempty"`
	Diagnostics generationDiagnosticsPersist `json:"diagnostics"`
}

type generationDiagnosticsPersist struct {
	Provider         string `json:"provider"`
	ModelName        string `json:"modelName"`
	Endpoint         string `json:"endpoint"`
	StartedAt        string `json:"startedAt"`
	DurationMs       int64  `json:"durationMs"`
	ActivityCount    int    `json:"activityCount"`
	RepoCount        int    `json:"repoCount"`
	SelectedCommits  int    `json:"selectedCommits"`
	PromptChars      int    `json:"promptChars,omitempty"`
	ResponseStatus   int    `json:"responseStatus,omitempty"`
	ErrorType        string `json:"errorType,omitempty"`
	RawError         string `json:"rawError,omitempty"`
	ParseError       string `json:"parseError,omitempty"`
	Retried          bool   `json:"retried,omitempty"`
	RetryCount       int    `json:"retryCount,omitempty"`
	FinalResult      string `json:"finalResult,omitempty"`
	FailedStage      string `json:"failedStage,omitempty"`
	ValidationResult string `json:"validationResult,omitempty"`
	UnloadAttempted  bool   `json:"unloadAttempted,omitempty"`
	UnloadResult     string `json:"unloadResult,omitempty"`
	UnloadError      string `json:"unloadError,omitempty"`
}

// EvidenceSnapshotJSON is stored in evidence_snapshot_json (local diagnostics only).
type EvidenceSnapshotJSON struct {
	SelectedCommits []snapshotCommit `json:"selectedCommits"`
	RepoInventory   []string         `json:"repoInventory"`
	DateRange       snapshotRange    `json:"dateRange"`
	SourceCounts    snapshotCounts   `json:"sourceCounts"`
	SourceMeta      snapshotSource   `json:"sourceMeta,omitempty"`
}

type snapshotSource struct {
	Provider string `json:"provider,omitempty"`
	Host     string `json:"host,omitempty"`
	Scope    string `json:"scope,omitempty"`
}

type snapshotCommit struct {
	Repo  string `json:"repo"`
	Label string `json:"label"`
	URL   string `json:"url"`
}

type snapshotRange struct {
	Preset string `json:"preset"`
	Start  string `json:"start"`
	End    string `json:"end"`
}

type snapshotCounts struct {
	Activity int `json:"activity"`
	Commits  int `json:"commits"`
	PRs      int `json:"prs"`
	Issues   int `json:"issues"`
	Repos    int `json:"repos"`
}

func formatDateLabel(tr domain.TimeRange) string {
	from := tr.From
	to := tr.To
	if from.IsZero() || to.IsZero() {
		return ""
	}
	if from.Year() == to.Year() {
		if from.Format("2006-01-02") == to.Format("2006-01-02") {
			return from.Format("January 2, 2006")
		}
		return fmt.Sprintf("%s – %s", from.Format("Jan 2"), to.Format("Jan 2, 2006"))
	}
	return fmt.Sprintf("%s – %s", from.Format("Jan 2, 2006"), to.Format("Jan 2, 2006"))
}

func notesForLater(k domain.Katha) []string {
	if len(k.NotesForLater) > 0 {
		return k.NotesForLater
	}
	return k.PerformanceReviewNotes
}

func buildStoryJSON(k domain.Katha) ([]byte, error) {
	st := StoryCanonicalJSON{
		Title:                    k.Title,
		DateLabel:                formatDateLabel(k.Range),
		StoryType:                k.StoryType,
		StoryParagraphs:          append([]string(nil), k.StoryParagraphs...),
		Tags:                     append([]string(nil), k.Tags...),
		RepoMentions:             append([]domain.RepoMention(nil), k.RepoMentions...),
		TopProjects:              append([]domain.TopProject(nil), k.TopProjects...),
		Highlights:               append([]string(nil), k.Highlights...),
		ProblemsSolved:           append([]string(nil), k.ProblemsSolved...),
		Learnings:                append([]string(nil), k.Learnings...),
		NotesForLater:            append([]string(nil), notesForLater(k)...),
		NextChapter:              append([]string(nil), k.NextChapter...),
		FrictionPoints:           append([]string(nil), k.FrictionPoints...),
		OtherRepositoriesSummary: cloneOtherRepositoriesSummary(k.OtherRepositoriesSummary),
	}
	return json.Marshal(st)
}

func cloneOtherRepositoriesSummary(s *domain.OtherRepositoriesSummary) *domain.OtherRepositoriesSummary {
	if s == nil {
		return nil
	}
	cp := *s
	if len(s.Repositories) > 0 {
		cp.Repositories = append([]string(nil), s.Repositories...)
	}
	return &cp
}

func trimGenerationForPersist(d domain.GenerationDiagnostics) generationDiagnosticsPersist {
	return generationDiagnosticsPersist{
		Provider:         d.Provider,
		ModelName:        d.ModelName,
		Endpoint:         d.Endpoint,
		StartedAt:        d.StartedAt,
		DurationMs:       d.DurationMs,
		ActivityCount:    d.ActivityCount,
		RepoCount:        d.RepoCount,
		SelectedCommits:  d.SelectedCommits,
		PromptChars:      d.PromptChars,
		ResponseStatus:   d.ResponseStatus,
		ErrorType:        d.ErrorType,
		RawError:         d.RawError,
		ParseError:       d.ParseError,
		Retried:          d.Retried,
		RetryCount:       d.RetryCount,
		FinalResult:      d.FinalResult,
		FailedStage:      d.FailedStage,
		ValidationResult: d.ValidationResult,
		UnloadAttempted:  d.UnloadAttempted,
		UnloadResult:     d.UnloadResult,
		UnloadError:      d.UnloadError,
	}
}

func buildSupportingJSON(k domain.Katha) ([]byte, error) {
	s := SupportingSectionsJSON{
		Summary:                k.Summary,
		NarrativeSummary:       k.NarrativeSummary,
		StoryHook:              k.StoryHook,
		StoryExecution:         k.StoryExecution,
		StoryReflection:        k.StoryReflection,
		StoryMeaning:           k.StoryMeaning,
		Opening:                k.Opening,
		OpeningEvidence:        append([]string(nil), k.OpeningEvidence...),
		Narrative:              k.Narrative,
		Workstreams:            append([]string(nil), k.Workstreams...),
		KeyMoments:             append([]string(nil), k.KeyMoments...),
		KeyMomentsEvidence:     append([][]string(nil), k.KeyMomentsEvidence...),
		ProblemsSolvedEvidence: append([][]string(nil), k.ProblemsSolvedEvidence...),
		FrictionEvidence:       append([][]string(nil), k.FrictionEvidence...),
		LearningsEvidence:      append([][]string(nil), k.LearningsEvidence...),
		Themes:                 append([]string(nil), k.Themes...),
		Evidence:               append([]domain.EvidenceItem(nil), k.Evidence...),
		Timeline:               append([]domain.Timeline(nil), k.Timeline...),
		PerformanceReviewNotes: append([]string(nil), k.PerformanceReviewNotes...),
		Raw:                    append([]string(nil), k.Raw...),
		Generation: generationPersistJSON{
			Provider:    k.Generation.Provider,
			ModelName:   k.Generation.ModelName,
			Tone:        k.Generation.Tone,
			Diagnostics: trimGenerationForPersist(k.Generation.Diagnostics),
		},
	}
	return json.Marshal(s)
}

func buildEvidenceSnapshot(k domain.Katha, counts domain.SourceActivityCounts) ([]byte, error) {
	repoSet := map[string]struct{}{}
	for _, p := range k.TopProjects {
		if strings.TrimSpace(p.Repo) != "" {
			repoSet[p.Repo] = struct{}{}
		}
	}
	if k.OtherRepositoriesSummary != nil {
		for _, r := range k.OtherRepositoriesSummary.Repositories {
			if strings.TrimSpace(r) != "" {
				repoSet[r] = struct{}{}
			}
		}
	}
	for _, m := range k.RepoMentions {
		if strings.TrimSpace(m.Repo) != "" {
			repoSet[m.Repo] = struct{}{}
		}
	}
	repos := make([]string, 0, len(repoSet))
	for r := range repoSet {
		repos = append(repos, r)
	}

	var commits []snapshotCommit
	for _, ev := range k.Evidence {
		if strings.EqualFold(strings.TrimSpace(ev.Type), "commit") || strings.Contains(strings.ToLower(ev.Type), "commit") {
			commits = append(commits, snapshotCommit{
				Repo:  ev.Repo,
				Label: ev.Label,
				URL:   ev.URL,
			})
		}
	}

	snap := EvidenceSnapshotJSON{
		SelectedCommits: commits,
		RepoInventory:   repos,
		DateRange: snapshotRange{
			Preset: string(k.Range.Preset),
			Start:  k.Range.From.UTC().Format(time.RFC3339),
			End:    k.Range.To.UTC().Format(time.RFC3339),
		},
		SourceCounts: snapshotCounts{
			Activity: counts.Activity,
			Commits:  counts.Commits,
			PRs:      counts.PRs,
			Issues:   counts.Issues,
			Repos:    counts.Repos,
		},
	}
	if strings.TrimSpace(k.SourceMetadata.Provider) != "" || strings.TrimSpace(k.SourceMetadata.Host) != "" {
		snap.SourceMeta = snapshotSource{
			Provider: k.SourceMetadata.Provider,
			Host:     k.SourceMetadata.Host,
			Scope:    k.SourceMetadata.Scope,
		}
	}
	return json.Marshal(snap)
}

func kathaFromRow(
	storyJSON, tagsJSON, repoMentionsJSON, supportingJSON string,
	rangeType, rangeStart, rangeEnd string,
	id string,
	createdAt, updatedAt string,
	sourceProvider, sourceHost, sourceScope string,
) (domain.Katha, error) {
	var st StoryCanonicalJSON
	if err := json.Unmarshal([]byte(storyJSON), &st); err != nil {
		return domain.Katha{}, fmt.Errorf("story_json: %w", err)
	}
	var sup SupportingSectionsJSON
	if supportingJSON != "" {
		if err := json.Unmarshal([]byte(supportingJSON), &sup); err != nil {
			return domain.Katha{}, fmt.Errorf("supporting_sections_json: %w", err)
		}
	}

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

	k := domain.Katha{
		ID:                       id,
		CreatedAt:                created,
		Range:                    domain.TimeRange{Preset: domain.RangePreset(rangeType), From: from, To: to},
		Title:                    st.Title,
		StoryParagraphs:          st.StoryParagraphs,
		StoryType:                st.StoryType,
		Tags:                     st.Tags,
		RepoMentions:             st.RepoMentions,
		TopProjects:              st.TopProjects,
		Highlights:               st.Highlights,
		ProblemsSolved:           st.ProblemsSolved,
		Learnings:                st.Learnings,
		FrictionPoints:           st.FrictionPoints,
		NextChapter:              st.NextChapter,
		OtherRepositoriesSummary: cloneOtherRepositoriesSummary(st.OtherRepositoriesSummary),
		Summary:                  sup.Summary,
		NarrativeSummary:         sup.NarrativeSummary,
		StoryHook:                sup.StoryHook,
		StoryExecution:           sup.StoryExecution,
		StoryReflection:          sup.StoryReflection,
		StoryMeaning:             sup.StoryMeaning,
		Opening:                  sup.Opening,
		OpeningEvidence:          sup.OpeningEvidence,
		Narrative:                sup.Narrative,
		Workstreams:              sup.Workstreams,
		KeyMoments:               sup.KeyMoments,
		KeyMomentsEvidence:       sup.KeyMomentsEvidence,
		ProblemsSolvedEvidence:   sup.ProblemsSolvedEvidence,
		FrictionEvidence:         sup.FrictionEvidence,
		LearningsEvidence:        sup.LearningsEvidence,
		Themes:                   sup.Themes,
		Evidence:                 sup.Evidence,
		Timeline:                 sup.Timeline,
		PerformanceReviewNotes:   sup.PerformanceReviewNotes,
		Raw:                      sup.Raw,
	}
	k.NotesForLater = append([]string(nil), st.NotesForLater...)
	k.PerformanceReviewNotes = append([]string(nil), sup.PerformanceReviewNotes...)
	if len(k.NotesForLater) == 0 && len(k.PerformanceReviewNotes) > 0 {
		k.NotesForLater = append([]string(nil), k.PerformanceReviewNotes...)
	}
	if len(k.PerformanceReviewNotes) == 0 && len(st.NotesForLater) > 0 {
		k.PerformanceReviewNotes = append([]string(nil), st.NotesForLater...)
	}

	k.SourceMetadata = domain.SourceMetadata{
		Provider: strings.TrimSpace(sourceProvider),
		Host:     strings.TrimSpace(sourceHost),
		Scope:    strings.TrimSpace(sourceScope),
	}

	k.Generation = domain.GenerationInfo{
		Provider:  sup.Generation.Provider,
		ModelName: sup.Generation.ModelName,
		Tone:      sup.Generation.Tone,
		Diagnostics: domain.GenerationDiagnostics{
			Provider:         sup.Generation.Diagnostics.Provider,
			ModelName:        sup.Generation.Diagnostics.ModelName,
			Endpoint:         sup.Generation.Diagnostics.Endpoint,
			StartedAt:        sup.Generation.Diagnostics.StartedAt,
			DurationMs:       sup.Generation.Diagnostics.DurationMs,
			ActivityCount:    sup.Generation.Diagnostics.ActivityCount,
			RepoCount:        sup.Generation.Diagnostics.RepoCount,
			SelectedCommits:  sup.Generation.Diagnostics.SelectedCommits,
			PromptChars:      sup.Generation.Diagnostics.PromptChars,
			ResponseStatus:   sup.Generation.Diagnostics.ResponseStatus,
			ErrorType:        sup.Generation.Diagnostics.ErrorType,
			RawError:         sup.Generation.Diagnostics.RawError,
			ParseError:       sup.Generation.Diagnostics.ParseError,
			Retried:          sup.Generation.Diagnostics.Retried,
			RetryCount:       sup.Generation.Diagnostics.RetryCount,
			FinalResult:      sup.Generation.Diagnostics.FinalResult,
			FailedStage:      sup.Generation.Diagnostics.FailedStage,
			ValidationResult: sup.Generation.Diagnostics.ValidationResult,
			UnloadAttempted:  sup.Generation.Diagnostics.UnloadAttempted,
			UnloadResult:     sup.Generation.Diagnostics.UnloadResult,
			UnloadError:      sup.Generation.Diagnostics.UnloadError,
		},
	}
	_ = updatedAt
	if len(k.Tags) == 0 && tagsJSON != "" {
		var tags []string
		if err := json.Unmarshal([]byte(tagsJSON), &tags); err == nil {
			k.Tags = tags
		}
	}
	if len(k.RepoMentions) == 0 && repoMentionsJSON != "" {
		var rm []domain.RepoMention
		if err := json.Unmarshal([]byte(repoMentionsJSON), &rm); err == nil {
			k.RepoMentions = rm
		}
	}
	return k, nil
}
