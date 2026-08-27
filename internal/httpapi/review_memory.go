package httpapi

import (
	"example.com/fieldatlas/internal/catalog"
)

// reviewMemory intentionally carries no state between reviews so that each
// request is validated solely against its own fields. hydrate is a pass-through
// and remember is a no-op, preventing a previous review's reviewer or note from
// being applied to a later request.
type reviewMemory struct{}

func (m *reviewMemory) hydrate(in catalog.ReviewInput) catalog.ReviewInput { return in }
func (m *reviewMemory) remember(in catalog.ReviewInput)                  {}
