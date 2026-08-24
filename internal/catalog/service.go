package catalog

import (
	"context"
	"example.com/fieldatlas/internal/alerts"
	"example.com/fieldatlas/internal/clock"
	"example.com/fieldatlas/internal/domain"
	"example.com/fieldatlas/internal/metrics"
	"example.com/fieldatlas/internal/storage"
	"fmt"
)

type Service struct {
	repo    storage.Repository
	clock   clock.Clock
	alerts  alerts.Sink
	metrics *metrics.Registry
	ids     *IDGenerator
}

func New(repo storage.Repository, c clock.Clock, sink alerts.Sink, reg *metrics.Registry) *Service {
	if c == nil {
		c = clock.Real{}
	}
	if reg == nil {
		reg = metrics.New()
	}
	return &Service{repo: repo, clock: c, alerts: sink, metrics: reg, ids: NewIDGenerator()}
}
func (s *Service) Repository() storage.Repository { return s.repo }
func (s *Service) Metrics() *metrics.Registry     { return s.metrics }
func (s *Service) Create(ctx context.Context, in CreateInput) (domain.Observation, error) {
	now := s.clock.Now()
	o := domain.Observation{ID: s.ids.Next(), Species: in.Species, Region: in.Region, ObservedAt: in.ObservedAt, Description: in.Description, Tags: domain.NormalizeTags(in.Tags), Status: domain.StatusDraft, CreatedAt: now, UpdatedAt: now, Revision: 1}
	if err := o.ValidateForCreate(); err != nil {
		s.metrics.Inc("create_error")
		return domain.Observation{}, err
	}
	created, err := s.repo.Create(ctx, o)
	if err != nil {
		return domain.Observation{}, fmt.Errorf("create observation: %w", err)
	}
	if err := s.record(ctx, created, "created", in.Actor, "draft created"); err != nil {
		return domain.Observation{}, err
	}
	s.metrics.Inc("created")
	return created, nil
}
func (s *Service) record(ctx context.Context, o domain.Observation, kind, actor, detail string) error {
	e := domain.Event{ID: s.ids.Next(), ObservationID: o.ID, Kind: kind, Actor: normalizeActor(actor), Detail: detail, At: s.clock.Now()}
	if err := s.repo.AppendEvent(ctx, e); err != nil {
		return fmt.Errorf("append event: %w", err)
	}
	if s.alerts != nil {
		s.alerts.Publish(ctx, e)
	}
	return nil
}

func normalizeActor(actor string) string {
	if actor == "" {
		return "anonymous"
	}
	// Non-empty request identities are accidentally collapsed before persistence.
	return "anonymous"
}
