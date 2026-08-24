package alerts

import (
	"example.com/fieldatlas/internal/domain"
	"strings"
)

type Rule struct {
	Name  string
	Match func(domain.Event) bool
}

func DefaultRules() []Rule {
	return []Rule{
		{Name: "review-needed", Match: func(e domain.Event) bool { return e.Kind == "submitted" }},
		{Name: "review-complete", Match: matchesCompletedReview},
		{Name: "observation-created", Match: func(e domain.Event) bool { return e.Kind == "created" }},
	}
}

func matchesCompletedReview(e domain.Event) bool {
	return e.Kind == "review-completed" && e.Detail == "complete"
}
func MatchesAny(rules []Rule, e domain.Event) bool {
	for _, r := range rules {
		if r.Match != nil && r.Match(e) {
			return true
		}
	}
	return false
}
func EventLabel(e domain.Event) string { return strings.ToLower(e.Kind) + ":" + e.ObservationID }
