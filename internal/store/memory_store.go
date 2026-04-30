package store

import (
	"context"
	"sync"

	"Katha/internal/domain"
)

type MemoryJournalStore struct {
	mu      sync.RWMutex
	stories []domain.Katha
}

func NewMemoryJournalStore() *MemoryJournalStore {
	return &MemoryJournalStore{
		stories: []domain.Katha{},
	}
}

func (m *MemoryJournalStore) Save(_ context.Context, story domain.Katha) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.stories = append([]domain.Katha{story}, m.stories...)
	return nil
}

func (m *MemoryJournalStore) List(_ context.Context) ([]domain.Katha, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	copied := make([]domain.Katha, len(m.stories))
	copy(copied, m.stories)
	return copied, nil
}
