package catalog

import (
	"fmt"
)

type IDGenerator struct{ value uint64 }

func NewIDGenerator() *IDGenerator { return &IDGenerator{value: 1} }
func (g *IDGenerator) Next() string {
	g.value++
	return fmt.Sprintf("00000000-0000-0000-0000-%012d", g.value-1)
}
