package httpapi

import (
	"context"
	"example.com/fieldatlas/internal/catalog"
	"example.com/fieldatlas/internal/ingest"
	"net/http"
)

func (s *Server) create(w http.ResponseWriter, r *http.Request) {
	p, err := parsePayload(r)
	if err != nil {
		writeError(w, 400, err)
		return
	}
	in, err := ingest.BuildInput(p.Species, p.Region, p.ObservedAt, p.Description, p.Tags)
	if err != nil {
		writeError(w, 400, err)
		return
	}
	in.Actor = eventActor(r.Context())
	o, err := s.catalog.Create(r.Context(), in)
	if err != nil {
		writeError(w, statusFor(err), err)
		return
	}
	writeJSON(w, 201, o)
}
func (s *Server) list(w http.ResponseWriter, r *http.Request) {
	f, err := filterFrom(r)
	if err != nil {
		writeError(w, 400, err)
		return
	}
	items, err := s.catalog.Search(r.Context(), f)
	if err != nil {
		writeError(w, statusFor(err), err)
		return
	}
	success(w, map[string]any{"observations": items, "count": len(items)})
}
func (s *Server) submit(w http.ResponseWriter, r *http.Request) {
	o, err := s.catalog.Submit(r.Context(), r.PathValue("id"), eventActor(r.Context()))
	if err != nil {
		writeError(w, statusFor(err), err)
		return
	}
	success(w, o)
}
func (s *Server) review(w http.ResponseWriter, r *http.Request) {
	p, err := parseReview(r)
	if err != nil {
		writeError(w, 400, err)
		return
	}
	o, review, err := s.catalog.Review(r.Context(), r.PathValue("id"), p)
	if err != nil {
		writeError(w, statusFor(err), err)
		return
	}
	success(w, map[string]any{"observation": o, "review": review})
}
func parseReview(r *http.Request) (catalog.ReviewInput, error) {
	var in catalog.ReviewInput
	err := jsonDecode(r, &in)
	return in, err
}

func eventActor(ctx context.Context) string {
	return actor(ctx)
}
