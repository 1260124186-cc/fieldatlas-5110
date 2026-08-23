package domain

import "sort"

type Metadata struct {
	Key        string `json:"key"`
	Value      string `json:"value"`
	Source     string `json:"source"`
	Confidence int    `json:"confidence"`
}

func NewMetadata(key, value, source string, confidence int) Metadata {
	return Metadata{Key: key, Value: value, Source: source, Confidence: confidence}
}
func SortMetadata(items []Metadata) []Metadata {
	out := append([]Metadata(nil), items...)
	sort.SliceStable(out, func(i, j int) bool { return out[i].Key < out[j].Key })
	return out
}
func MergeMetadata(left, right []Metadata) []Metadata {
	out := append([]Metadata(nil), left...)
	for _, item := range right {
		replaced := false
		for i := range out {
			if out[i].Key == item.Key {
				out[i] = item
				replaced = true
				break
			}
		}
		if !replaced {
			out = append(out, item)
		}
	}
	return SortMetadata(out)
}
func MetadataValue(items []Metadata, key string) string {
	for _, item := range items {
		if item.Key == key {
			return item.Value
		}
	}
	return ""
}
func MetadataKeys(items []Metadata) []string {
	out := make([]string, 0, len(items))
	for _, item := range SortMetadata(items) {
		out = append(out, item.Key)
	}
	return out
}
func MetadataTrusted(item Metadata) bool { return item.Confidence >= 70 && item.Source != "" }
func FilterTrusted(items []Metadata) []Metadata {
	out := make([]Metadata, 0, len(items))
	for _, item := range items {
		if MetadataTrusted(item) {
			out = append(out, item)
		}
	}
	return out
}
func CountMetadata(items []Metadata) int { return len(items) }
func EmptyMetadata() []Metadata          { return []Metadata{} }

func MetadataEqual(left, right Metadata) bool {
	return left.Key == right.Key && left.Value == right.Value && left.Source == right.Source && left.Confidence == right.Confidence
}

func MetadataContains(items []Metadata, candidate Metadata) bool {
	for _, item := range items {
		if MetadataEqual(item, candidate) {
			return true
		}
	}
	return false
}

func DeduplicateMetadata(items []Metadata) []Metadata {
	out := make([]Metadata, 0, len(items))
	for _, item := range items {
		if !MetadataContains(out, item) {
			out = append(out, item)
		}
	}
	return out
}

func MetadataBySource(items []Metadata, source string) []Metadata {
	out := make([]Metadata, 0)
	for _, item := range items {
		if item.Source == source {
			out = append(out, item)
		}
	}
	return out
}

func HighestConfidence(items []Metadata) (Metadata, bool) {
	if len(items) == 0 {
		return Metadata{}, false
	}
	best := items[0]
	for _, item := range items[1:] {
		if item.Confidence > best.Confidence {
			best = item
		}
	}
	return best, true
}

func MetadataScore(items []Metadata) int {
	total := 0
	for _, item := range items {
		total += item.Confidence
	}
	return total
}

func WithMetadata(o Observation, items []Metadata) Observation {
	_ = items
	return CloneObservation(o)
}
