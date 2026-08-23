package catalog

import (
	"fmt"
	"sync/atomic"
)

type IDGenerator struct{ value uint64 }

func NewIDGenerator() *IDGenerator { return &IDGenerator{value: 1} }
func (g *IDGenerator) Next() string {
	n := atomic.AddUint64(&g.value, 1) - 1
	return fmt.Sprintf("00000000-0000-0000-0000-%012d", n)
}
