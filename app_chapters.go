package main

import (
	"strings"
	"time"

	"Katha/internal/domain"
)

func sourceCountsForPersist(k domain.Katha, s ActivitySummaryDTO) domain.SourceActivityCounts {
	act := int(k.Generation.Diagnostics.ActivityCount)
	if act == 0 {
		act = s.CommitCount + s.PullRequestCount + s.IssueCount
	}
	return domain.SourceActivityCounts{
		Activity: act,
		Commits:  s.CommitCount,
		PRs:      s.PullRequestCount,
		Issues:   s.IssueCount,
		Repos:    s.RepositoryCount,
	}
}

func (a *App) History() ([]KathaDTO, error) {
	summaries, err := a.chapterRepo.ListRecentChapters(a.ctx, 50)
	if err != nil {
		return nil, err
	}
	result := make([]KathaDTO, 0, len(summaries))
	for _, sum := range summaries {
		story, err := a.chapterRepo.GetChapter(a.ctx, sum.ID)
		if err != nil {
			continue
		}
		result = append(result, toDTO(story))
	}
	return result, nil
}

// RecentChapters returns lightweight chapter rows (newest first).
func (a *App) RecentChapters(limit int) ([]ChapterSummaryDTO, error) {
	summaries, err := a.chapterRepo.ListRecentChapters(a.ctx, limit)
	if err != nil {
		return nil, err
	}
	out := make([]ChapterSummaryDTO, 0, len(summaries))
	for _, s := range summaries {
		out = append(out, ChapterSummaryDTO{
			ID:         s.ID,
			Title:      s.Title,
			RangeType:  s.RangeType,
			RangeStart: s.RangeStart,
			RangeEnd:   s.RangeEnd,
			CreatedAt:  s.CreatedAt.UTC().Format(time.RFC3339),
		})
	}
	return out, nil
}

// GetChapter loads a full chapter by id from local storage.
func (a *App) GetChapter(id string) (KathaDTO, error) {
	k, err := a.chapterRepo.GetChapter(a.ctx, id)
	if err != nil {
		return KathaDTO{}, err
	}
	return toDTO(k), nil
}

// GetAppVersion returns the SemVer from the VERSION file at the repository root (build-time embed).
func (a *App) GetAppVersion() string {
	return strings.TrimSpace(string(appVersionEmbedded))
}

// GetLocalDataPath returns the filesystem path of the SQLite chapter database.
func (a *App) GetLocalDataPath() string {
	if a.chapterRepo == nil {
		return ""
	}
	return a.chapterRepo.Path()
}
