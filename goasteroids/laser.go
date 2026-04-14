package goasteroids

import (
	"gameWithGo/assets"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/solarlune/resolv"
)

const (
	laserSpeedPerSecond = 1000.0
)

type Laser struct {
	game     *GameScene
	position Vector
	rotation float64
	sprite   *ebiten.Image
	laserObj *resolv.ConvexPolygon
}

func NewLaser(pos Vector, rotation float64, index int, g *GameScene) *Laser {
	//set the sprite
	sprite := assets.LaserSprite

	//Position X and Y coordintates from the center of the sprite
	bounds := sprite.Bounds()
	halfWidth := float64(bounds.Dx()) / 2
	halfHeight := float64(bounds.Dy()) / 2

	pos.X -= halfWidth
	pos.Y -= halfHeight

	//create laser object
	l := &Laser{
		game:     g,
		position: pos,
		rotation: rotation,
		sprite:   sprite,
		laserObj: resolv.NewRectangle(pos.X, pos.Y,
			float64(sprite.Bounds().Dx()), float64(sprite.Bounds().Dy())),
	}

	//set laser object position
	l.laserObj.SetPosition(pos.X, pos.Y)
	l.laserObj.SetData(&ObjectData{index: index})
	l.laserObj.Tags().Set(LaserTag)

	return l
}

func (l *Laser) Update() {
	//How fast should the laser go
	speed := laserSpeedPerSecond / float64(ebiten.TPS())
	dx := math.Sin(l.rotation) * speed
	dy := math.Cos(l.rotation) * -speed

	l.laserObj.SetPosition(l.position.X+dx, l.position.Y+dy)
	l.position.X += dx
	l.position.Y += dy

}

func (l *Laser) Draw(screen *ebiten.Image) {
	bounds := l.sprite.Bounds()
	halfWidth := float64(bounds.Dx() / 2)
	halfHeight := float64(bounds.Dy() / 2)

	op := &ebiten.DrawImageOptions{}
	op.GeoM.Translate(-halfWidth, -halfHeight)
	op.GeoM.Rotate(l.rotation)
	op.GeoM.Translate(halfWidth, halfHeight)
	op.GeoM.Translate(l.position.X, l.position.Y)
	screen.DrawImage(l.sprite, op)
}
