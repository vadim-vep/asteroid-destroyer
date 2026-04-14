package goasteroids

import (
	"gameWithGo/assets"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/solarlune/resolv"
)

type Shield struct {
	position  Vector
	rotation  float64
	sprite    *ebiten.Image
	shieldObj *resolv.Circle
	game      *GameScene
}

func NewShield(pos Vector, rotation float64, g *GameScene) *Shield {
	sprite := assets.ShieldSprite
	bounds := sprite.Bounds()
	halfWidth := float64(bounds.Dx()) / 2
	halfHeight := float64(bounds.Dy()) / 2

	pos.X -= halfWidth
	pos.Y -= halfHeight

	shieldObj := resolv.NewCircle(0, 0, halfWidth)

	s := &Shield{
		position:  pos,
		rotation:  rotation,
		sprite:    sprite,
		shieldObj: shieldObj,
		game:      g,
	}

	s.game.space.Add(shieldObj)

	return s
}

func (s *Shield) Update() {
	diffX := float64(s.sprite.Bounds().Dx()-s.game.player.sprite.Bounds().Dx()) / 2
	diffY := float64(s.sprite.Bounds().Dy()-s.game.player.sprite.Bounds().Dy()) / 2
	pos := Vector{
		X: s.game.player.position.X - diffX,
		Y: s.game.player.position.Y - diffY,
	}

	s.position = pos
	s.rotation = s.game.player.rotation
	s.shieldObj.Move(pos.X, pos.Y)
}

func (s *Shield) Draw(screen *ebiten.Image) {
	bounds := s.sprite.Bounds()
	halfWidth := float64(bounds.Dx()) / 2
	halfHeight := float64(bounds.Dy()) / 2

	op := &ebiten.DrawImageOptions{}
	op.GeoM.Translate(-halfWidth, -halfHeight)
	op.GeoM.Rotate(s.rotation)
	op.GeoM.Translate(halfWidth, halfHeight)
	op.GeoM.Translate(s.position.X, s.position.Y)
	screen.DrawImage(s.sprite, op)
}
