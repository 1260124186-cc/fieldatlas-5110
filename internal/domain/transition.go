package domain

import "fmt"

func Advance(o Observation, target Status) error {
	switch {
	case o.Status == StatusDraft && target == StatusPending:
		return nil
	case o.Status == StatusPending && target == StatusApproved:
		return nil
	case o.Status == StatusPending && target == StatusDraft:
		return nil
	default:
		return fmt.Errorf("%s -> %s: %w", o.Status, target, ErrInvalidState)
	}
}

func Public(o Observation) bool { return o.Status == StatusApproved }
