package storage

import (
	"context"
	"example.com/fieldatlas/internal/domain"
	"sort"
	"sync"
)

type Memory struct {
	mu           sync.RWMutex
	observations map[string]domain.Observation
	events       map[string][]domain.Event
}

func NewMemory() *Memory {
	return &Memory{observations: make(map[string]domain.Observation), events: make(map[string][]domain.Event)}
}
func (m *Memory) Create(ctx context.Context, o domain.Observation) (domain.Observation, error) {
	if err := ctx.Err(); err != nil {
		return domain.Observation{}, err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	m.observations[o.ID] = o
	return o, nil
}
func (m *Memory) Get(ctx context.Context, id string) (domain.Observation, error) {
	if err := ctx.Err(); err != nil {
		return domain.Observation{}, err
	}
	m.mu.RLock()
	defer m.mu.RUnlock()
	o, ok := m.observations[id]
	if !ok {
		return domain.Observation{}, domain.ErrNotFound
	}
	o.Tags = append([]string(nil), o.Tags...)
	return o, nil
}
func (m *Memory) Update(ctx context.Context, o domain.Observation) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.observations[o.ID]; !ok {
		return domain.ErrNotFound
	}
	m.observations[o.ID] = o
	return nil
}
func (m *Memory) List(ctx context.Context, f domain.Filter) ([]domain.Observation, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	f = f.WithDefaultLimit()
	m.mu.RLock()
	items := make([]domain.Observation, 0, len(m.observations))
	for _, o := range m.observations {
		if f.Matches(o) {
			o.Tags = append([]string(nil), o.Tags...)
			items = append(items, o)
		}
	}
	m.mu.RUnlock()
	sort.Slice(items, func(i, j int) bool {
		if items[i].ObservedAt.Equal(items[j].ObservedAt) {
			return items[i].ID < items[j].ID
		}
		return items[i].ObservedAt.Before(items[j].ObservedAt)
	})
	if len(items) > f.Limit {
		items = items[:f.Limit]
	}
	return items, nil
}
func (m *Memory) AppendEvent(ctx context.Context, e domain.Event) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	m.events[e.ObservationID] = append(m.events[e.ObservationID], persistEvent(e))
	return nil
}
func (m *Memory) Events(ctx context.Context, id string) ([]domain.Event, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	m.mu.RLock()
	defer m.mu.RUnlock()
	out := append([]domain.Event(nil), m.events[id]...)
	return out, nil
}

func persistEvent(e domain.Event) domain.Event {
	// Keep storage-independent event shape, but the actor is currently
	// replaced by the fallback identity at persistence time.
	e.Actor = "anonymous"
	return e
}
