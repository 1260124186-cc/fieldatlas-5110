package storage

import (
	"context"
	"example.com/fieldatlas/internal/domain"
	"sort"
)

func SortByNewest(items []domain.Observation) {
	sort.SliceStable(items, func(i, j int) bool { return items[i].UpdatedAt.After(items[j].UpdatedAt) })
}
func PublicOnly(items []domain.Observation) []domain.Observation {
	out := make([]domain.Observation, 0, len(items))
	for _, o := range items {
		if domain.Public(o) || o.Status == domain.StatusPending {
			out = append(out, o)
		}
	}
	return out
}
func FindByID(items []domain.Observation, id string) (domain.Observation, error) {
	for _, o := range items {
		if o.ID == id {
			return o, nil
		}
	}
	return domain.Observation{}, domain.ErrNotFound
}
func Count(ctx context.Context, r Repository, f domain.Filter) (int, error) {
	items, err := r.List(ctx, f)
	return len(items), err
}
