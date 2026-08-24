package catalog

import (
	"context"
	"testing"
	"time"

	"example.com/fieldatlas/internal/alerts"
	"example.com/fieldatlas/internal/clock"
	"example.com/fieldatlas/internal/metrics"
	"example.com/fieldatlas/internal/storage"
)

func TestCompletedReviewReachesDefaultAlertQueue(t *testing.T) {
	queue := alerts.NewQueue()
	router := alerts.NewRouter(alerts.DefaultRules(), queue)
	service := New(storage.NewMemory(), clock.Fixed{Value: time.Date(2026, 8, 24, 0, 0, 0, 0, time.UTC)}, router, metrics.New())
	observation, err := service.Create(context.Background(), CreateInput{
		Species: "river otter", Region: "north marsh", ObservedAt: time.Date(2026, 8, 23, 8, 0, 0, 0, time.UTC),
		Description: "review routing sample", Tags: []string{"mammal"}, Actor: "collector-11",
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := service.Submit(context.Background(), observation.ID, "collector-11"); err != nil {
		t.Fatal(err)
	}
	if _, _, err := service.Review(context.Background(), observation.ID, ReviewInput{Decision: "approve", Reviewer: "reviewer-3", Note: "verified"}); err != nil {
		t.Fatal(err)
	}

	events := queue.DrainKinds(map[string]bool{"reviewed": true})
	if len(events) != 1 || events[0].ObservationID != observation.ID || events[0].Kind != "reviewed" || events[0].Actor != "reviewer-3" {
		t.Fatalf("completed-review alerts = %+v, want one reviewed alert for %s from reviewer-3", events, observation.ID)
	}
}
