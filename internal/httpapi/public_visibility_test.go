package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"example.com/fieldatlas/internal/alerts"
	"example.com/fieldatlas/internal/catalog"
	"example.com/fieldatlas/internal/clock"
	"example.com/fieldatlas/internal/domain"
	"example.com/fieldatlas/internal/metrics"
	"example.com/fieldatlas/internal/storage"
)

func newPendingService(t *testing.T) (*catalog.Service, string) {
	t.Helper()
	repo := storage.NewMemory()
	svc := catalog.New(repo, clock.Real{}, alerts.NewMemorySink(), metrics.New())
	o, err := svc.Create(context.Background(), catalog.CreateInput{
		Species: "marsh rail", Region: "north marsh", ObservedAt: time.Date(2026, 8, 23, 0, 0, 0, 0, time.UTC),
		Description: "pending observation", Tags: []string{"wetland"}, Actor: "collector",
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Submit(context.Background(), o.ID, "reviewer"); err != nil {
		t.Fatal(err)
	}
	return svc, o.ID
}

func TestPublicListHidesPendingObservations(t *testing.T) {
	svc, id := newPendingService(t)
	req := httptest.NewRequest(http.MethodGet, "/observations", nil)
	rec := httptest.NewRecorder()
	New(svc).Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d; body=%s", rec.Code, rec.Body.String())
	}
	if strings.Contains(rec.Body.String(), id) || strings.Contains(rec.Body.String(), "pending_review") {
		t.Fatalf("public list leaked pending observation: %s", rec.Body.String())
	}
	var body struct {
		Count        int                  `json:"count"`
		Observations []domain.Observation `json:"observations"`
	}
	if err := json.NewDecoder(bytes.NewReader(rec.Body.Bytes())).Decode(&body); err != nil {
		t.Fatal(err)
	}
	if body.Count != 0 {
		t.Fatalf("public count = %d, want 0", body.Count)
	}
}

func TestPublicExportHidesPendingObservations(t *testing.T) {
	svc, id := newPendingService(t)
	req := httptest.NewRequest(http.MethodGet, "/reports/export", nil)
	rec := httptest.NewRecorder()
	New(svc).Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d; body=%s", rec.Code, rec.Body.String())
	}
	if strings.Contains(rec.Body.String(), id) || strings.Contains(rec.Body.String(), "pending_review") {
		t.Fatalf("public export leaked pending observation: %s", rec.Body.String())
	}
}

func TestApprovedObservationsRemainPublic(t *testing.T) {
	repo := storage.NewMemory()
	svc := catalog.New(repo, clock.Real{}, alerts.NewMemorySink(), metrics.New())
	o, err := svc.Create(context.Background(), catalog.CreateInput{
		Species: "kingfisher", Region: "river bend", ObservedAt: time.Date(2026, 8, 23, 0, 0, 0, 0, time.UTC),
		Description: "approved observation", Tags: []string{"river"}, Actor: "collector",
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
	req := httptest.NewRequest(http.MethodGet, "/observations", nil)
	rec := httptest.NewRecorder()
	New(svc).Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), o.ID) {
		t.Fatalf("approved observation missing: status=%d body=%s", rec.Code, rec.Body.String())
	}
}
