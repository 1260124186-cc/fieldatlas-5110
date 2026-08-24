package catalog

import (
	"context"
	"example.com/fieldatlas/internal/domain"
	"fmt"
)

type BatchResult struct {
	Created []domain.Observation `json:"created"`
	Failed  []string             `json:"failed"`
}

func (s *Service) CreateBatch(ctx context.Context, inputs []CreateInput) (BatchResult, error) {
	out := BatchResult{Created: make([]domain.Observation, 0, len(inputs)), Failed: make([]string, 0)}
	for idx, in := range inputs {
		o, err := s.Create(ctx, in)
		if err != nil {
			out.Failed = append(out.Failed, fmt.Sprintf("%d: %v", idx, err))
			continue
		}
		out.Created = append(out.Created, o)
	}
	if err := ctx.Err(); err != nil {
		return out, err
	}
	return out, nil
}
func (s *Service) SubmitBatch(ctx context.Context, ids []string, actor string) BatchResult {
	out := BatchResult{Created: make([]domain.Observation, 0, len(ids)), Failed: make([]string, 0)}
	for _, id := range ids {
		o, err := s.Submit(ctx, id, actor)
		if err != nil {
			out.Failed = append(out.Failed, fmt.Sprintf("%s: %v", id, err))
			continue
		}
		out.Created = append(out.Created, o)
	}
	return out
}
