package httpapi

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"example.com/fieldatlas/internal/alerts"
	"example.com/fieldatlas/internal/catalog"
	"example.com/fieldatlas/internal/clock"
	"example.com/fieldatlas/internal/domain"
	"example.com/fieldatlas/internal/metrics"
	"example.com/fieldatlas/internal/storage"
)

func TestCanceledContextStopsEveryExportLayer(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	repo := storage.NewMemory()
	if _, err := repo.List(ctx, domain.Filter{}); !errors.Is(err, context.Canceled) {
		t.Fatalf("storage List error = %v, want context.Canceled", err)
	}
	svc := catalog.New(repo, clock.Real{}, alerts.NewMemorySink(), metrics.New())
	if _, err := svc.Search(ctx, domain.Filter{}); !errors.Is(err, context.Canceled) {
		t.Fatalf("catalog Search error = %v, want context.Canceled", err)
	}
	if _, err := svc.Export(ctx, domain.Filter{}); !errors.Is(err, context.Canceled) {
		t.Fatalf("catalog Export error = %v, want context.Canceled", err)
	}
	req := httptest.NewRequest(http.MethodGet, "/reports/export", nil).WithContext(ctx)
	rec := httptest.NewRecorder()
	New(svc).Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("canceled HTTP export status = %d, want %d; body=%s", rec.Code, http.StatusInternalServerError, rec.Body.String())
	}
}

func TestActiveContextAllowsExport(t *testing.T) {
	repo := storage.NewMemory()
	svc := catalog.New(repo, clock.Real{}, alerts.NewMemorySink(), metrics.New())
	req := httptest.NewRequest(http.MethodGet, "/reports/export", nil)
	rec := httptest.NewRecorder()
	New(svc).Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("active HTTP export status = %d, want %d; body=%s", rec.Code, http.StatusOK, rec.Body.String())
	}
}
