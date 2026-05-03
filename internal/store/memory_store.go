package store

import (
	"context"
	"fmt"
	"sync"

	"github.com/acltabontabon/katha/internal/domain"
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

// GetByID returns a chapter by id or an error if missing.
func (m *MemoryJournalStore) GetByID(_ context.Context, id string) (domain.Katha, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	for _, s := range m.stories {
		if s.ID == id {
			return s, nil
		}
	}
	return domain.Katha{}, fmt.Errorf("chapter not found: %s", id)
}

// Delete removes a chapter by id (no-op if missing).
func (m *MemoryJournalStore) Delete(_ context.Context, id string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := m.stories[:0]
	for _, s := range m.stories {
		if s.ID != id {
			out = append(out, s)
		}
	}
	m.stories = out
	return nil
}

// DeleteAll clears every chapter.
func (m *MemoryJournalStore) DeleteAll(_ context.Context) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.stories = nil
	return nil
}
