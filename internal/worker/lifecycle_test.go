package worker

import (
	"context"
	"testing"
	"time"
)

func TestWorkerStopsWhenContextCanceled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	w := New(nil, time.Hour)
	w.Start(ctx)
	cancel()
	select {
	case <-w.Done():
	case <-time.After(500 * time.Millisecond):
		t.Fatal("worker did not stop after context cancellation")
	}
}

func TestWorkerStopsWhenExplicitlyStopped(t *testing.T) {
	ctx := context.Background()
	w := New(nil, time.Hour)
	w.Start(ctx)
	w.Stop()
	select {
	case <-w.Done():
	case <-time.After(500 * time.Millisecond):
		t.Fatal("worker did not stop after explicit Stop")
	}
}
