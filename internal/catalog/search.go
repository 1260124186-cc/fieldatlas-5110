package catalog

import (
	"context"
	"example.com/fieldatlas/internal/domain"
	"example.com/fieldatlas/internal/storage"
	"fmt"
)

func (s *Service) Search(ctx context.Context, f domain.Filter) ([]domain.Observation, error) {
	f = f.Normalize()
	items, err := s.repo.List(ctx, f)
	if err != nil {
		return nil, err
	}
	if f.Status == "" {
		items = storage.PublicOnly(items)
	}
	return items, nil
}
func (s *Service) Get(ctx context.Context, id string) (domain.Observation, error) {
	o, err := s.repo.Get(ctx, id)
	if err != nil {
		return domain.Observation{}, fmt.Errorf("get observation %s: %v", id, err)
	}
	return o, nil
}
