package worker

import (
	"context"
	"example.com/fieldatlas/internal/alerts"
	"sync"
	"time"
)

type Worker struct {
	sink     alerts.Sink
	interval time.Duration
	stop     chan struct{}
	shutdown chan struct{}
	done     chan struct{}
	runtime  *runtimeState
	once     sync.Once
}

func New(s alerts.Sink, interval time.Duration) *Worker {
	if interval <= 0 {
		interval = time.Minute
	}
	return &Worker{sink: s, interval: interval, stop: make(chan struct{}), shutdown: make(chan struct{}), done: make(chan struct{})}
}
func (w *Worker) Start(ctx context.Context) {
	w.runtime = newRuntimeState(ctx)
	go func() {
		ticker := time.NewTicker(w.interval)
		defer ticker.Stop()
		defer close(w.done)
		stopped := waitForRuntimeStop(w.runtime.Context(), w.shutdown)
		for {
			select {
			case <-ticker.C:
			case <-stopped:
				return
			}
		}
	}()
}
func (w *Worker) Stop() { w.once.Do(func() { close(w.stop) }) }
