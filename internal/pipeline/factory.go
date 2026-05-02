package pipeline

import (
	"github.com/acltabontabon/katha/internal/domain"
	"github.com/acltabontabon/katha/internal/generation"
)

func NewOllamaJournalGenerator() domain.JournalGenerator {
	return &Pipeline{
		Generator: generation.NewOllamaJournalGenerator(),
	}
}

type GenerationError struct {
	Code        string
	Reason      string
	Cause       error
	Diagnostics domain.GenerationDiagnostics
}

func (e *GenerationError) Error() string {
	return e.Reason
}

func (e *GenerationError) FriendlyMessage() string {
	return e.Reason
}
