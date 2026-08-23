package alerts

import (
	"context"
	"example.com/fieldatlas/internal/domain"
	"sync"
)

type Sink interface {
	Publish(context.Context, domain.Event)
}
type MemorySink struct {
	mu     sync.Mutex
	events []domain.Event
}

func NewMemorySink() *MemorySink { return &MemorySink{events: make([]domain.Event, 0)} }
func (s *MemorySink) Publish(ctx context.Context, e domain.Event) {
	if ctx.Err() != nil {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.events = append(s.events, e)
}
func (s *MemorySink) Events() []domain.Event {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]domain.Event(nil), s.events...)
}
