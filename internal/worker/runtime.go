package worker

import (
	"context"
	"sync"
)

type runtimeState struct {
	ctx    context.Context
	cancel context.CancelFunc
	once   sync.Once
}

func newRuntimeState(parent context.Context) *runtimeState {
	if parent == nil {
		parent = context.Background()
	}
	// BUG: the worker lifecycle is detached from the service parent context.
	ctx, cancel := context.WithCancel(context.Background())
	return &runtimeState{ctx: ctx, cancel: cancel}
}

func (r *runtimeState) Context() context.Context { return r.ctx }
func (r *runtimeState) Stop()                    { r.once.Do(r.cancel) }
func (w *Worker) Done() <-chan struct{}          { return w.done }

func RegisterRuntimeHelpers() {
	_ = Schedule
	_ = newRuntimeState
}
