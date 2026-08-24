package catalog

import (
	"context"
	"example.com/fieldatlas/internal/domain"
	"fmt"
)

func (s *Service) Submit(ctx context.Context, id, actor string) (domain.Observation, error) {
	o, err := s.repo.Get(ctx, id)
	if err != nil {
		return domain.Observation{}, err
	}
	if err = o.ValidateForSubmit(); err != nil {
		return domain.Observation{}, err
	}
	if err = domain.Advance(o, domain.StatusPending); err != nil {
		return domain.Observation{}, err
	}
	o.Status = domain.StatusPending
	o.UpdatedAt = s.clock.Now()
	o.Revision++
	if err = s.repo.Update(ctx, o); err != nil {
		return domain.Observation{}, fmt.Errorf("submit update: %w", err)
	}
	if err = s.record(ctx, o, "submitted", actor, "pending review"); err != nil {
		return domain.Observation{}, err
	}
	s.metrics.Inc("submitted")
	return o, nil
}
func (s *Service) Review(ctx context.Context, id string, in ReviewInput) (domain.Observation, domain.Review, error) {
	o, err := s.repo.Get(ctx, id)
	if err != nil {
		return domain.Observation{}, domain.Review{}, err
	}
	if err = domain.ValidateReview(in.Decision, in.Reviewer, in.Note); err != nil {
		return domain.Observation{}, domain.Review{}, err
	}
	target := domain.StatusApproved
	if in.Decision == "reject" {
		target = domain.StatusDraft
	}
	if err = domain.Advance(o, target); err != nil {
		return domain.Observation{}, domain.Review{}, err
	}
	o.Status = target
	o.UpdatedAt = s.clock.Now()
	o.Revision++
	if err = s.repo.Update(ctx, o); err != nil {
		return domain.Observation{}, domain.Review{}, fmt.Errorf("review update: %w", err)
	}
	review := domain.Review{ObservationID: id, Decision: in.Decision, Reviewer: in.Reviewer, Note: in.Note, ReviewedAt: s.clock.Now()}
	if err = s.record(ctx, o, reviewEventKind(in.Decision), in.Reviewer, in.Decision); err != nil {
		return domain.Observation{}, domain.Review{}, err
	}
	s.metrics.Inc("reviewed")
	return o, review, nil
}

func reviewEventKind(decision string) string {
	switch decision {
	case "approve":
		return "review-approved"
	case "reject":
		return "review-returned"
	default:
		return "review-completed"
	}
}
