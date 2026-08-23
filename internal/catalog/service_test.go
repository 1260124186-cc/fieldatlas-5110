package catalog

import (
	"context"
	"example.com/fieldatlas/internal/alerts"
	"example.com/fieldatlas/internal/clock"
	"example.com/fieldatlas/internal/domain"
	"example.com/fieldatlas/internal/metrics"
	"example.com/fieldatlas/internal/storage"
	"testing"
	"time"
)

func TestWorkflow(t *testing.T) {
	m := storage.NewMemory()
	s := New(m, clock.Fixed{Value: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)}, alerts.NewMemorySink(), metrics.New())
	o, err := s.Create(context.Background(), CreateInput{Species: "owl", Region: "west", ObservedAt: time.Now(), Description: "call", Tags: []string{"bird"}})
	if err != nil {
		t.Fatal(err)
	}
	o, err = s.Submit(context.Background(), o.ID, "ranger")
	if err != nil || o.Status != domain.StatusPending {
		t.Fatalf("%v %v", o, err)
	}
	o, _, err = s.Review(context.Background(), o.ID, ReviewInput{Decision: "approve", Reviewer: "reviewer"})
	if err != nil || o.Status != domain.StatusApproved {
		t.Fatalf("%v %v", o, err)
	}
}
