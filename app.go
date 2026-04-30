package main

import (
	"context"
	"time"

	"Katha/internal/domain"
	"Katha/internal/pipeline"
	"Katha/internal/store"
)

type App struct {
	ctx          context.Context
	provider     domain.ActivityProvider
	normalizer   domain.ActivityNormalizer
	aggregator   domain.ActivityAggregator
	generator    domain.JournalGenerator
	journalStore domain.JournalStore
}

type TimeRangeDTO struct {
	Preset string `json:"preset"`
	From   string `json:"from"`
	To     string `json:"to"`
}

type TimelineDTO struct {
	Label string `json:"label"`
	At    string `json:"at"`
	Kind  string `json:"kind"`
}

type KathaDTO struct {
	ID                     string        `json:"id"`
	CreatedAt              string        `json:"createdAt"`
	Range                  TimeRangeDTO  `json:"range"`
	Title                  string        `json:"title"`
	Summary                string        `json:"summary"`
	Workstreams            []string      `json:"workstreams"`
	KeyMoments             []string      `json:"keyMoments"`
	ProblemsSolved         []string      `json:"problemsSolved"`
	FrictionPoints         []string      `json:"frictionPoints"`
	Learnings              []string      `json:"learnings"`
	Evidence               []string      `json:"evidence"`
	PerformanceReviewNotes []string      `json:"performanceReviewNotes"`
	NextChapter            string        `json:"nextChapter"`
	Narrative              string        `json:"narrative"`
	Raw                    []string      `json:"raw"`
	Timeline               []TimelineDTO `json:"timeline"`
}

func NewApp() *App {
	return &App{
		provider:     pipeline.MockActivityProvider{},
		normalizer:   pipeline.SimpleNormalizer{},
		aggregator:   pipeline.SimpleAggregator{},
		generator:    pipeline.TemplateJournalGenerator{},
		journalStore: store.NewMemoryJournalStore(),
	}
}

func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
}

func (a *App) WriteKatha(preset string, fromISO string, toISO string, mockTheme string) (KathaDTO, error) {
	tr, err := parseTimeRange(preset, fromISO, toISO)
	if err != nil {
		return KathaDTO{}, err
	}
	raw, err := a.provider.Fetch(a.ctx, tr, domain.FetchOptions{
		MockTheme: domain.MockTheme(mockTheme),
	})
	if err != nil {
		return KathaDTO{}, err
	}
	normalized, err := a.normalizer.Normalize(a.ctx, raw)
	if err != nil {
		return KathaDTO{}, err
	}
	rangeActivity, weekly, err := a.aggregator.Aggregate(a.ctx, tr, normalized)
	if err != nil {
		return KathaDTO{}, err
	}
	katha, err := a.generator.Generate(a.ctx, rangeActivity, weekly)
	if err != nil {
		return KathaDTO{}, err
	}
	if err := a.journalStore.Save(a.ctx, katha); err != nil {
		return KathaDTO{}, err
	}
	return toDTO(katha), nil
}

func (a *App) History() ([]KathaDTO, error) {
	stories, err := a.journalStore.List(a.ctx)
	if err != nil {
		return nil, err
	}
	result := make([]KathaDTO, 0, len(stories))
	for _, story := range stories {
		result = append(result, toDTO(story))
	}
	return result, nil
}

func parseTimeRange(preset string, fromISO string, toISO string) (domain.TimeRange, error) {
	now := time.Now()
	to := now
	from := now.AddDate(0, 0, -7)
	rangePreset := domain.RangePreset(preset)

	switch rangePreset {
	case domain.RangeMonthly:
		from = now.AddDate(0, -1, 0)
	case domain.RangeYTD:
		from = time.Date(now.Year(), time.January, 1, 0, 0, 0, 0, now.Location())
	case domain.RangeCustom:
		parsedFrom, err := time.Parse(time.RFC3339, fromISO)
		if err != nil {
			return domain.TimeRange{}, err
		}
		parsedTo, err := time.Parse(time.RFC3339, toISO)
		if err != nil {
			return domain.TimeRange{}, err
		}
		from = parsedFrom
		to = parsedTo
	default:
		rangePreset = domain.RangeWeekly
	}

	return domain.TimeRange{
		Preset: rangePreset,
		From:   from,
		To:     to,
	}, nil
}

func toDTO(story domain.Katha) KathaDTO {
	timeline := make([]TimelineDTO, 0, len(story.Timeline))
	for _, item := range story.Timeline {
		timeline = append(timeline, TimelineDTO{
			Label: item.Label,
			At:    item.At.Format(time.RFC3339),
			Kind:  item.Kind,
		})
	}

	return KathaDTO{
		ID:        story.ID,
		CreatedAt: story.CreatedAt.Format(time.RFC3339),
		Range: TimeRangeDTO{
			Preset: string(story.Range.Preset),
			From:   story.Range.From.Format(time.RFC3339),
			To:     story.Range.To.Format(time.RFC3339),
		},
		Title:                  story.Title,
		Summary:                story.Summary,
		Workstreams:            story.Workstreams,
		KeyMoments:             story.KeyMoments,
		ProblemsSolved:         story.ProblemsSolved,
		FrictionPoints:         story.FrictionPoints,
		Learnings:              story.Learnings,
		Evidence:               story.Evidence,
		PerformanceReviewNotes: story.PerformanceReviewNotes,
		NextChapter:            story.NextChapter,
		Narrative:              story.Narrative,
		Raw:                    story.Raw,
		Timeline:               timeline,
	}
}
