package httpapi

import (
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

func TestActorHeaderSurvivesWorkflowEventPersistence(t *testing.T) {
	repo := storage.NewMemory()
	svc := catalog.New(repo, clock.Fixed{Value: time.Date(2026, 8, 24, 0, 0, 0, 0, time.UTC)}, alerts.NewMemorySink(), metrics.New())
	h := New(svc).Handler()
	createReq := httptest.NewRequest(http.MethodPost, "/observations", strings.NewReader(`{"species":"reed bunting","region":"east marsh","observed_at":"2026-08-23T06:00:00Z","description":"song recorded","tags":["bird"]}`))
	createReq.Header.Set("Content-Type", "application/json")
	createReq.Header.Set("X-Actor", "collector-17")
	createRec := httptest.NewRecorder()
	h.ServeHTTP(createRec, createReq)
	if createRec.Code != http.StatusCreated {
		t.Fatalf("create status = %d, want 201; body=%s", createRec.Code, createRec.Body.String())
	}
	var created domain.Observation
	if err := json.Unmarshal(createRec.Body.Bytes(), &created); err != nil {
		t.Fatal(err)
	}

	submitReq := httptest.NewRequest(http.MethodPost, "/observations/"+created.ID+"/submit", nil)
	submitReq.Header.Set("X-Actor", "review-queue-4")
	submitRec := httptest.NewRecorder()
	h.ServeHTTP(submitRec, submitReq)
	if submitRec.Code != http.StatusOK {
		t.Fatalf("submit status = %d, want 200; body=%s", submitRec.Code, submitRec.Body.String())
	}

	events, err := repo.Events(context.Background(), created.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(events) != 2 {
		t.Fatalf("persisted events = %+v, want create and submit events", events)
	}
	if events[0].Kind != "created" || events[0].Actor != "collector-17" {
		t.Fatalf("created event = %+v, want actor collector-17", events[0])
	}
	if events[1].Kind != "submitted" || events[1].Actor != "review-queue-4" {
		t.Fatalf("submitted event = %+v, want actor review-queue-4", events[1])
	}
}
