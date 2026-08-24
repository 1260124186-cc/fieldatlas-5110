package httpapi

import (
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

func reviewAlertServer() (http.Handler, *alerts.Queue) {
	repo := storage.NewMemory()
	queue := alerts.NewQueue()
	router := alerts.NewRouter(alerts.DefaultRules(), queue)
	svc := catalog.New(repo, clock.Fixed{Value: time.Date(2026, 8, 23, 0, 0, 0, 0, time.UTC)}, router, metrics.New())
	return New(svc).Handler(), queue
}

func createPendingObservation(t *testing.T, h http.Handler) string {
	t.Helper()
	create := httptest.NewRequest(http.MethodPost, "/observations", strings.NewReader(`{"species":"marsh harrier","region":"north fen","observed_at":"2026-08-20T06:00:00Z","description":"low flight","tags":["raptor"]}`))
	create.Header.Set("Content-Type", "application/json")
	createRec := httptest.NewRecorder()
	h.ServeHTTP(createRec, create)
	if createRec.Code != http.StatusCreated {
		t.Fatalf("create status=%d body=%s", createRec.Code, createRec.Body.String())
	}
	var created domain.Observation
	if err := json.Unmarshal(createRec.Body.Bytes(), &created); err != nil {
		t.Fatal(err)
	}
	submit := httptest.NewRequest(http.MethodPost, "/observations/"+created.ID+"/submit", nil)
	submitRec := httptest.NewRecorder()
	h.ServeHTTP(submitRec, submit)
	if submitRec.Code != http.StatusOK {
		t.Fatalf("submit status=%d body=%s", submitRec.Code, submitRec.Body.String())
	}
	return created.ID
}

func TestCompletedReviewReachesDefaultAlertQueue(t *testing.T) {
	h, queue := reviewAlertServer()
	id := createPendingObservation(t, h)
	review := httptest.NewRequest(http.MethodPost, "/observations/"+id+"/review", strings.NewReader(`{"decision":"approve","reviewer":"reviewer-9"}`))
	review.Header.Set("Content-Type", "application/json")
	reviewRec := httptest.NewRecorder()
	h.ServeHTTP(reviewRec, review)
	if reviewRec.Code != http.StatusOK {
		t.Fatalf("review status=%d body=%s", reviewRec.Code, reviewRec.Body.String())
	}
	found := false
	for _, event := range queue.Drain(0) {
		if event.ObservationID == id && event.Kind == "reviewed" && event.Detail == "approve" {
			found = true
		}
	}
	if !found {
		t.Fatal("approved review was not delivered through the default alert queue")
	}
}

func TestCreateAndSubmitRemainRoutableThroughPublicEndpoints(t *testing.T) {
	h, queue := reviewAlertServer()
	_ = createPendingObservation(t, h)
	kinds := queue.PendingKinds()
	if kinds["created"] != 1 || kinds["submitted"] != 1 {
		t.Fatalf("default queue kinds=%v, want one created and one submitted event", kinds)
	}
}
