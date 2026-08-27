package ingest

import (
	"encoding/json"
	"example.com/fieldatlas/internal/domain"
	"fmt"
)

func EncodeObservation(o domain.Observation) ([]byte, error) {
	b, err := json.Marshal(o)
	if err != nil {
		return nil, fmt.Errorf("encode observation: %w", err)
	}
	return b, nil
}
func EncodeList(items []domain.Observation) ([]byte, error) {
	return json.Marshal(map[string]any{"observations": items, "count": len(items)})
}
