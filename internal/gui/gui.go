// Package gui implements the graphical user interface client.
package gui

import (
	"fmt"
	"image"
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"github.com/samarkarian/TheAnswerProtocol/internal/gui/assets"
)

const (
	screenWidth  = 1920
	screenHeight = 1080
)

type game struct {
	current screen
}

func (g *game) Update() error {
	next, err := g.current.update()
	if next != nil {
		g.current = next
	}
	return err
}

func fillRect(dst *ebiten.Image, r rect, c color.Color) {
	vector.FillRect(dst, float32(r.x), float32(r.y), float32(r.w), float32(r.h), c, true)
}

func drawLabel(dst *ebiten.Image, e entity, face *text.GoTextFace) {
	op := &text.DrawOptions{}
	op.GeoM.Translate(e.r.x+e.r.w/2, e.r.y-face.Size)
	op.PrimaryAlign = text.AlignCenter
	text.Draw(dst, e.id, face, op)
}

func drawButton(dst *ebiten.Image, label string, r rect, face *text.GoTextFace, bgColor, fgColor color.Color) {
	fillRect(dst, r, bgColor)
	op := &text.DrawOptions{}
	op.PrimaryAlign = text.AlignCenter
	op.SecondaryAlign = text.AlignCenter
	op.ColorScale.ScaleWithColor(fgColor)
	op.GeoM.Translate(r.x+r.w/2, r.y+r.h/2)
	text.Draw(dst, label, face, op)
}

func (g *game) Draw(dst *ebiten.Image) {
	g.current.draw(dst)
}

func (g *game) Layout(_, _ int) (int, int) {
	return screenWidth, screenHeight
}

// Run runs a graphical user interface.
// addr is the server address, pre-fills the server address field of the main menu.
// debug is a flag, it turns on useful informations for development.
// It blocks until the window is closed. It returns nil if the user exits normally.
// Run must be called from the main thread.
func Run(addr string, debug bool) error {
	_, img, err := assets.Image("icon.png")
	if err != nil {
		return err
	}
	ebiten.SetWindowTitle("The Answer Protocol")
	ebiten.SetWindowIcon([]image.Image{img})
	ebiten.SetWindowResizingMode(ebiten.WindowResizingModeEnabled)
	ebiten.SetWindowSize(screenWidth, screenHeight)

	txtSrc, err := assets.Font()
	if err != nil {
		return err
	}
	titleSrc, err := assets.TitleFont()
	if err != nil {
		return err
	}

	f := fonts{
		txtFace:   &text.GoTextFace{Source: txtSrc, Size: 18},
		titleFace: &text.GoTextFace{Source: titleSrc, Size: 32},
	}

	g := &game{
		current: newMenuScreen(addr, f, debug),
	}
	err = ebiten.RunGame(g)
	ps, ok := g.current.(*playScreen)
	if ok {
		// TODO: send QUIT
		_ = ps.net.c.Close()
	}
	if err != nil {
		return fmt.Errorf("gui: run game: %w", err)
	}
	return nil
}
