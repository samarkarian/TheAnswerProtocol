// Package gui implements the graphical user interface client.
package gui

import (
	"fmt"
	"image"
	"image/color"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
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

	titleFace *text.GoTextFace
	txtFace   *text.GoTextFace

	room roomLayout
	p    player

	debug bool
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
		g.room.walls,
	)
	return nil
}

func fillRect(screen *ebiten.Image, r rect, c color.Color) {
	vector.FillRect(screen, float32(r.x), float32(r.y), float32(r.w), float32(r.h), c, true)
}

func drawLabel(screen *ebiten.Image, e entity, face *text.GoTextFace) {
	op := &text.DrawOptions{}
	op.GeoM.Translate(e.r.x+e.r.w/2, e.r.y-face.Size)
	op.PrimaryAlign = text.AlignCenter
	text.Draw(screen, e.id, face, op)
}

func (g *game) Draw(screen *ebiten.Image) {
	screen.Fill(color.RGBA{20, 20, 50, 255})
	for _, r := range g.room.walls {
		fillRect(screen, r, color.RGBA{255, 255, 255, 255})
	}
	for _, e := range g.room.doors {
		fillRect(screen, e.r, color.RGBA{150, 75, 0, 255})
	}
	for _, e := range g.room.players {
		fillRect(screen, e.r, color.RGBA{0, 0, 255, 255})
		drawLabel(screen, e, g.txtFace)
	}
	for _, e := range g.room.items {
		fillRect(screen, e.r, color.RGBA{0, 255, 0, 255})
		drawLabel(screen, e, g.txtFace)
	}
	for _, e := range g.room.npcs {
		fillRect(screen, e.r, color.RGBA{255, 255, 0, 255})
		drawLabel(screen, e, g.txtFace)
	}
	fillRect(screen, g.p.r, color.RGBA{255, 0, 0, 255})

	op := &text.DrawOptions{}
	op.PrimaryAlign = text.AlignCenter
	op.GeoM.Translate(screenWidth/2, 0)
	text.Draw(screen, g.room.name, g.titleFace, op)

	op.GeoM.Translate(0, g.titleFace.Size+10)
	text.Draw(screen, g.room.description, g.txtFace, op)

	if len(g.room.extraExits) > 0 {
		op := &text.DrawOptions{}
		op.LineSpacing = g.txtFace.Size
		op.SecondaryAlign = text.AlignEnd
		op.GeoM.Translate(0, screenHeight)
		exits := []string{"Additional exits:"}
		for _, extra := range g.room.extraExits {
			exits = append(exits, "    -"+string(extra.dir)+": "+extra.to)
		}
		text.Draw(screen, strings.Join(exits, "\n"), g.txtFace, op)
	}

	if g.debug {
		op := &text.DrawOptions{}
		op.LineSpacing = g.txtFace.Size
		text.Draw(screen, fmt.Sprintf("TPS: %.0f\nFPS: %.0f\naddr: %s\nx, y: %.2f, %.2f\nCurrent room: %s",
			ebiten.ActualTPS(), ebiten.ActualFPS(), g.addr, g.p.r.x, g.p.r.y, g.room.id), g.txtFace, op)
	}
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

	g := &game{
		addr:      addr,
		debug:     debug,
		txtFace:   &text.GoTextFace{Source: txtSrc, Size: 18},
		titleFace: &text.GoTextFace{Source: titleSrc, Size: 32},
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
					"up1":           "loc.cluster1",
					"u2p1":          "loc.cluster1",
					"up71":          "loc.cluster1",
					"u7p1":          "loc.cluster1",
				},
			},
			Players: []string{"tester", "fake"},
			Items:   []string{"item.coffee", "item.usb_key"},
			NPCs:    []string{"npc.security_guard"},
		})}
	if err := ebiten.RunGame(g); err != nil {
		return fmt.Errorf("gui: run game: %w", err)
	}
	return nil
}
