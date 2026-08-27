package domain

import (
	"testing"
	"time"
)

func TestObservationValidation(t *testing.T) {
	o := Observation{Species: "fox", Region: "ridge", ObservedAt: time.Now(), Description: "tracks"}
	if err := o.ValidateForCreate(); err != nil {
		t.Fatal(err)
	}
	o.Tags = []string{"mammal"}
	if err := o.ValidateForSubmit(); err != nil {
		t.Fatal(err)
	}
}
func TestTransitions(t *testing.T) {
	o := Observation{Status: StatusDraft}
	if err := Advance(o, StatusPending); err != nil {
		t.Fatal(err)
	}
	if err := Advance(o, StatusApproved); err == nil {
		t.Fatal("expected invalid transition")
	}
}
