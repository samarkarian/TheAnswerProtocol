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
}

func (g *game) Update() error {
	if inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
		return ebiten.Termination
	}
	return nil
}

func (g *game) Draw(screen *ebiten.Image) {
	screen.Fill(color.RGBA{20, 20, 50, 255})
	vector.FillRect(screen, 0, 0, 300, 100, color.RGBA{255, 255, 255, 255}, true)
	ebitenutil.DebugPrint(screen, fmt.Sprintf("TPS: %.0f\nFPS: %.0f\naddr: %s", ebiten.ActualTPS(), ebiten.ActualFPS(), g.addr))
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
	}
	if err := ebiten.RunGame(g); err != nil {
		return fmt.Errorf("gui: run game: %w", err)
	}
	return nil
}
