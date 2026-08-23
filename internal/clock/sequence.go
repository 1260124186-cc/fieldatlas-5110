package clock

import (
	"sync"
	"time"
)

type Sequence struct {
	mu   sync.Mutex
	now  time.Time
	step time.Duration
}

func NewSequence(start time.Time, step time.Duration) *Sequence {
	if step <= 0 {
		step = time.Second
	}
	return &Sequence{now: start, step: step}
}
func (s *Sequence) Now() time.Time {
	s.mu.Lock()
	defer s.mu.Unlock()
	value := s.now
	s.now = s.now.Add(s.step)
	return value
}
func (s *Sequence) Peek() time.Time       { s.mu.Lock(); defer s.mu.Unlock(); return s.now }
func (s *Sequence) Reset(value time.Time) { s.mu.Lock(); s.now = value; s.mu.Unlock() }
