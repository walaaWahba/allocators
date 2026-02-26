package system

import (
	"github.com/walaaWahba/allocators/examples/bunnymark/component"
	"github.com/walaaWahba/allocators/pkg/engine"
)

type Gravity struct {
	*component.Velocity
	*component.Gravity
}

func (g *Gravity) Update(_ engine.World) {
	g.Velocity.Y += g.Gravity.Value
}
