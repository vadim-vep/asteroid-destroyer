package goasteroids

import (
	"gameWithGo/assets"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/colorm"
)

type HyperspaceIndicator struct {
	position Vector
	rotation float64
	sprite   *ebiten.Image
}

func NewHyperspaceIndicator(pos Vector) *HyperspaceIndicator {
	return &HyperspaceIndicator{
		position: pos,
		sprite:   assets.HyperspaceIndicator,
	}
}

func (hsi *HyperspaceIndicator) Update() {
}

func (hsi *HyperspaceIndicator) Draw(screen *ebiten.Image) {
	bounds := hsi.sprite.Bounds()
	halfWidth := float64(bounds.Dx() / 2)
	halfHeight := float64(bounds.Dy() / 2)

	op := &colorm.DrawImageOptions{}
	op.GeoM.Translate(halfWidth, halfHeight)
	cm := colorm.ColorM{}
	cm.Scale(1, 1, 1, 0.2)
	op.GeoM.Translate(hsi.position.X, hsi.position.Y)
	colorm.DrawImage(screen, hsi.sprite, cm, op)
}
