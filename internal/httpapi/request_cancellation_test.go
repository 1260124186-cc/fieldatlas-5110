package httpapi_test

import (
	"bytes"
	"context"
	"errors"
	"example.com/fieldatlas/internal/alerts"
	"example.com/fieldatlas/internal/catalog"
	"example.com/fieldatlas/internal/clock"
	"example.com/fieldatlas/internal/domain"
	"example.com/fieldatlas/internal/httpapi"
	"example.com/fieldatlas/internal/metrics"
	"example.com/fieldatlas/internal/storage"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestCancelledCreateRequestDoesNotPersistOrReportSuccess(t *testing.T) {
	repo := storage.NewMemory()
	handler := httpapi.New(newCancellationService(repo)).Handler()

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	body := bytes.NewBufferString(`{"species":"Northern goshawk","region":"Ridge Basin","observed_at":"2025-03-14T09:30:00Z","description":"Observed from the east trail.","tags":["canopy"]}`)
	req := httptest.NewRequest(http.MethodPost, "/observations", body).WithContext(ctx)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code == http.StatusCreated {
		t.Fatalf("cancelled create status = %d, must not report %d", rec.Code, http.StatusCreated)
	}
	items, err := repo.List(context.Background(), domain.Filter{})
	if err != nil {
		t.Fatalf("list persisted observations: %v", err)
	}
	if len(items) != 0 {
		t.Fatalf("cancelled create persisted %d observations, want none", len(items))
	}
}

type cancellationMarker struct{}

type cancelAfterMarkedCreateRepository struct {
	*storage.Memory
	marker any
	cancel context.CancelFunc
}

func (r *cancelAfterMarkedCreateRepository) Create(ctx context.Context, o domain.Observation) (domain.Observation, error) {
	created, err := r.Memory.Create(ctx, o)
	if err == nil && ctx.Value(cancellationMarker{}) == r.marker {
		r.cancel()
	}
	return created, err
}

func TestCancelledDuringCreateStopsEventRecording(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	marker := &struct{}{}
	repo := &cancelAfterMarkedCreateRepository{Memory: storage.NewMemory(), marker: marker, cancel: cancel}
	service := newCancellationService(repo)

	_, err := service.Create(context.WithValue(ctx, cancellationMarker{}, marker), catalog.CreateInput{
		Species:     "Northern goshawk",
		Region:      "Ridge Basin",
		ObservedAt:  time.Date(2025, time.March, 14, 9, 30, 0, 0, time.UTC),
		Description: "Observed from the east trail.",
		Tags:        []string{"canopy"},
		Actor:       "field-researcher",
	})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("create error = %v, want cancellation after persistence", err)
	}
	items, listErr := repo.List(context.Background(), domain.Filter{})
	if listErr != nil || len(items) != 1 {
		t.Fatalf("load persisted observation after cancellation: items=%d err=%v", len(items), listErr)
	}
	events, eventErr := repo.Events(context.Background(), items[0].ID)
	if eventErr != nil {
		t.Fatalf("load events: %v", eventErr)
	}
	if len(events) != 0 {
		t.Fatalf("cancelled create recorded %d events, want none", len(events))
	}
}

func TestCancelledMemoryCreateDoesNotWriteObservation(t *testing.T) {
	repo := storage.NewMemory()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := repo.Create(ctx, domain.Observation{ID: "cancelled-observation"})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("memory create error = %v, want context cancellation", err)
	}
	_, err = repo.Get(context.Background(), "cancelled-observation")
	if !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("cancelled memory create left an observation behind: %v", err)
	}
}

func newCancellationService(repo storage.Repository) *catalog.Service {
	return catalog.New(
		repo,
		clock.Fixed{Value: time.Date(2025, time.March, 14, 12, 0, 0, 0, time.UTC)},
		alerts.NewMemorySink(),
		metrics.New(),
	)
}
