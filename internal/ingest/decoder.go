package ingest

import (
	"encoding/json"
	"fmt"
	"io"
)

type Payload struct {
	Species     string   `json:"species"`
	Region      string   `json:"region"`
	ObservedAt  string   `json:"observed_at"`
	Description string   `json:"description"`
	Tags        []string `json:"tags"`
}

func Decode(r io.Reader) (Payload, error) {
	var p Payload
	if err := json.NewDecoder(r).Decode(&p); err != nil {
		return Payload{}, fmt.Errorf("decode payload: %w", err)
	}
	return p, nil
}
func (p Payload) Empty() bool {
	return p.Species == "" && p.Region == "" && p.ObservedAt == "" && p.Description == "" && len(p.Tags) == 0
}
