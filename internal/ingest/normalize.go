package ingest

import (
	"example.com/fieldatlas/internal/catalog"
	"strings"
	"time"
)

func CleanText(v string) string { return strings.Join(strings.Fields(strings.TrimSpace(v)), " ") }
func CleanTags(tags []string) []string {
	out := make([]string, 0, len(tags))
	for _, tag := range tags {
		tag = CleanText(strings.ToLower(tag))
		if tag != "" {
			out = append(out, tag)
		}
	}
	return out
}
func ParseTime(v string) (time.Time, error) { return time.Parse(time.RFC3339, v) }
func BuildInput(species, region, when, description string, tags []string) (catalog.CreateInput, error) {
	t, err := ParseTime(when)
	if err != nil {
		return catalog.CreateInput{}, err
	}
	return catalog.CreateInput{Species: CleanText(species), Region: CleanText(region), ObservedAt: t, Description: CleanText(description), Tags: CleanTags(tags)}, nil
}
