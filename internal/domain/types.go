package domain

import "time"

type Status string

const (
	StatusDraft    Status = "draft"
	StatusPending  Status = "pending_review"
	StatusApproved Status = "approved"
)

type Observation struct {
	ID          string    `json:"id"`
	Species     string    `json:"species"`
	Region      string    `json:"region"`
	ObservedAt  time.Time `json:"observed_at"`
	Description string    `json:"description"`
	Tags        []string  `json:"tags"`
	Status      Status    `json:"status"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
	Revision    int       `json:"revision"`
}

type Review struct {
	ObservationID string    `json:"observation_id"`
	Decision      string    `json:"decision"`
	Reviewer      string    `json:"reviewer"`
	Note          string    `json:"note"`
	ReviewedAt    time.Time `json:"reviewed_at"`
}

type Event struct {
	ID            string    `json:"id"`
	ObservationID string    `json:"observation_id"`
	Kind          string    `json:"kind"`
	At            time.Time `json:"at"`
	Actor         string    `json:"actor"`
	Detail        string    `json:"detail"`
}

type Filter struct {
	ID      string
	Species string
	Region  string
	Tag     string
	Status  Status
	Year    int
	Limit   int
}

type Digest struct {
	GeneratedAt  time.Time     `json:"generated_at"`
	Count        int           `json:"count"`
	Observations []Observation `json:"observations"`
}
