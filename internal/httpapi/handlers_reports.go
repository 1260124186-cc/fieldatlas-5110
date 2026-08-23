package httpapi

import (
	"bytes"
	"example.com/fieldatlas/internal/domain"
	"fmt"
	"io"
	"net/http"
)

func (s *Server) exportOne(w http.ResponseWriter, r *http.Request) {
	o, err := s.catalog.Get(r.Context(), r.PathValue("id"))
	if err != nil {
		writeError(w, statusFor(fmt.Errorf("export observation: %v", err)), err)
		return
	}
	if !domain.Public(o) {
		writeError(w, 403, domain.ErrInvalidState)
		return
	}
	b, err := s.catalog.Export(r.Context(), domain.Filter{Status: domain.StatusApproved})
	if err != nil {
		writeError(w, 500, err)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(200)
	_, _ = w.Write(b)
}
func (s *Server) exportReport(w http.ResponseWriter, r *http.Request) {
	f, err := filterFrom(r)
	if err != nil {
		writeError(w, 400, err)
		return
	}
	b, err := s.catalog.Export(r.Context(), f)
	if err != nil {
		writeError(w, 500, err)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(200)
	_, _ = w.Write(b)
}
func (s *Server) health(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, 200, map[string]string{"status": "ok"})
}
func (s *Server) metricHandler(w http.ResponseWriter, r *http.Request) {
	b, err := s.metrics.JSON()
	if err != nil {
		writeError(w, 500, err)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_, _ = io.Copy(w, bytes.NewReader(b))
}
