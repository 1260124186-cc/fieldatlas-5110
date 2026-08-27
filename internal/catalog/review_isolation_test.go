package catalog

import (
	"context"
	"errors"
	"example.com/fieldatlas/internal/alerts"
	"example.com/fieldatlas/internal/clock"
	"example.com/fieldatlas/internal/domain"
	"example.com/fieldatlas/internal/metrics"
	"example.com/fieldatlas/internal/storage"
	"testing"
	"time"
)

func TestReviewIsolationCatalog(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	repo := storage.NewMemory()
	svc := New(repo, clock.Fixed{Value: time.Date(2026, 8, 23, 12, 0, 0, 0, time.UTC)}, alerts.NewMemorySink(), metrics.New())

	first := createPendingForReviewIsolation(t, ctx, svc, "owl")
	if _, _, err := svc.Review(ctx, first.ID, ReviewInput{Decision: "reject", Reviewer: "reviewer-a", Note: "needs a clearer location"}); err != nil {
		t.Fatalf("prime review: %v", err)
	}

	second := createPendingForReviewIsolation(t, ctx, svc, "fox")
	if _, _, err := svc.Review(ctx, second.ID, ReviewInput{Decision: "reject", Reviewer: "reviewer-b"}); !errors.Is(err, domain.ErrMissingNote) {
		t.Fatalf("missing rejection note error = %v, want %v", err, domain.ErrMissingNote)
	}

	stored, err := svc.Get(ctx, second.ID)
	if err != nil {
		t.Fatalf("get second observation: %v", err)
	}
	if stored.Status != domain.StatusPending {
		t.Fatalf("second observation status = %q, want %q", stored.Status, domain.StatusPending)
	}
	events, err := svc.History(ctx, second.ID)
	if err != nil {
		t.Fatalf("read second observation history: %v", err)
	}
	for _, event := range events {
		if event.Kind == "reviewed" {
			t.Fatalf("invalid review unexpectedly recorded event: %#v", event)
		}
	}
}

func createPendingForReviewIsolation(t *testing.T, ctx context.Context, svc *Service, species string) domain.Observation {
	t.Helper()
	o, err := svc.Create(ctx, CreateInput{
		Species:     species,
		Region:      "north-range",
		ObservedAt:  time.Date(2026, 8, 22, 10, 0, 0, 0, time.UTC),
		Description: "field observation for review isolation",
		Tags:        []string{"wildlife"},
		Actor:       "field-agent",
	})
	if err != nil {
		t.Fatalf("create %s observation: %v", species, err)
	}
	o, err = svc.Submit(ctx, o.ID, "field-agent")
	if err != nil {
		t.Fatalf("submit %s observation: %v", species, err)
	}
	if o.Status != domain.StatusPending {
		t.Fatalf("submitted observation status = %q, want %q", o.Status, domain.StatusPending)
	}
	return o
}
