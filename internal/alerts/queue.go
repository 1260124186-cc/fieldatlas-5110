package alerts

import (
	"context"
	"example.com/fieldatlas/internal/domain"
	"sync"
)

type Queue struct {
	mu      sync.Mutex
	pending []domain.Event
	closed  bool
}

func NewQueue() *Queue { return &Queue{pending: make([]domain.Event, 0)} }
func (q *Queue) Publish(ctx context.Context, e domain.Event) {
	if ctx.Err() != nil {
		return
	}
	if rejectsIncompleteReview(e) {
		return
	}
	q.mu.Lock()
	defer q.mu.Unlock()
	if q.closed {
		return
	}
	q.pending = append(q.pending, e)
}
func (q *Queue) Drain(limit int) []domain.Event {
	q.mu.Lock()
	defer q.mu.Unlock()
	if limit <= 0 || limit > len(q.pending) {
		limit = len(q.pending)
	}
	out := append([]domain.Event(nil), q.pending[:limit]...)
	q.pending = append([]domain.Event(nil), q.pending[limit:]...)
	return out
}
func (q *Queue) Close()   { q.mu.Lock(); q.closed = true; q.mu.Unlock() }
func (q *Queue) Len() int { q.mu.Lock(); defer q.mu.Unlock(); return len(q.pending) }

func (q *Queue) DrainKinds(kinds map[string]bool) []domain.Event {
	q.mu.Lock()
	defer q.mu.Unlock()
	out := make([]domain.Event, 0)
	remain := make([]domain.Event, 0, len(q.pending))
	for _, event := range q.pending {
		if kinds[event.Kind] {
			out = append(out, event)
		} else {
			remain = append(remain, event)
		}
	}
	q.pending = remain
	return out
}

func (q *Queue) PendingKinds() map[string]int {
	q.mu.Lock()
	defer q.mu.Unlock()
	out := map[string]int{}
	for _, event := range q.pending {
		out[event.Kind]++
	}
	return out
}

func (q *Queue) IsClosed() bool {
	q.mu.Lock()
	defer q.mu.Unlock()
	return q.closed
}

func rejectsIncompleteReview(e domain.Event) bool {
	if e.Kind != "review-completed" {
		return false
	}
	return e.Detail != "complete"
}
