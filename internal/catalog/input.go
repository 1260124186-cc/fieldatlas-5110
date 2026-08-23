package catalog

import "time"

type CreateInput struct {
	Species     string
	Region      string
	ObservedAt  time.Time
	Description string
	Tags        []string
	Actor       string
}
type ReviewInput struct {
	Decision string
	Reviewer string
	Note     string
}
