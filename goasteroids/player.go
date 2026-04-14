package goasteroids

import (
	"gameWithGo/assets"
	"math"
	"math/rand"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/solarlune/resolv"
)

const (
	rotationPerSecond    = math.Pi
	maxAcceleration      = 8.0
	ScreenWidth          = 1280
	ScreenHeight         = 720
	shootCoolDown        = time.Millisecond * 150
	burstCoolDown        = time.Millisecond * 500
	laserSpawnOffset     = 50.0
	maxShotsPerBurst     = 3
	dyingAnimationAmount = 50 * time.Millisecond
	numberOfLives        = 3
	numberOfShields      = 3
	shieldDuration       = 6 * time.Second
	hyperspaceCooldown   = 10 * time.Second
	driftTime            = 30 * time.Second
)

var curAcceleration float64
var shotsFired int

type Player struct {
	game                *GameScene
	sprite              *ebiten.Image
	rotation            float64
	position            Vector
	playerVelocity      float64
	playerObj           *resolv.Circle
	shootCoolDown       *Timer
	burstCoolDown       *Timer
	isShielded          bool
	isDying             bool
	isDead              bool
	dyingTimer          *Timer
	dyingCounter        int
	livesRemaining      int
	lifeIndicators      []*LifeIndicator
	shieldTimer         *Timer
	shieldsRemaining    int
	shieldIndicators    []*ShieldIndicator
	HyperspaceIndicator *HyperspaceIndicator
	hyperspaceTimer     *Timer
	driftTimer          *Timer
	driftAngle          float64
}

func NewPlayer(game *GameScene) *Player {
	sprite := assets.PlayerSprite

	//Center player sprite on screen
	//bounds - these are bounds of a sprite image
	bounds := sprite.Bounds()
	//halfWidth and halfHeight are half of the width and height of the sprite (its center)
	halfWidth := float64(bounds.Dx()) / 2
	halfHeight := float64(bounds.Dy()) / 2
	//to position sprite in the center, we need to subtract half of the width and height of sprite
	//from the screen width and height
	position := Vector{
		ScreenWidth/2 - halfWidth,
		ScreenHeight/2 - halfHeight,
	}

	//create a collision object for the player
	playerObj := resolv.NewCircle(position.X, position.Y, float64(sprite.Bounds().Dx())/2)

	var lifeIndicators []*LifeIndicator
	var xPosition = 20.0
	for i := 0; i < numberOfLives; i++ {
		lifeIndicators = append(lifeIndicators, NewLifeIndicator(Vector{xPosition, 10.0}))
		xPosition += 50.0
	}

	var shieldIndicators []*ShieldIndicator
	var xShieldPosition = 45.0
	for i := 0; i < numberOfShields; i++ {
		shieldIndicators = append(shieldIndicators, NewShieldIndicator(Vector{xShieldPosition, 60.0}))
		xShieldPosition += 50.0

	}

	p := &Player{
		position:         position,
		sprite:           sprite,
		game:             game,
		playerObj:        playerObj,
		shootCoolDown:    NewTimer(shootCoolDown),
		burstCoolDown:    NewTimer(burstCoolDown),
		isShielded:       false,
		isDying:          false,
		isDead:           false,
		dyingTimer:       NewTimer(dyingAnimationAmount),
		dyingCounter:     0,
		livesRemaining:   numberOfLives,
		lifeIndicators:   lifeIndicators,
		shieldsRemaining: numberOfShields,
		shieldIndicators: shieldIndicators,
		HyperspaceIndicator: NewHyperspaceIndicator(Vector{
			37.0,
			95.0,
		}),
		hyperspaceTimer: nil,
		driftTimer:      nil,
	}

	p.playerObj.SetPosition(position.X, position.Y)
	p.playerObj.Tags().Set(PlayerTag)

	return p
}

func (p *Player) Draw(screen *ebiten.Image) {
	bounds := p.sprite.Bounds()
	halfWidth := float64(bounds.Dx()) / 2
	halfHeight := float64(bounds.Dy()) / 2

	op := &ebiten.DrawImageOptions{}

	op.GeoM.Translate(-halfWidth, -halfHeight)
	op.GeoM.Rotate(p.rotation)
	op.GeoM.Translate(halfWidth, halfHeight)

	op.GeoM.Translate(p.position.X, p.position.Y)

	screen.DrawImage(p.sprite, op)
}

func (p *Player) Update() {
	speed := rotationPerSecond / float64(ebiten.TPS())

	p.isPlayerDead()

	if ebiten.IsKeyPressed(ebiten.KeyLeft) {
		p.rotation -= speed
	}

	if ebiten.IsKeyPressed(ebiten.KeyRight) {
		p.rotation += speed
	}

	p.accelerate()
	p.useShield()
	p.isDoneAccelerating()
	p.reverse()
	p.isDoneReversing()
	p.isPlayerDrifting()
	p.isDriftFinished()
	p.updateExhaustSprite()

	p.playerObj.SetPosition(p.position.X, p.position.Y)

	p.burstCoolDown.Update()
	p.shootCoolDown.Update()
	p.FireLaser()

	p.hyperspace()
	if p.hyperspaceTimer != nil {
		p.hyperspaceTimer.Update()
	}

}

func (p *Player) isPlayerDead() {
	if p.isDead {
		p.game.playerIsDead = true
	}
}

func (p *Player) accelerate() {

	if ebiten.IsKeyPressed(ebiten.KeyUp) {
		p.driftTimer = nil
		p.keepOnScreen()
		if curAcceleration < maxAcceleration {
			curAcceleration = p.playerVelocity + 4
		}
		if curAcceleration >= maxAcceleration {
			curAcceleration = maxAcceleration
		}

		p.playerVelocity = curAcceleration

		//Move in the direction of the player
		dx := math.Sin(p.rotation) * curAcceleration
		dy := math.Cos(p.rotation) * -curAcceleration

		//Show Exhaust
		bounds := p.sprite.Bounds()
		halfWidth := float64(bounds.Dx()) / 2
		halfHeight := float64(bounds.Dy()) / 2

		//Where to spawn the exhaust
		spawnPos := Vector{
			X: p.position.X + halfWidth + math.Sin(p.rotation)*exhaustSpawnOffset,
			Y: p.position.Y + halfHeight + math.Cos(p.rotation)*-exhaustSpawnOffset,
		}

		p.game.exhaust = NewExhaust(spawnPos, p.rotation+180.0*math.Pi/180.0)

		//Move the player on the screen
		p.position.X += dx
		p.position.Y += dy

		if !p.game.thrustPlayerSound.IsPlaying() {
			_ = p.game.thrustPlayerSound.Rewind()
			p.game.thrustPlayerSound.Play()

		}
	}
}

func (p *Player) isDoneAccelerating() {
	if inpututil.IsKeyJustReleased(ebiten.KeyUp) {
		if p.game.thrustPlayerSound.IsPlaying() {
			p.game.thrustPlayerSound.Pause()
		}
		//Figure out velocity
		if p.playerVelocity < curAcceleration*10 {
			//Subtract a bit from speed
			p.playerVelocity = curAcceleration*10 - 5.0
		}

		if p.playerVelocity < 0 {
			p.playerVelocity = 0
		}

		curAcceleration = 0

		//create a drift timer
		p.driftTimer = NewTimer(driftTime)

		//save angle of rotation
		p.driftAngle = p.rotation
	}
}

func (p *Player) reverse() {
	if ebiten.IsKeyPressed(ebiten.KeyDown) {
		p.driftTimer = nil
		p.keepOnScreen()
		dx := math.Sin(p.rotation) * -3
		dy := math.Cos(p.rotation) * 3

		bounds := p.sprite.Bounds()
		halfWidth := float64(bounds.Dx()) / 2
		halfHeight := float64(bounds.Dy()) / 2

		spawnPos := Vector{
			p.position.X + halfWidth + math.Sin(p.rotation)*-exhaustSpawnOffset,
			p.position.Y + halfHeight + math.Cos(p.rotation)*exhaustSpawnOffset,
		}

		p.game.exhaust = NewExhaust(spawnPos, p.rotation+180.0*math.Pi/180.0)
		p.position.X += dx
		p.position.Y += dy

		p.playerObj.SetPosition(p.position.X, p.position.Y)

		if !p.game.thrustPlayerSound.IsPlaying() {
			_ = p.game.thrustPlayerSound.Rewind()
			p.game.thrustPlayerSound.Play()
		}
	}
}

func (p *Player) isDoneReversing() {
	if inpututil.IsKeyJustReleased(ebiten.KeyDown) {
		if p.game.thrustPlayerSound.IsPlaying() {
			p.game.thrustPlayerSound.Pause()
		}
	}
}

func (p *Player) updateExhaustSprite() {
	if !ebiten.IsKeyPressed(ebiten.KeyUp) && !ebiten.IsKeyPressed(ebiten.KeyDown) && p.game.exhaust != nil {
		p.game.exhaust = nil
	}
}

func (p *Player) keepOnScreen() {
	if p.position.X >= float64(ScreenWidth) {
		p.position.X = 0
		p.playerObj.SetPosition(0, p.position.Y)
	}
	if p.position.X < 0 {
		p.position.X = ScreenWidth
		p.playerObj.SetPosition(ScreenWidth, p.position.Y)
	}
	if p.position.Y >= float64(ScreenHeight) {
		p.position.Y = 0
		p.playerObj.SetPosition(p.position.X, 0)
	}
	if p.position.Y < 0 {
		p.position.Y = ScreenHeight
		p.playerObj.SetPosition(p.position.X, ScreenHeight)
	}

}

func (p *Player) FireLaser() {
	if p.burstCoolDown.IsReady() {

		if p.shootCoolDown.IsReady() && ebiten.IsKeyPressed(ebiten.KeySpace) {

			p.shootCoolDown.Reset()
			shotsFired++

			if shotsFired <= maxShotsPerBurst {
				bounds := p.sprite.Bounds()
				halfWidth := float64(bounds.Dx()) / 2
				halfHeight := float64(bounds.Dy()) / 2

				playerCenter := Vector{
					X: p.position.X + halfWidth,
					Y: p.position.Y + halfHeight,
				}

				spawnPos := Vector{
					X: playerCenter.X + math.Sin(p.rotation)*laserSpawnOffset,
					Y: playerCenter.Y + math.Cos(p.rotation)*-laserSpawnOffset,
				}
				p.game.laserCount++
				laser := NewLaser(spawnPos, p.rotation, p.game.laserCount, p.game)
				p.game.lasers[p.game.laserCount] = laser
				p.game.space.Add(laser.laserObj)

				switch shotsFired {
				case 1:
					if !p.game.laserOnePlayerSound.IsPlaying() {
						_ = p.game.laserOnePlayerSound.Rewind()
						p.game.laserOnePlayerSound.Play()
					}
				case 2:
					if !p.game.laserTwoPlayerSound.IsPlaying() {
						_ = p.game.laserTwoPlayerSound.Rewind()
						p.game.laserTwoPlayerSound.Play()
					}
				case 3:
					if !p.game.laserThreePlayerSound.IsPlaying() {
						_ = p.game.laserThreePlayerSound.Rewind()
						p.game.laserThreePlayerSound.Play()
					}
				}
			} else {
				p.burstCoolDown.Reset()

				shotsFired = 0
			}
		}
	}
}

func (p *Player) useShield() {
	if ebiten.IsKeyPressed(ebiten.KeyE) && !p.isShielded && p.shieldsRemaining > 0 {
		if !p.game.shieldUpPlayer.IsPlaying() {
			_ = p.game.shieldUpPlayer.Rewind()
			p.game.shieldUpPlayer.Play()
		}

		p.isShielded = true
		p.shieldTimer = NewTimer(shieldDuration)
		p.game.shield = NewShield(p.position, p.rotation, p.game)
		p.shieldsRemaining--
		p.shieldIndicators = p.shieldIndicators[:len(p.shieldIndicators)-1]

	}
	if p.shieldTimer != nil && p.isShielded {
		p.shieldTimer.Update()
	}

	if p.shieldTimer != nil && p.shieldTimer.IsReady() {
		p.shieldTimer = nil
		p.isShielded = false
		p.game.space.Remove(p.game.shield.shieldObj)
		p.game.shield = nil
	}
}

func (p *Player) hyperspace() {
	if ebiten.IsKeyPressed(ebiten.KeyF) && (p.hyperspaceTimer == nil || p.hyperspaceTimer.IsReady()) {
		var randX, randY int
		for {
			randX = rand.Intn(ScreenWidth)
			randY = rand.Intn(ScreenHeight)
			collision := p.game.checkCollision(p.playerObj, nil)
			if !collision {
				break
			}
		}
		p.position.X = float64(randX)
		p.position.Y = float64(randY)

		if p.hyperspaceTimer == nil {
			p.hyperspaceTimer = NewTimer(hyperspaceCooldown)
		}
		p.hyperspaceTimer.Reset()
	}

}

func (p *Player) isPlayerDrifting() {
	if p.driftTimer != nil {
		p.keepOnScreen()

		p.driftTimer.Update()

		decelerationSpeed := p.playerVelocity / float64(ebiten.TPS()) * 1

		p.position.X += math.Sin(p.driftAngle) * decelerationSpeed
		p.position.Y += math.Cos(p.driftAngle) * -decelerationSpeed

		p.playerVelocity -= decelerationSpeed
		if p.playerVelocity < 0 {
			p.playerVelocity = 0
		}
		p.playerObj.SetPosition(p.position.X, p.position.Y)
	}
}

func (p *Player) isDriftFinished() {
	if p.driftTimer != nil && p.driftTimer.IsReady() {
		p.driftTimer = nil
		p.playerVelocity = 0
	}
}
