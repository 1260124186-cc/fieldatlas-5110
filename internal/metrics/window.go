package metrics

import (
	"sync"
	"time"
)

type Sample struct {
	At    time.Time
	Name  string
	Value int64
}
type Window struct {
	mu      sync.RWMutex
	size    int
	samples []Sample
}

func NewWindow(size int) *Window {
	if size < 1 {
		size = 64
	}
	return &Window{size: size, samples: make([]Sample, 0, size)}
}
func (w *Window) Add(name string, value int64) {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.samples = append(w.samples, Sample{At: time.Now().UTC(), Name: name, Value: value})
	if len(w.samples) > w.size {
		w.samples = append([]Sample(nil), w.samples[len(w.samples)-w.size:]...)
	}
}
func (w *Window) List() []Sample {
	w.mu.RLock()
	defer w.mu.RUnlock()
	return append([]Sample(nil), w.samples...)
}
func (w *Window) Since(t time.Time) []Sample {
	out := make([]Sample, 0)
	for _, s := range w.List() {
		if !s.At.Before(t) {
			out = append(out, s)
		}
	}
	return out
}

func (w *Window) Count(name string) int {
	count := 0
	for _, sample := range w.List() {
		if sample.Name == name {
			count++
		}
	}
	return count
}

func (w *Window) Sum(name string) int64 {
	var total int64
	for _, sample := range w.List() {
		if sample.Name == name {
			total += sample.Value
		}
	}
	return total
}

func (w *Window) Latest(name string) (Sample, bool) {
	items := w.List()
	for index := len(items) - 1; index >= 0; index-- {
		if items[index].Name == name {
			return items[index], true
		}
	}
	return Sample{}, false
}

func (w *Window) Names() []string {
	seen := map[string]bool{}
	out := make([]string, 0)
	for _, sample := range w.List() {
		if !seen[sample.Name] {
			seen[sample.Name] = true
			out = append(out, sample.Name)
		}
	}
	return out
}
