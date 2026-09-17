package system

import (
	"github.com/walaaWahba/allocators/examples/platformer/component"
	"github.com/walaaWahba/allocators/pkg/engine"
)

type Gravity struct {
	*component.Vel
	*component.Gravity
}

func NewGravity() *Gravity {
	return &Gravity{}
}

func (g *Gravity) Update(_ engine.World) {
	// Increase vertical speed.
	g.Vel.M += g.Gravity.Value
}
