package ingest

import (
	"fmt"
	"strings"
)

func ValidatePayload(p Payload) error {
	fields := map[string]string{"species": p.Species, "region": p.Region, "observed_at": p.ObservedAt, "description": p.Description}
	for name, value := range fields {
		if strings.TrimSpace(value) == "" {
			return fmt.Errorf("%s is required", name)
		}
	}
	if len(p.Tags) > 16 {
		return fmt.Errorf("too many tags")
	}
	return nil
}
func TagSet(tags []string) map[string]bool {
	out := map[string]bool{}
	for _, tag := range CleanTags(tags) {
		out[tag] = true
	}
	return out
}
func IsLikelyCoordinate(region string) bool {
	return strings.Contains(region, "north") || strings.Contains(region, "south") || strings.Contains(region, "east") || strings.Contains(region, "west")
}
