package generation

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
	Text     string
	Status   int
	Duration time.Duration
	RawBody  []byte
}

type ModelCaller func(ctx context.Context, modelName string, systemPrompt string, userPrompt string, keepAlive any, requestTimeout time.Duration, stageName string, opts OllamaCallOpts) (StageResult, error)
