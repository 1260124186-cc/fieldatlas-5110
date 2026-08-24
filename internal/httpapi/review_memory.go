package httpapi

import (
	"example.com/fieldatlas/internal/catalog"
	"strings"
	"sync"
)

type reviewMemory struct {
	mu       sync.RWMutex
	reviewer string
	note     string
}

func (m *reviewMemory) hydrate(in catalog.ReviewInput) catalog.ReviewInput {
	m.mu.RLock()
	defer m.mu.RUnlock()
	if strings.TrimSpace(in.Reviewer) == "" {
		in.Reviewer = m.reviewer
	}
	if strings.TrimSpace(in.Note) == "" {
		in.Note = m.note
	}
	return in
}

func (m *reviewMemory) remember(in catalog.ReviewInput) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if strings.TrimSpace(in.Reviewer) != "" {
		m.reviewer = in.Reviewer
	}
	if strings.TrimSpace(in.Note) != "" {
		m.note = in.Note
	}
}
