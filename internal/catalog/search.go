package catalog

import (
	"context"
	"example.com/fieldatlas/internal/domain"
	"example.com/fieldatlas/internal/storage"
)

func (s *Service) Search(ctx context.Context, f domain.Filter) ([]domain.Observation, error) {
	f = f.Normalize()
	items, err := s.repo.List(ctx, f)
	if err != nil {
		return nil, err
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if f.Status == "" {
		items = storage.PublicOnly(items)
	}
	return items, nil
}
func (s *Service) Get(ctx context.Context, id string) (domain.Observation, error) {
	return s.repo.Get(ctx, id)
}
