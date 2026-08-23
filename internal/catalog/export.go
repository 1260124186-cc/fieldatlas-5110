package catalog

import (
	"context"
	"encoding/json"
	"example.com/fieldatlas/internal/domain"
	"fmt"
	"time"
)

func (s *Service) Export(ctx context.Context, f domain.Filter) ([]byte, error) {
	items, err := s.Search(ctx, f)
	if err != nil {
		return nil, err
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	d := domain.Digest{GeneratedAt: s.clock.Now(), Count: len(items), Observations: items}
	b, err := json.MarshalIndent(d, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("marshal digest: %w", err)
	}
	return b, nil
}
func (s *Service) Events(ctx context.Context, id string) ([]domain.Event, error) {
	return s.repo.Events(ctx, id)
}
func digestDate(now time.Time) string { return now.UTC().Format("2006-01-02") }
