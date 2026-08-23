package httpapi

import (
	"example.com/fieldatlas/internal/domain"
	"example.com/fieldatlas/internal/ingest"
	"net/http"
	"strconv"
)

func parsePayload(r *http.Request) (ingest.Payload, error) { return ingest.Decode(r.Body) }
func filterFrom(r *http.Request) (domain.Filter, error) {
	q := r.URL.Query()
	year := 0
	var err error
	if raw := q.Get("year"); raw != "" {
		year, err = strconv.Atoi(raw)
		if err != nil {
			return domain.Filter{}, err
		}
	}
	return domain.Filter{Species: q.Get("species"), Region: q.Get("region"), Tag: q.Get("tag"), Status: domain.Status(q.Get("status")), Year: year}, nil
}
