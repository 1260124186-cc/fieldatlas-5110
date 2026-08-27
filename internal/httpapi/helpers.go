package httpapi

import (
	"bytes"
	"encoding/json"
	"errors"
	"example.com/fieldatlas/internal/domain"
	"net/http"
)

func jsonDecode(r *http.Request, v any) error { return json.NewDecoder(r.Body).Decode(v) }
func statusFor(err error) int {
	switch {
	case errors.Is(err, domain.ErrNotFound):
		return 404
	case errors.Is(err, domain.ErrInvalidInput):
		return 400
	case domain.IsReviewError(err):
		return 400
	case errors.Is(err, domain.ErrInvalidState):
		return 409
	default:
		return 500
	}
}
func bufferJSON(v any) (*bytes.Buffer, error) {
	b := bytes.NewBuffer(nil)
	err := json.NewEncoder(b).Encode(v)
	return b, err
}
