package alerts

import (
	"example.com/fieldatlas/internal/domain"
	"sort"
)

func Summarize(events []domain.Event) map[string]int {
	out := map[string]int{}
	for _, e := range events {
		out[e.Kind]++
	}
	return out
}
func Stable(events []domain.Event) []domain.Event {
	out := append([]domain.Event(nil), events...)
	sort.SliceStable(out, func(i, j int) bool { return out[i].At.Before(out[j].At) })
	return out
}
