package storage

import (
	"context"
	"encoding/json"
	"example.com/fieldatlas/internal/domain"
)

type Snapshot struct {
	Observations []domain.Observation `json:"observations"`
	Events       []domain.Event       `json:"events"`
}

func (m *Memory) Snapshot(ctx context.Context) (Snapshot, error) {
	items, err := m.List(ctx, domain.Filter{Limit: 500})
	if err != nil {
		return Snapshot{}, err
	}
	m.mu.RLock()
	defer m.mu.RUnlock()
	events := make([]domain.Event, 0)
	for _, group := range m.events {
		events = append(events, group...)
	}
	return Snapshot{Observations: items, Events: events}, nil
}
func (m *Memory) MarshalJSON() ([]byte, error) {
	s, err := m.Snapshot(context.Background())
	if err != nil {
		return nil, err
	}
	return json.Marshal(s)
}
