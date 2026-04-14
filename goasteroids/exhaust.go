package goasteroids

import (
	"gameWithGo/assets"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
)

const exhaustSpawnOffset = -50.0

type Exhaust struct {
	position Vector
	rotation float64
	sprites  *ebiten.Image
}

func NewExhaust(pos Vector, rotation float64) *Exhaust {
	sprites := assets.ExhaustSprite
	bounds := sprites.Bounds()
	halfWidth := float64(bounds.Dx()) / 2
	halfHeight := float64(bounds.Dy()) / 2

	pos.X -= halfWidth
	pos.Y -= halfHeight

	return &Exhaust{
		position: pos,
		rotation: rotation,
		sprites:  sprites,
	}
}

func (e *Exhaust) Draw(screen *ebiten.Image) {
	bounds := e.sprites.Bounds()
	halfWidth := float64(bounds.Dx()) / 2
	halfHeight := float64(bounds.Dy()) / 2

	op := &ebiten.DrawImageOptions{}
	op.GeoM.Translate(-halfWidth, -halfHeight)
	op.GeoM.Rotate(e.rotation)
	op.GeoM.Translate(halfWidth, halfHeight)
	op.GeoM.Translate(e.position.X, e.position.Y)
	screen.DrawImage(e.sprites, op)
}

func (e *Exhaust) Update() {
	speed := maxAcceleration / float64(ebiten.TPS())
	e.position.X += math.Sin(e.rotation) * speed
	e.position.Y += math.Cos(e.rotation) * speed
}
