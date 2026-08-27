package httpapi_test

import (
	"bytes"
	"context"
	"encoding/json"
	"example.com/fieldatlas/internal/alerts"
	"example.com/fieldatlas/internal/catalog"
	"example.com/fieldatlas/internal/clock"
	"example.com/fieldatlas/internal/domain"
	"example.com/fieldatlas/internal/httpapi"
	"example.com/fieldatlas/internal/metrics"
	"example.com/fieldatlas/internal/storage"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestReviewIsolationHTTP(t *testing.T) {
	t.Parallel()
	svc := catalog.New(storage.NewMemory(), clock.Fixed{Value: time.Date(2026, 8, 23, 12, 0, 0, 0, time.UTC)}, alerts.NewMemorySink(), metrics.New())
	server := httptest.NewServer(httpapi.New(svc).Handler())
	defer server.Close()

	firstID := createAndSubmitHTTP(t, server.Client(), server.URL, "owl")
	if status := postJSON(t, server.Client(), server.URL+"/observations/"+firstID+"/review", map[string]string{
		"decision": "reject",
		"reviewer": "reviewer-a",
		"note":     "needs a clearer location",
	}); status != http.StatusOK {
		t.Fatalf("prime review HTTP status = %d, want %d", status, http.StatusOK)
	}

	secondID := createAndSubmitHTTP(t, server.Client(), server.URL, "fox")
	if status := postJSON(t, server.Client(), server.URL+"/observations/"+secondID+"/review", map[string]string{
		"decision": "reject",
		"reviewer": "reviewer-b",
	}); status == http.StatusOK {
		t.Fatal("review without a rejection note unexpectedly returned 200")
	}

	stored, err := svc.Get(context.Background(), secondID)
	if err != nil {
		t.Fatalf("get second observation: %v", err)
	}
	if stored.Status != domain.StatusPending {
		t.Fatalf("second observation status = %q, want %q", stored.Status, domain.StatusPending)
	}
	events, err := svc.History(context.Background(), secondID)
	if err != nil {
		t.Fatalf("read second observation history: %v", err)
	}
	for _, event := range events {
		if event.Kind == "reviewed" {
			t.Fatalf("invalid HTTP review unexpectedly recorded event: %#v", event)
		}
	}
}

func createAndSubmitHTTP(t *testing.T, client *http.Client, baseURL, species string) string {
	t.Helper()
	payload := map[string]any{
		"species":     species,
		"region":      "north-range",
		"observed_at": "2026-08-22T10:00:00Z",
		"description": "field observation for review isolation",
		"tags":        []string{"wildlife"},
	}
	body, err := json.Marshal(payload)
	if err != nil {
		t.Fatalf("marshal create payload: %v", err)
	}
	request, err := http.NewRequest(http.MethodPost, baseURL+"/observations", bytes.NewReader(body))
	if err != nil {
		t.Fatalf("create request: %v", err)
	}
	request.Header.Set("Content-Type", "application/json")
	response, err := client.Do(request)
	if err != nil {
		t.Fatalf("create observation: %v", err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusCreated {
		t.Fatalf("create %s status = %d, want %d", species, response.StatusCode, http.StatusCreated)
	}
	var observation domain.Observation
	if err := json.NewDecoder(response.Body).Decode(&observation); err != nil {
		t.Fatalf("decode created observation: %v", err)
	}
	if observation.ID == "" {
		t.Fatal("created observation has no ID")
	}
	if status := postJSON(t, client, fmt.Sprintf("%s/observations/%s/submit", baseURL, observation.ID), nil); status != http.StatusOK {
		t.Fatalf("submit %s status = %d, want %d", species, status, http.StatusOK)
	}
	return observation.ID
}

func postJSON(t *testing.T, client *http.Client, url string, payload any) int {
	t.Helper()
	body, err := json.Marshal(payload)
	if err != nil {
		t.Fatalf("marshal request body: %v", err)
	}
	request, err := http.NewRequest(http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		t.Fatalf("create POST request: %v", err)
	}
	request.Header.Set("Content-Type", "application/json")
	response, err := client.Do(request)
	if err != nil {
		t.Fatalf("POST %s: %v", url, err)
	}
	defer response.Body.Close()
	return response.StatusCode
}
