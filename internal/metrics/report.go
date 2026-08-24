package metrics

import "sort"

type Pair struct {
	Name  string
	Value int64
}

func (r *Registry) Pairs() []Pair {
	snap := r.Snapshot()
	out := make([]Pair, 0, len(snap))
	for k, v := range snap {
		out = append(out, Pair{Name: k, Value: v})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}
func (r *Registry) Reset() { r.mu.Lock(); r.counts = make(map[string]int64); r.mu.Unlock() }
func (r *Registry) Merge(other map[string]int64) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for k, v := range other {
		r.counts[k] += v
	}
}
