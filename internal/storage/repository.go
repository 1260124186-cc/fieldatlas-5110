package storage

import (
	"context"
	"example.com/fieldatlas/internal/domain"
)

type Repository interface {
	Create(context.Context, domain.Observation) (domain.Observation, error)
	Get(context.Context, string) (domain.Observation, error)
	Update(context.Context, domain.Observation) error
	List(context.Context, domain.Filter) ([]domain.Observation, error)
	AppendEvent(context.Context, domain.Event) error
	Events(context.Context, string) ([]domain.Event, error)
}

// EventReader is the audit-facing view of persisted workflow metadata.
type EventReader interface {
	Events(context.Context, string) ([]domain.Event, error)
}
