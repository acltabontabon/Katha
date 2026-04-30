package pipeline

import (
	"context"
	"fmt"

	"Katha/internal/domain"
)

const fallbackNote = "Local AI generation failed, so Katha used a simpler fallback."

type FallbackJournalGenerator struct {
	Primary  domain.JournalGenerator
	Fallback domain.JournalGenerator
}

func (g FallbackJournalGenerator) Generate(ctx context.Context, rangeActivity domain.RangeActivity, weekly domain.WeeklyActivity, rawActivities []domain.RawActivity, req domain.GenerationRequest) (domain.Katha, error) {
	if req.PreferOllama && g.Primary != nil {
		katha, err := g.Primary.Generate(ctx, rangeActivity, weekly, rawActivities, req)
		if err == nil {
			return katha, nil
		}
		if g.Fallback == nil || !req.AllowTemplateFallback {
			return domain.Katha{}, err
		}
		fallback, fallbackErr := g.Fallback.Generate(ctx, rangeActivity, weekly, rawActivities, req)
		if fallbackErr != nil {
			return domain.Katha{}, fmt.Errorf("ollama failed: %w; template fallback failed: %v", err, fallbackErr)
		}
		fallback.Generation = domain.GenerationInfo{
			Provider:       "template",
			ModelName:      req.ModelName,
			FallbackUsed:   true,
			FallbackReason: err.Error(),
			Note:           fallbackNote,
		}
		return fallback, nil
	}

	if g.Fallback == nil {
		return domain.Katha{}, fmt.Errorf("no generator configured")
	}
	if !req.AllowTemplateFallback {
		return domain.Katha{}, fmt.Errorf("template fallback disabled")
	}
	katha, err := g.Fallback.Generate(ctx, rangeActivity, weekly, rawActivities, req)
	if err != nil {
		return domain.Katha{}, err
	}
	katha.Generation = domain.GenerationInfo{
		Provider:       "template",
		ModelName:      req.ModelName,
		FallbackUsed:   req.PreferOllama,
		FallbackReason: "local_ai_not_ready",
	}
	if req.PreferOllama {
		katha.Generation.Note = fallbackNote
	}
	return katha, nil
}
