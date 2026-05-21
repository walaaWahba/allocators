package system

import (
	"github.com/walaaWahba/allocators/examples/particles/component"
	"github.com/walaaWahba/allocators/pkg/engine"
)

type Age struct {
	*component.Root
	*component.Life
}

func (v *Age) Update(_ engine.World) {
	if v.Root.Enabled {
		return
	}

	// Increase age to death.
	if v.Current >= v.Total {
		return
	}
	v.Current++
}
