package httpapi

import (
	"context"
	"encoding/json"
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

func approvedObservation(t *testing.T, svc *catalog.Service, species string) domain.Observation {
	t.Helper()
	o, err := svc.Create(context.Background(), catalog.CreateInput{
		Species: species, Region: "coastal reedbed", ObservedAt: time.Date(2026, 8, 23, 6, 0, 0, 0, time.UTC),
		Description: "observation for export", Tags: []string{"bird"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Submit(context.Background(), o.ID, "field-team"); err != nil {
		t.Fatal(err)
	}
	o, _, err = svc.Review(context.Background(), o.ID, catalog.ReviewInput{Decision: "approve", Reviewer: "ranger"})
	if err != nil {
		t.Fatal(err)
	}
	return o
}

func TestSingleObservationExportReturnsOnlyRequestedRecord(t *testing.T) {
	svc := catalog.New(storage.NewMemory(), clock.Fixed{Value: time.Date(2026, 8, 24, 0, 0, 0, 0, time.UTC)}, alerts.NewMemorySink(), metrics.New())
	wanted := approvedObservation(t, svc, "reed bunting")
	other := approvedObservation(t, svc, "marsh harrier")

	req := httptest.NewRequest(http.MethodGet, "/observations/"+wanted.ID+"/export", nil)
	rec := httptest.NewRecorder()
	New(svc).Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("single export status = %d, want 200; body=%s", rec.Code, rec.Body.String())
	}
	var got domain.Digest
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if got.Count != 1 || len(got.Observations) != 1 || got.Observations[0].ID != wanted.ID {
		t.Fatalf("single export = count %d observations %+v, want only %s", got.Count, got.Observations, wanted.ID)
	}
	if got.Observations[0].ID == other.ID {
		t.Fatal("single export returned the other observation")
	}
}

func TestStatusReportIncludesRequestedNonPublicState(t *testing.T) {
	svc := catalog.New(storage.NewMemory(), clock.Fixed{Value: time.Date(2026, 8, 24, 0, 0, 0, 0, time.UTC)}, alerts.NewMemorySink(), metrics.New())
	draft, err := svc.Create(context.Background(), catalog.CreateInput{
		Species: "night heron", Region: "river bend", ObservedAt: time.Date(2026, 8, 23, 9, 0, 0, 0, time.UTC),
		Description: "draft awaiting tags", Tags: nil,
	})
	if err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest(http.MethodGet, "/reports/export?status=draft", nil)
	rec := httptest.NewRecorder()
	New(svc).Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("draft report status = %d, want 200; body=%s", rec.Code, rec.Body.String())
	}
	var got domain.Digest
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if got.Count != 1 || len(got.Observations) != 1 || got.Observations[0].ID != draft.ID || got.Observations[0].Status != domain.StatusDraft {
		t.Fatalf("draft report = %+v, want draft %s", got, draft.ID)
	}
}
