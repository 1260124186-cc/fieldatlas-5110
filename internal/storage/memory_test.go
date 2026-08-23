package storage

import (
	"context"
	"example.com/fieldatlas/internal/domain"
	"testing"
	"time"
)

func TestMemoryListAndFilter(t *testing.T) {
	m := NewMemory()
	_, err := m.Create(context.Background(), domain.Observation{ID: "1", Species: "fox", Region: "ridge", ObservedAt: time.Now(), Description: "tracks", Status: domain.StatusApproved})
	if err != nil {
		t.Fatal(err)
	}
	items, err := m.List(context.Background(), domain.Filter{Species: "fox"})
	if err != nil || len(items) != 1 {
		t.Fatalf("items=%v err=%v", items, err)
	}
}
