// Package gui implements the graphical user interface client.
package gui

import (
	"fmt"
	"image"
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"github.com/samarkarian/TheAnswerProtocol/internal/gui/assets"
)

const (
	screenWidth  = 1280
	screenHeight = 720
)

type game struct {
	addr string

	walls []rect
	p     player
}

func (g *game) Update() error {
	if inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
		return ebiten.Termination
	}
	g.p.move(
		ebiten.IsKeyPressed(ebiten.KeyArrowUp) || ebiten.IsKeyPressed(ebiten.KeyW),
		ebiten.IsKeyPressed(ebiten.KeyDown) || ebiten.IsKeyPressed(ebiten.KeyS),
		ebiten.IsKeyPressed(ebiten.KeyArrowLeft) || ebiten.IsKeyPressed(ebiten.KeyA),
		ebiten.IsKeyPressed(ebiten.KeyArrowRight) || ebiten.IsKeyPressed(ebiten.KeyD),
		g.walls,
	)
	return nil
}

func (g *game) Draw(screen *ebiten.Image) {
	screen.Fill(color.RGBA{20, 20, 50, 255})
	for _, r := range g.walls {
		vector.FillRect(screen, float32(r.x), float32(r.y), float32(r.w), float32(r.h), color.RGBA{255, 255, 255, 255}, true)
	}
	vector.FillRect(screen, float32(g.p.r.x), float32(g.p.r.y), float32(g.p.r.w), float32(g.p.r.h), color.RGBA{255, 0, 0, 255}, true)
	ebitenutil.DebugPrint(screen, fmt.Sprintf("TPS: %.0f\nFPS: %.0f\naddr: %s\nx, y: %.2f, %.2f",
		ebiten.ActualTPS(), ebiten.ActualFPS(), g.addr, g.p.r.x, g.p.r.y))
}

func (g *game) Layout(_, _ int) (int, int) {
	return screenWidth, screenHeight
}

// Run runs a graphical user interface.
// addr is the server address, pre-fills the server address field of the main menu.
// It blocks until the window is closed. It returns nil if the user exits normally.
// Run must be called from the main thread.
func Run(addr string) error {
	_, img, err := assets.Image("icon.png")
	if err != nil {
		return err
	}
	ebiten.SetWindowTitle("The Answer Protocol")
	ebiten.SetWindowIcon([]image.Image{img})
	ebiten.SetWindowResizingMode(ebiten.WindowResizingModeEnabled)
	ebiten.SetWindowSize(screenWidth, screenHeight)

	g := &game{
		addr: addr,
		p:    player{rect{400, 400, 20, 80}},
		walls: []rect{
			{300, 300, 300, 5},
			{300, 300, 5, 300},
			{300, 600, 280, 5},
			{600, 300, 5, 300},
		}}
	if err := ebiten.RunGame(g); err != nil {
		return fmt.Errorf("gui: run game: %w", err)
	}
	return nil
}
