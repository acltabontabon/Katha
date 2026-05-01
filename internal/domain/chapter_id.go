package domain

import (
	"time"

	"github.com/google/uuid"
)

// AssignChapterID sets a stable UUID id and createdAt if unset (journal persistence).
func AssignChapterID(k *Katha) {
	k.ID = uuid.NewString()
	if k.CreatedAt.IsZero() {
		k.CreatedAt = time.Now().UTC()
	}
}
