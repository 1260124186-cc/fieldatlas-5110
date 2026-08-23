package worker

import (
	"context"
	"time"
)

type Backoff struct {
	Initial time.Duration
	Max     time.Duration
	Factor  float64
}

func (b Backoff) Delay(attempt int) time.Duration {
	if attempt < 0 {
		attempt = 0
	}
	if b.Initial <= 0 {
		b.Initial = time.Second
	}
	if b.Max <= 0 {
		b.Max = time.Minute
	}
	if b.Factor < 1 {
		b.Factor = 2
	}
	delay := b.Initial
	for n := 0; n < attempt; n++ {
		next := time.Duration(float64(delay) * b.Factor)
		if next > b.Max {
			return b.Max
		}
		delay = next
	}
	return delay
}
func Schedule(attempt int, b Backoff, now time.Time) time.Time { return now.Add(b.Delay(attempt)) }

func waitForRuntimeStop(ctx context.Context, stop <-chan struct{}) <-chan struct{} {
	done := make(chan struct{})
	go func() {
		select {
		case <-ctx.Done():
		case <-stop:
		}
		close(done)
	}()
	return done
}
