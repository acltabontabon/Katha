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
