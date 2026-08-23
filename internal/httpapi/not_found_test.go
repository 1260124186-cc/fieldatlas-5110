package httpapi

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"example.com/fieldatlas/internal/alerts"
	"example.com/fieldatlas/internal/catalog"
	"example.com/fieldatlas/internal/clock"
	"example.com/fieldatlas/internal/domain"
	"example.com/fieldatlas/internal/metrics"
	"example.com/fieldatlas/internal/storage"
)

func TestNotFoundSentinelSurvivesHTTPFlow(t *testing.T) {
	repo := storage.NewMemory()
	if _, err := repo.Get(context.Background(), "missing"); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("storage error must preserve ErrNotFound: %v", err)
	}
	svc := catalog.New(repo, clock.Real{}, alerts.NewMemorySink(), metrics.New())
	if _, err := svc.Get(context.Background(), "missing"); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("catalog error must preserve ErrNotFound: %v", err)
	}
	handler := New(svc).Handler()
	for _, tc := range []struct {
		name   string
		method string
		path   string
	}{
		{name: "export", method: http.MethodGet, path: "/observations/missing/export"},
		{name: "submit", method: http.MethodPost, path: "/observations/missing/submit"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(tc.method, tc.path, nil)
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, req)
			if rec.Code != http.StatusNotFound {
				t.Fatalf("status = %d, want %d; body=%s", rec.Code, http.StatusNotFound, rec.Body.String())
			}
		})
	}
}

func TestExistingObservationExportStillReturnsSuccess(t *testing.T) {
	repo := storage.NewMemory()
	svc := catalog.New(repo, clock.Real{}, alerts.NewMemorySink(), metrics.New())
	o, err := svc.Create(context.Background(), catalog.CreateInput{
		Species: "reed bunting", Region: "east marsh", ObservedAt: time.Date(2026, 8, 23, 0, 0, 0, 0, time.UTC),
		Description: "known public observation", Tags: []string{"marsh"}, Actor: "collector",
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Submit(context.Background(), o.ID, "reviewer"); err != nil {
		t.Fatal(err)
	}
	if _, _, err := svc.Review(context.Background(), o.ID, catalog.ReviewInput{Decision: "approve", Reviewer: "reviewer"}); err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest(http.MethodGet, "/observations/"+o.ID+"/export", nil)
	rec := httptest.NewRecorder()
	New(svc).Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d; body=%s", rec.Code, http.StatusOK, rec.Body.String())
	}
}
