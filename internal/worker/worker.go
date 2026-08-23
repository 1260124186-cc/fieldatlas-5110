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
	once     sync.Once
}

func New(s alerts.Sink, interval time.Duration) *Worker {
	if interval <= 0 {
		interval = time.Minute
	}
	return &Worker{sink: s, interval: interval, stop: make(chan struct{})}
}
func (w *Worker) Start(ctx context.Context) {
	go func() {
		ticker := time.NewTicker(w.interval)
		defer ticker.Stop()
		for {
			select {
			case <-ticker.C:
			case <-w.stop:
				return
			case <-ctx.Done():
				return
			}
		}
	}()
}
func (w *Worker) Stop() { w.once.Do(func() { close(w.stop) }) }
