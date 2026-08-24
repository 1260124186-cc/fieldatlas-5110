package domain

import "errors"

var (
	ErrNotFound            = errors.New("observation not found")
	ErrInvalidState        = errors.New("invalid observation state")
	ErrInvalidInput        = errors.New("invalid observation input")
	ErrMissingReviewer     = errors.New("reviewer is required")
	ErrMissingNote         = errors.New("review note is required for rejection")
	ErrUnsupportedDecision = errors.New("unsupported review decision")
)

func IsNotFound(err error) bool     { return errors.Is(err, ErrNotFound) }
func IsInvalidState(err error) bool { return errors.Is(err, ErrInvalidState) }
func IsInvalidInput(err error) bool { return errors.Is(err, ErrInvalidInput) }
func IsReviewError(err error) bool {
	return errors.Is(err, ErrMissingReviewer) || errors.Is(err, ErrMissingNote) || errors.Is(err, ErrUnsupportedDecision)
}
