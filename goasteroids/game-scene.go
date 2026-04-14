package goasteroids

import (
	"fmt"
	"gameWithGo/assets"
	"image/color"
	"log"
	"math/rand"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/audio"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/solarlune/resolv"
)

const (
	baseMeteorVelocity   = 0.25
	meteorSpawnTime      = 100 * time.Millisecond
	meteorSpeedUpAmount  = 0.01
	meteorSpeedUpTime    = 1000 * time.Millisecond
	cleanOfExplosionTime = 200 * time.Millisecond
	baseBeatWaitTime     = 1600
	numberOfStars        = 1000
)

// GameScene represents the main gameplay scene, managing the player, meteors, lasers, score, and in-game systems.
type GameScene struct {
	player                *Player
	baseVelocity          float64
	meteorCount           int
	meteorSpawnTimer      *Timer
	meteors               map[int]*Meteor
	meteorsForLevel       int
	velocityTimer         *Timer
	space                 *resolv.Space //space for all collision objects
	lasers                map[int]*Laser
	laserCount            int
	score                 int
	explosionSmallSprite  *ebiten.Image
	explosionLargeSprite  *ebiten.Image
	explosionFrames       []*ebiten.Image
	cleanUpTimer          *Timer
	playerIsDead          bool
	audioContext          *audio.Context
	thrustPlayerSound     *audio.Player
	exhaust               *Exhaust
	laserOnePlayerSound   *audio.Player
	laserTwoPlayerSound   *audio.Player
	laserThreePlayerSound *audio.Player
	explosionPlayerSound  *audio.Player
	beatOnePlayerSound    *audio.Player
	beatTwoPlayerSound    *audio.Player
	beatTimer             *Timer
	beatWaitTime          int
	playBeatOneSound      bool
	stars                 []*Star
	currentLevel          int
	shield                *Shield
	shieldUpPlayer        *audio.Player
}

func NewGameScene() *GameScene {
	g := &GameScene{}
	g.meteorSpawnTimer = NewTimer(meteorSpawnTime)
	g.baseVelocity = baseMeteorVelocity
	g.velocityTimer = NewTimer(meteorSpeedUpTime)
	g.meteors = make(map[int]*Meteor)
	g.meteorCount = 0
	g.meteorsForLevel = 2
	g.space = resolv.NewSpace(ScreenWidth, ScreenHeight, 16, 16)
	g.beatTimer = NewTimer(2 * time.Second)
	g.beatWaitTime = baseBeatWaitTime

	g.player = NewPlayer(g)
	g.space.Add(g.player.playerObj)

	g.lasers = make(map[int]*Laser)
	g.laserCount = 0

	g.explosionLargeSprite = assets.ExplosionLargeSprite
	g.explosionSmallSprite = assets.ExplosionSmallSprite
	g.cleanUpTimer = NewTimer(cleanOfExplosionTime)

	g.explosionFrames = assets.Explosion

	//load audio
	g.audioContext = audio.NewContext(44100)
	thrustPlayer, _ := g.audioContext.NewPlayer(assets.ThrustSounds)
	g.thrustPlayerSound = thrustPlayer

	laserOnePlayer, _ := g.audioContext.NewPlayer(assets.Laser1Sound)
	g.laserOnePlayerSound = laserOnePlayer

	laserTwoPlayer, _ := g.audioContext.NewPlayer(assets.Laser2Sound)
	g.laserTwoPlayerSound = laserTwoPlayer

	laserThreePlayer, _ := g.audioContext.NewPlayer(assets.Laser3Sound)
	g.laserThreePlayerSound = laserThreePlayer

	explosionPlayer, _ := g.audioContext.NewPlayer(assets.ExplosionSound)
	g.explosionPlayerSound = explosionPlayer

	beatOnePlayer, _ := g.audioContext.NewPlayer(assets.BeatOneSound)
	beatTwoPlayer, _ := g.audioContext.NewPlayer(assets.BeatTwoSound)
	g.beatOnePlayerSound = beatOnePlayer
	g.beatTwoPlayerSound = beatTwoPlayer

	g.stars = GenerateStars(numberOfStars)

	g.currentLevel = 1

	g.shieldUpPlayer, _ = g.audioContext.NewPlayer(assets.ShieldSounds)

	return g
}

// Update handles the game state updates such as player actions, meteor spawning, and interactions with lasers or meteors.
func (g *GameScene) Update(state *State) error {
	g.player.Update()
	g.updateExhaust()

	g.updateShield()
	g.isPlayerDying()

	g.IsPlayerDead(state)

	g.spawnMeteors()
	for _, m := range g.meteors {
		m.Update()
	}

	for _, l := range g.lasers {
		l.Update()
	}
	g.speedUpMeteors()
	g.isPlayerCollidingWithMeteor()

	g.IsMeteorHitByLaser()
	g.cleanUpMeteorsAndAliens()

	g.beatSound()

	g.isLevelComplete(state)

	return nil
}

func (g *GameScene) Draw(screen *ebiten.Image) {
	//draw stars
	for _, s := range g.stars {
		s.Draw(screen)
	}

	//draw player ship
	g.player.Draw(screen)

	//draw exhaust
	if g.exhaust != nil {
		g.exhaust.Draw(screen)
	}

	//draw shield
	if g.shield != nil {
		g.shield.Draw(screen)
	}

	//Draw meteors
	for _, m := range g.meteors {
		m.Draw(screen)
	}
	//Draw lasers
	for _, l := range g.lasers {
		l.Draw(screen)
	}

	//Draw Life Indicators
	if len(g.player.lifeIndicators) > 0 {
		for _, l := range g.player.lifeIndicators {
			l.Draw(screen)
		}
	}

	//Draw shield indicators
	if len(g.player.shieldIndicators) > 0 {
		for _, s := range g.player.shieldIndicators {
			s.Draw(screen)
		}
	}

	//draw hyperspace indicator
	if g.player.hyperspaceTimer == nil || g.player.hyperspaceTimer.IsReady() {
		g.player.HyperspaceIndicator.Draw(screen)
	}

	//update and draw score
	textToDraw := fmt.Sprintf("Score: %06d", g.score)
	op := &text.DrawOptions{
		LayoutOptions: text.LayoutOptions{
			PrimaryAlign: text.AlignCenter,
		},
	}

	op.ColorScale.ScaleWithColor(color.White)
	op.GeoM.Translate(ScreenWidth/2, 40)
	text.Draw(screen, textToDraw,
		&text.GoTextFace{
			Source: assets.ScoreFont,
			Size:   24},
		op)

	//update and draw high score

	textToDraw = fmt.Sprintf("High Score: %06d", highScore)
	op = &text.DrawOptions{
		LayoutOptions: text.LayoutOptions{
			PrimaryAlign: text.AlignCenter,
		},
	}

	op.ColorScale.ScaleWithColor(color.White)
	op.GeoM.Translate(ScreenWidth/2, 75)
	text.Draw(screen, textToDraw,
		&text.GoTextFace{
			Source: assets.ScoreFont,
			Size:   16},
		op)

	//update and draw current level
	textToDraw = fmt.Sprintf("Level: %d", g.currentLevel)
	op = &text.DrawOptions{
		LayoutOptions: text.LayoutOptions{
			PrimaryAlign: text.AlignCenter,
		},
	}

	op.ColorScale.ScaleWithColor(color.White)
	op.GeoM.Translate(ScreenWidth/2, ScreenHeight-40)
	text.Draw(screen, textToDraw,
		&text.GoTextFace{
			Source: assets.LevelFont,
			Size:   16},
		op)
}

func (g *GameScene) beatSound() {
	g.beatTimer.Update()
	if g.beatTimer.IsReady() {
		if g.playBeatOneSound {
			_ = g.beatOnePlayerSound.Rewind()
			g.beatOnePlayerSound.Play()
			g.beatTimer.Reset()

		} else {
			_ = g.beatTwoPlayerSound.Rewind()
			g.beatTwoPlayerSound.Play()
			g.beatTimer.Reset()

		}
		g.playBeatOneSound = !g.playBeatOneSound

		//speed up the timer
		if g.beatWaitTime > 400 {
			g.beatWaitTime -= 25
			g.beatTimer = NewTimer(time.Duration(g.beatWaitTime) * time.Millisecond)
		}
	}
}

func (g *GameScene) Layout(outsideWidth, outsideHeight int) (ScreenWidth, ScreenHeight int) {
	return outsideWidth, outsideHeight
}

func (g *GameScene) updateExhaust() {
	if g.exhaust != nil {
		g.exhaust.Update()
	}
}

func (g *GameScene) IsMeteorHitByLaser() {
	for _, l := range g.lasers {
		for _, m := range g.meteors {
			if l.laserObj.IsIntersecting(m.meteorObj) {
				if m.meteorObj.Tags().Has(SmallMeteorTag) {
					fmt.Println("small meteor hit by laser")
					m.sprite = g.explosionSmallSprite
					g.score++
					//for small meteor
					if !g.explosionPlayerSound.IsPlaying() {
						_ = g.explosionPlayerSound.Rewind()
						g.explosionPlayerSound.Play()
					}
				} else {
					//for large meteor

					fmt.Println("large meteor hit by laser")
					oldPos := m.meteorObj.Position()
					m.sprite = g.explosionLargeSprite
					g.score++

					if !g.explosionPlayerSound.IsPlaying() {
						_ = g.explosionPlayerSound.Rewind()
						g.explosionPlayerSound.Play()
					}

					numToSpawn := rand.Intn(numberOfSmallMeteorsFromLargeOne)

					for i := 0; i < numToSpawn; i++ {
						meteor := NewSmallMeteor(baseMeteorVelocity, g, len(g.meteors)-1)
						meteor.position = Vector{
							oldPos.X + float64(rand.Intn(100-50)+50),
							oldPos.Y + float64(rand.Intn(100-50)+50)}
						meteor.meteorObj.SetPosition(meteor.position.X, meteor.position.Y)
						g.space.Add(meteor.meteorObj)
						g.meteorCount++
						g.meteors[m.game.meteorCount] = meteor
					}
				}
			}
		}
	}
}

func (g *GameScene) spawnMeteors() {
	g.meteorSpawnTimer.Update()
	if g.meteorSpawnTimer.IsReady() {
		g.meteorSpawnTimer.Reset()
		if len(g.meteors) < g.meteorsForLevel && g.meteorCount < g.meteorsForLevel {
			m := NewMeteor(g.baseVelocity, g, len(g.meteors)-1)
			g.space.Add(m.meteorObj)
			g.meteorCount++
			g.meteors[g.meteorCount] = m
		}
	}
}

func (g *GameScene) speedUpMeteors() {
	g.velocityTimer.Update()
	if g.velocityTimer.IsReady() {
		g.velocityTimer.Reset()
		g.baseVelocity += meteorSpeedUpAmount
	}
}

func (g *GameScene) isPlayerCollidingWithMeteor() {
	for _, m := range g.meteors {
		if m.meteorObj.IsIntersecting(g.player.playerObj) {
			if !g.player.isShielded {
				g.player.isDying = true

				if !g.explosionPlayerSound.IsPlaying() {
					_ = g.explosionPlayerSound.Rewind()
					g.explosionPlayerSound.Play()
				}
				break
			} else {
				//bounce the meteor off the player
				g.bounceMeteor(m)

			}
		}
	}
}

func (g *GameScene) cleanUpMeteorsAndAliens() {
	g.cleanUpTimer.Update()
	if g.cleanUpTimer.IsReady() {
		for i, m := range g.meteors {
			if m.sprite == g.explosionSmallSprite || m.sprite == g.explosionLargeSprite {
				delete(g.meteors, i)
				g.space.Remove(m.meteorObj)
			}
		}
		g.cleanUpTimer.Reset()
	}
}

func (g *GameScene) isPlayerDying() {
	if g.player.isDying {
		g.player.dyingTimer.Update()
		if g.player.dyingTimer.IsReady() {
			g.player.dyingTimer.Reset()
			g.player.dyingCounter++
			if g.player.dyingCounter == 12 {
				g.player.isDying = false
				g.player.isDead = true
			} else if g.player.dyingCounter < 12 {
				g.player.sprite = g.explosionFrames[g.player.dyingCounter]
			} else {
				//do nothing
			}
		}
	}

}

func (g *GameScene) IsPlayerDead(state *State) {
	if g.playerIsDead {
		g.player.livesRemaining--
		if g.player.livesRemaining == 0 {

			//New High Score?
			if g.score > highScore {
				log.Println("New High Score!", g.score)
				highScore = g.score
				err := updateHighScore(highScore)
				if err != nil {
					log.Println(err)
				}
			}

			state.SceneManager.GoToScene(&GameOverScene{
				game:        g,
				meteors:     make(map[int]*Meteor),
				meteorCount: 5,
				stars:       GenerateStars(numberOfStars),
			})
		} else {
			score := g.score
			livesRemaining := g.player.livesRemaining
			lifeSlice := g.player.lifeIndicators[:len(g.player.lifeIndicators)-1]
			stars := g.stars

			shieldsRemaining := g.player.shieldsRemaining
			shieldIndicatorSlice := g.player.shieldIndicators

			g.Reset()
			g.player.livesRemaining = livesRemaining
			g.score = score
			g.player.lifeIndicators = lifeSlice
			g.stars = stars
			g.player.shieldsRemaining = shieldsRemaining
			g.player.shieldIndicators = shieldIndicatorSlice
		}
	}
}

func (g *GameScene) Reset() {
	g.player = NewPlayer(g)
	g.meteors = make(map[int]*Meteor)
	g.meteorCount = 0
	g.lasers = make(map[int]*Laser)
	g.laserCount = 0
	g.score = 0
	g.meteorSpawnTimer.Reset()
	g.baseVelocity = baseMeteorVelocity
	g.velocityTimer.Reset()
	g.playerIsDead = false
	g.exhaust = nil
	g.space.RemoveAll()
	g.space.Add(g.player.playerObj)
	g.stars = GenerateStars(numberOfStars)
	g.player.shieldsRemaining = numberOfShields
	g.player.isShielded = false

}

func (g *GameScene) isLevelComplete(state *State) {
	if g.meteorCount >= g.meteorsForLevel && len(g.meteors) == 0 {
		g.baseVelocity = baseMeteorVelocity
		g.currentLevel++
		if g.currentLevel%5 == 0 {
			if g.player.livesRemaining < 6 {
				g.player.livesRemaining++
				x := float64(20 + len(g.player.lifeIndicators)*50)
				y := 16.0
				g.player.lifeIndicators = append(g.player.lifeIndicators,
					NewLifeIndicator(Vector{x, y}))
			}
		}
		g.beatWaitTime = baseBeatWaitTime
		state.SceneManager.GoToScene(&LevelStartsScene{
			game:           g,
			nextLevelTimer: NewTimer(time.Duration(g.currentLevel*1000) * time.Millisecond),
			stars:          GenerateStars(numberOfStars),
		})
	}
}

func (g *GameScene) updateShield() {
	if g.shield != nil {
		g.shield.Update()
	}

}

func (g *GameScene) bounceMeteor(m *Meteor) {
	direction := Vector{
		X: (ScreenWidth/2 - m.position.X) * -1,
		Y: (ScreenHeight/2 - m.position.Y) * -1,
	}
	normalizeDirection := direction.Normalize()
	velocity := g.baseVelocity

	movement := Vector{
		X: normalizeDirection.X * velocity,
		Y: normalizeDirection.Y * velocity,
	}
	m.movement = movement
	m.meteorObj.SetPosition(m.position.X+movement.X, m.position.Y+movement.Y)
}
