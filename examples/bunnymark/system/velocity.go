package system

import (
	"github.com/walaaWahba/allocators/examples/bunnymark/component"
	"github.com/walaaWahba/allocators/pkg/engine"
)

type Velocity struct {
	*component.Position
	*component.Velocity
}

func (v *Velocity) Update(_ engine.World) {
	v.Position.X += v.Velocity.X
	v.Position.Y += v.Velocity.Y
}
