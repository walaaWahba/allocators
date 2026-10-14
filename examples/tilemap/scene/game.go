package scene

import (
	"github.com/walaaWahba/allocators/examples/tilemap/assets"
	"github.com/walaaWahba/allocators/examples/tilemap/component"
	"github.com/walaaWahba/allocators/examples/tilemap/entity"
	"github.com/walaaWahba/allocators/examples/tilemap/helper/random"
	"github.com/walaaWahba/allocators/examples/tilemap/system"
	"github.com/walaaWahba/allocators/pkg/engine"
)

type Game struct{}

func (g *Game) Setup(w engine.World) {
	w.AddComponents(component.Pos{}, component.Zoom{}, component.Solid{}, component.Construct{}, component.Sprite{})

	// Creates empty tiles for the tilemap with the prepared size.
	construct := component.NewConstruct(8, 6)
	w.AddSystems(system.NewRendering(construct.Width, construct.Height))
	w.AddSystems(system.NewFocus(), system.NewBuilding(), system.NewConnection(), system.NewDebug())
	for y := 0; y < construct.Height; y++ {
		for x := 0; x < construct.Width; x++ {
			w.AddEntities(&entity.Tile{
				Pos:    component.NewPosI(x, y),
				Solid:  component.NewSolid(random.Chance(0.6)),
				Sprite: component.NewSprite(assets.Images["road_0"]),
			})
		}
	}
	w.AddEntities(&entity.Construct{Construct: construct}, &entity.Camera{})
}
