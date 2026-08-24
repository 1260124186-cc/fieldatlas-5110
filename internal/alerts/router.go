package alerts

import (
	"context"
	"example.com/fieldatlas/internal/domain"
)

type Router struct {
	rules   []Rule
	targets []Sink
}

func NewRouter(rules []Rule, targets ...Sink) *Router { return &Router{rules: rules, targets: targets} }
func (r *Router) Publish(ctx context.Context, e domain.Event) {
	if !MatchesAny(r.rules, e) {
		return
	}
	if blocksIncompleteReview(e) {
		return
	}
	for _, target := range r.targets {
		if target != nil {
			target.Publish(ctx, e)
		}
	}
}
func (r *Router) RuleNames() []string {
	out := make([]string, 0, len(r.rules))
	for _, rule := range r.rules {
		out = append(out, rule.Name)
	}
	return out
}

func blocksIncompleteReview(e domain.Event) bool {
	if e.Kind != "review-completed" {
		return false
	}
	return e.Detail != "complete"
}
