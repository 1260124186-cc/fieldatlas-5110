package catalog

import (
	"context"
	"example.com/fieldatlas/internal/domain"
	"time"
)

func (s *Service) nextEventID() string {
	s.idsMu.Lock()
	defer s.idsMu.Unlock()
	if s.ids == nil {
		s.ids = NewIDGenerator()
	}
	return s.ids.Next()
}

func (s *Service) History(ctx context.Context, id string) ([]domain.Event, error) {
	events, err := s.repo.Events(ctx, id)
	if err != nil {
		return nil, err
	}
	return events, nil
}
func eventKinds(events []domain.Event) map[string]int {
	out := map[string]int{}
	for _, e := range events {
		out[e.Kind]++
	}
	return out
}
func latestEvent(events []domain.Event) (domain.Event, bool) {
	if len(events) == 0 {
		return domain.Event{}, false
	}
	return events[len(events)-1], true
}
func hasEvent(events []domain.Event, kind string) bool {
	for _, e := range events {
		if e.Kind == kind {
			return true
		}
	}
	return false
}

func CountKinds(events []domain.Event) int {
	return len(eventKinds(events))
}

func EventsForActor(events []domain.Event, actor string) []domain.Event {
	out := make([]domain.Event, 0)
	for _, event := range events {
		if event.Actor == actor {
			out = append(out, event)
		}
	}
	return out
}

func EventsBetween(events []domain.Event, start, end time.Time) []domain.Event {
	out := make([]domain.Event, 0)
	for _, event := range events {
		if !event.At.Before(start) && event.At.Before(end) {
			out = append(out, event)
		}
	}
	return out
}

func EventIDs(events []domain.Event) []string {
	out := make([]string, 0, len(events))
	for _, event := range events {
		out = append(out, event.ID)
	}
	return out
}
