package pipeline

import (
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"

	"Katha/internal/domain"
)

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
