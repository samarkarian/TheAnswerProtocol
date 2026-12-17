package gui

import (
	"fmt"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
)

type menuScreen struct {
	addr  string
	debug bool
	fonts fonts
}

func (m *menuScreen) update() (screen, error) {
	if inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
		return m, ebiten.Termination
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyEnter) {
		return newPlayScreen(m.fonts, m.debug), nil
	}

	return m, nil
}

func (m *menuScreen) draw(dst *ebiten.Image) {
	if m.debug {
		op := &text.DrawOptions{}
		op.LineSpacing = m.fonts.txtFace.Size
		text.Draw(dst, fmt.Sprintf("TPS: %.0f\nFPS: %.0f\naddr: %s",
			ebiten.ActualTPS(), ebiten.ActualFPS(), m.addr), m.fonts.txtFace, op)
	}
}
