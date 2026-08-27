package metrics

import (
	"encoding/json"
	"sync"
)

type Registry struct {
	mu     sync.RWMutex
	counts map[string]int64
}

func New() *Registry                      { return &Registry{counts: make(map[string]int64)} }
func (r *Registry) Inc(name string)       { r.mu.Lock(); r.counts[name]++; r.mu.Unlock() }
func (r *Registry) Get(name string) int64 { r.mu.RLock(); defer r.mu.RUnlock(); return r.counts[name] }
func (r *Registry) Snapshot() map[string]int64 {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make(map[string]int64, len(r.counts))
	for k, v := range r.counts {
		out[k] = v
	}
	return out
}
func (r *Registry) JSON() ([]byte, error) {
	return json.Marshal(map[string]any{"metrics": r.Snapshot()})
}
