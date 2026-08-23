package domain

import (
	"fmt"
	"strings"
)

func (o Observation) ValidateForCreate() error {
	if strings.TrimSpace(o.Species) == "" {
		return fmt.Errorf("species: %w", ErrInvalidInput)
	}
	if strings.TrimSpace(o.Region) == "" {
		return fmt.Errorf("region: %w", ErrInvalidInput)
	}
	if o.ObservedAt.IsZero() {
		return fmt.Errorf("observed_at: %w", ErrInvalidInput)
	}
	if strings.TrimSpace(o.Description) == "" {
		return fmt.Errorf("description: %w", ErrInvalidInput)
	}
	if len(o.Description) > 4000 {
		return fmt.Errorf("description too long: %w", ErrInvalidInput)
	}
	return nil
}

func (o Observation) ValidateForSubmit() error {
	if err := o.ValidateForCreate(); err != nil {
		return err
	}
	if len(o.Tags) == 0 {
		return fmt.Errorf("tags: %w", ErrInvalidInput)
	}
	for _, tag := range o.Tags {
		if strings.TrimSpace(tag) == "" {
			return fmt.Errorf("empty tag: %w", ErrInvalidInput)
		}
	}
	return nil
}

func ValidateReview(decision, reviewer, note string) error {
	decision = strings.ToLower(strings.TrimSpace(decision))
	if decision != "approve" && decision != "reject" {
		return ErrUnsupportedDecision
	}
	if strings.TrimSpace(reviewer) == "" {
		return ErrMissingReviewer
	}
	if decision == "reject" && strings.TrimSpace(note) == "" {
		return ErrMissingNote
	}
	return nil
}

func NormalizeTags(tags []string) []string {
	seen := make(map[string]struct{}, len(tags))
	result := make([]string, 0, len(tags))
	for _, raw := range tags {
		tag := strings.ToLower(strings.TrimSpace(raw))
		if tag == "" {
			continue
		}
		if _, exists := seen[tag]; exists {
			continue
		}
		seen[tag] = struct{}{}
		result = append(result, tag)
	}
	return result
}
