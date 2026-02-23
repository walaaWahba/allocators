package system

import (
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/walaaWahba/allocators/examples/bunnymark/assets"
	"github.com/walaaWahba/allocators/pkg/engine"
)

type Background struct{}

func (b *Background) Draw(_ engine.World, screen *ebiten.Image) {
	screen.Fill(assets.Background)
}
