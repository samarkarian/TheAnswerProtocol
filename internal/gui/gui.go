// Package gui implements the graphical user interface client.
package gui

import (
	"fmt"
	"image"
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"github.com/samarkarian/TheAnswerProtocol/internal/direction"
	"github.com/samarkarian/TheAnswerProtocol/internal/gui/assets"
	"github.com/samarkarian/TheAnswerProtocol/internal/protocol"
)

const (
	screenWidth  = 1920
	screenHeight = 1080
)

type game struct {
	addr string

	current screen

	debug bool
	fonts fonts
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

	ps := &playScreen{
		p: player{
			rect{
				defaultRoomTopX + defaultRoomWidth/2 - playerWidth/2,
				defaultRoomTopY + defaultRoomHeight/2 - playerHeight/2,
				playerWidth,
				playerHeight,
			},
		},
		room: buildLayout(protocol.LookResponse{
			Room: protocol.Room{
				ID:          "loc.hall",
				Name:        "Hall",
				Description: "hall of campus",
				Exits: map[direction.Direction]string{
					direction.North: "loc.cluster1",
					direction.East:  "loc.cluster1",
					direction.South: "loc.cluster1",
					direction.West:  "loc.cluster1",
					"up":            "loc.cluster1",
				},
			},
			Players: []string{"tester", "fake"},
			Items:   []string{"item.coffee", "item.usb_key"},
			NPCs:    []string{"npc.security_guard"},
		}),
		debug: debug,
		fonts: f,
	}

	g := &game{
		addr:    addr,
		debug:   debug,
		current: ps,
		fonts:   f,
	}
	if err := ebiten.RunGame(g); err != nil {
		return fmt.Errorf("gui: run game: %w", err)
	}
	return nil
}
