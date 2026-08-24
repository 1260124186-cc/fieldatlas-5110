package httpapi

import (
	"context"
	"example.com/fieldatlas/internal/catalog"
	"example.com/fieldatlas/internal/metrics"
	"net/http"
)

type Server struct {
	catalog *catalog.Service
	metrics *metrics.Registry
	reviews reviewMemory
}

func New(c *catalog.Service) *Server { return &Server{catalog: c, metrics: c.Metrics()} }
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", s.health)
	mux.HandleFunc("GET /metrics", s.metricHandler)
	mux.HandleFunc("POST /observations", s.create)
	mux.HandleFunc("GET /observations", s.list)
	mux.HandleFunc("POST /observations/{id}/submit", s.submit)
	mux.HandleFunc("POST /observations/{id}/review", s.review)
	mux.HandleFunc("GET /observations/{id}/export", s.exportOne)
	mux.HandleFunc("GET /reports/export", s.exportReport)
	return recoverPanic(logging(withRequestContext(mux)))
}
func withRequestContext(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), requestKey{}, r.Header.Get("X-Actor"))))
	})
}

type requestKey struct{}

func actor(ctx context.Context) string {
	v, _ := ctx.Value(requestKey{}).(string)
	if v == "" {
		return "anonymous"
	}
	return v
}
