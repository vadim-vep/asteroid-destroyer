package goasteroids

import (
	"gameWithGo/assets"
	"image/color"
	"os"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
)

type GameOverScene struct {
	game        *GameScene
	meteors     map[int]*Meteor
	meteorCount int
	stars       []*Star
}

func (o *GameOverScene) Draw(screen *ebiten.Image) {
	//draw stars
	for _, s := range o.stars {
		s.Draw(screen)
	}

	//draw meteors
	for _, m := range o.meteors {
		m.Draw(screen)
	}

	//game over text
	textToDraw := "GAME OVER"
	op := &text.DrawOptions{
		LayoutOptions: text.LayoutOptions{
			PrimaryAlign: text.AlignCenter,
		},
	}
	op.ColorScale.ScaleWithColor(color.White)
	op.GeoM.Translate(float64(ScreenWidth/2), float64(ScreenHeight/2))
	text.Draw(screen, textToDraw, &text.GoTextFace{
		Source: assets.TitleFont,
		Size:   48,
	}, op)

	if o.game.score > originalHighScore {
		textToDraw = "NEW HIGH SCORE!"
		op = &text.DrawOptions{
			LayoutOptions: text.LayoutOptions{
				PrimaryAlign: text.AlignCenter,
			},
		}
		op.ColorScale.ScaleWithColor(color.White)
		op.GeoM.Translate(float64(ScreenWidth/2), float64(ScreenHeight/2+100))
		text.Draw(screen, textToDraw, &text.GoTextFace{
			Source: assets.TitleFont,
			Size:   48,
		}, op)
	}
}

func (o *GameOverScene) Update(state *State) error {
	//update meteors
	if len(o.meteors) < 10 {
		m := NewMeteor(0.25, &GameScene{}, len(o.meteors)-1)
		o.meteorCount++
		o.meteors[o.meteorCount] = m
	}

	//update meteors
	for _, m := range o.meteors {
		m.Update()
	}

	//check if spacebar is pressed
	if inpututil.IsKeyJustPressed(ebiten.KeySpace) {
		o.game.Reset()
		state.SceneManager.GoToScene(o.game)
	}

	//check if Q is pressed to exist game
	if inpututil.IsKeyJustPressed(ebiten.KeyQ) {
		os.Exit(0)
	}

	return nil
}
