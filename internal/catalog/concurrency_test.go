package catalog

import (
	"context"
	"fmt"
	"sync"
	"testing"
	"time"

	"example.com/fieldatlas/internal/alerts"
	"example.com/fieldatlas/internal/clock"
	"example.com/fieldatlas/internal/metrics"
	"example.com/fieldatlas/internal/storage"
)

func TestConcurrentCreatesHaveUniqueIDs(t *testing.T) {
	svc := New(storage.NewMemory(), clock.Real{}, alerts.NewMemorySink(), metrics.New())
	const total = 32
	start := make(chan struct{})
	results := make(chan string, total)
	errs := make(chan error, total)
	var wg sync.WaitGroup
	for i := 0; i < total; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			<-start
			o, err := svc.Create(context.Background(), CreateInput{
				Species: fmt.Sprintf("heron-%d", i), Region: "north meadow",
				ObservedAt:  time.Date(2026, 8, 23, 0, 0, 0, 0, time.UTC),
				Description: "concurrent field observation", Actor: "collector",
			})
			if err != nil {
				errs <- err
				return
			}
			results <- o.ID
		}(i)
	}
	close(start)
	wg.Wait()
	close(results)
	close(errs)
	for err := range errs {
		t.Errorf("Create returned error: %v", err)
	}
	seen := map[string]bool{}
	for id := range results {
		if seen[id] {
			t.Fatalf("duplicate observation ID: %s", id)
		}
		seen[id] = true
	}
	if len(seen) != total {
		t.Fatalf("successful creates = %d, want %d", len(seen), total)
	}
	for id := range seen {
		events, err := svc.History(context.Background(), id)
		if err != nil {
			t.Fatalf("history for %s: %v", id, err)
		}
		if len(events) != 1 || events[0].ObservationID != id {
			t.Fatalf("events for %s = %#v, want one matching create event", id, events)
		}
	}
}

func TestSequentialCreatesRemainUnique(t *testing.T) {
	svc := New(storage.NewMemory(), clock.Real{}, alerts.NewMemorySink(), metrics.New())
	const total = 4
	seen := map[string]bool{}
	for i := 0; i < total; i++ {
		o, err := svc.Create(context.Background(), CreateInput{
			Species: fmt.Sprintf("egret-%d", i), Region: "south meadow",
			ObservedAt:  time.Date(2026, 8, 23, 0, 0, 0, 0, time.UTC),
			Description: "sequential field observation", Actor: "collector",
		})
		if err != nil {
			t.Fatal(err)
		}
		if seen[o.ID] {
			t.Fatalf("duplicate sequential observation ID: %s", o.ID)
		}
		seen[o.ID] = true
	}
}
