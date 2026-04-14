package goasteroids

import (
	"gameWithGo/assets"
	"math"
	"math/rand"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/solarlune/resolv"
)

const (
	rotationSpeedMin                 = -0.02
	rotationSpeedMax                 = 0.02
	numberOfSmallMeteorsFromLargeOne = 4
)

type Meteor struct {
	game          *GameScene
	position      Vector
	rotation      float64
	movement      Vector
	angle         float64
	rotationSpeed float64
	sprite        *ebiten.Image
	meteorObj     *resolv.Circle //the collision object
}

func NewMeteor(baseVelocity float64, g *GameScene, index int) *Meteor {
	//What is our target? - center of the screen
	target := Vector{
		X: ScreenWidth / 2,
		Y: ScreenHeight / 2,
	}
	//Pick a random angle for meteor movement
	angle := rand.Float64() * 2 * math.Pi

	//The distance from the center where the meteor should spawn at (1/2 width + arbitrary distance)
	r := ScreenWidth/2.0 + 500
	//Create the position vector using the angle.
	pos := Vector{
		X: target.X + math.Cos(angle)*r,
		Y: target.Y + math.Cos(angle)*r,
	}

	//Keep the meteor moving towards the center of the screen
	//give meteor a random velocity
	velocity := baseVelocity + rand.Float64()*1.5

	//create a direction vector and normalize it
	direction := Vector{
		X: target.X - pos.X,
		Y: target.Y - pos.Y,
	}
	normalizeDirection := direction.Normalize()

	//create a movement vector
	movement := Vector{
		X: normalizeDirection.X * velocity,
		Y: normalizeDirection.Y * velocity,
	}
	//Assign a sprite to a meteor
	sprite := assets.MeteorSprites[rand.Intn(len(assets.MeteorSprites))]

	//Create a collision object for the meteor
	meteorObj := resolv.NewCircle(pos.X, pos.Y, float64(sprite.Bounds().Dx())/2)

	//create a meteor object
	m := &Meteor{
		game:          g,
		position:      pos,
		movement:      movement,
		rotationSpeed: rand.Float64()*(rotationSpeedMax-rotationSpeedMin) + rotationSpeedMin,
		angle:         angle,
		sprite:        sprite,
		meteorObj:     meteorObj,
	}

	m.meteorObj.SetPosition(pos.X, pos.Y)
	m.meteorObj.Tags().Set(MeteorTag | LargeMeteorTag)
	m.meteorObj.SetData(&ObjectData{index: index})

	return m
}

func NewSmallMeteor(baseVelocity float64, g *GameScene, index int) *Meteor {
	//What is our target? - center of the screen
	target := Vector{
		X: ScreenWidth / 2,
		Y: ScreenHeight / 2,
	}
	//Pick a random angle for meteor movement
	//Pick a random angle for meteor movement
	angle := rand.Float64() * 2 * math.Pi

	//The distance from the center where the meteor should spawn at (1/2 width + arbitrary distance)
	r := ScreenWidth/2.0 + 500
	//Create the position vector using the angle.
	pos := Vector{
		X: target.X + math.Cos(angle)*r,
		Y: target.Y + math.Cos(angle)*r,
	}

	//Keep the meteor moving towards the center of the screen
	//give meteor a random velocity
	velocity := baseVelocity + rand.Float64()*1.5

	//create a direction vector and normalize it
	direction := Vector{
		X: target.X - pos.X,
		Y: target.Y - pos.Y,
	}
	normalizeDirection := direction.Normalize()

	//create a movement vector
	movement := Vector{
		X: normalizeDirection.X * velocity,
		Y: normalizeDirection.Y * velocity,
	}
	//Assign a sprite to a meteor
	sprite := assets.MeteorSpritesSmall[rand.Intn(len(assets.MeteorSpritesSmall))]

	//Create a collision object for the meteor
	meteorObj := resolv.NewCircle(pos.X, pos.Y, float64(sprite.Bounds().Dx())/2)

	//create a meteor object
	m := &Meteor{
		game:          g,
		position:      pos,
		movement:      movement,
		rotationSpeed: rand.Float64()*(rotationSpeedMax-rotationSpeedMin) + rotationSpeedMin,
		angle:         angle,
		sprite:        sprite,
		meteorObj:     meteorObj,
	}

	m.meteorObj.SetPosition(pos.X, pos.Y)
	m.meteorObj.Tags().Set(MeteorTag | SmallMeteorTag)
	m.meteorObj.SetData(&ObjectData{index: index})

	return m
}

func (m *Meteor) Draw(screen *ebiten.Image) {
	bounds := m.sprite.Bounds()
	halfWidth := float64(bounds.Dx()) / 2
	halfHeight := float64(bounds.Dy()) / 2

	op := &ebiten.DrawImageOptions{}
	op.GeoM.Translate(-halfWidth, -halfHeight)
	op.GeoM.Rotate(m.rotation)
	op.GeoM.Translate(halfWidth, halfHeight)
	op.GeoM.Translate(m.position.X, m.position.Y)
	screen.DrawImage(m.sprite, op)

}

func (m *Meteor) Update() {
	dx := m.movement.X
	dy := m.movement.Y

	m.position.X += dx
	m.position.Y += dy
	m.rotation += m.rotationSpeed

	//keep meteor on screen
	m.KeepOnScreen()
	m.meteorObj.SetPosition(m.position.X, m.position.Y)
}

func (m *Meteor) KeepOnScreen() {
	if m.position.X >= float64(ScreenWidth) {
		m.position.X = 0
		m.meteorObj.SetPosition(m.position.X, m.position.Y)
	}
	if m.position.X < 0 {
		m.position.X = ScreenWidth
		m.meteorObj.SetPosition(ScreenWidth, m.position.Y)
	}
	if m.position.Y >= float64(ScreenHeight) {
		m.position.Y = 0
		m.meteorObj.SetPosition(m.position.X, 0)
	}
	if m.position.Y < 0 {
		m.position.Y = ScreenHeight
		m.meteorObj.SetPosition(m.position.X, ScreenHeight)
	}
}
