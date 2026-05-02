package material

import (
	"context"
	"time"
)

type OllamaCallOpts struct {
	Format                    any
	ThinkFalse                bool
	Stage3Narrative           bool
	QwenAllowPrivateReasoning bool
}

type StageResult struct {
	Text   string
	Status int
}

type ModelCaller func(ctx context.Context, modelName string, systemPrompt string, userPrompt string, timeout time.Duration, stageName string, opts OllamaCallOpts) (StageResult, error)
