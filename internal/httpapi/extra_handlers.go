package httpapi

import (
	"example.com/fieldatlas/internal/domain"
	"net/http"
	"strings"
)

func parseStatus(raw string) (domain.Status, error) {
	raw = strings.TrimSpace(strings.ToLower(raw))
	switch raw {
	case "", string(domain.StatusDraft), string(domain.StatusPending), string(domain.StatusApproved):
		return domain.Status(raw), nil
	default:
		return "", domain.ErrInvalidInput
	}
}
func acceptsJSON(r *http.Request) bool {
	v := r.Header.Get("Accept")
	return v == "" || strings.Contains(v, "json")
}
func setNoCache(w http.ResponseWriter) { w.Header().Set("Cache-Control", "no-store") }
func requestID(r *http.Request) string {
	if v := r.Header.Get("X-Request-ID"); v != "" {
		return v
	}
	return "local-request"
}
