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

	room roomLayout
	p    player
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

func (g *game) Draw(screen *ebiten.Image) {
	screen.Fill(color.RGBA{20, 20, 50, 255})
	for _, r := range g.room.walls {
		vector.FillRect(screen, float32(r.x), float32(r.y), float32(r.w), float32(r.h), color.RGBA{255, 255, 255, 255}, true)
	}
	for _, e := range g.room.doors {
		vector.FillRect(screen, float32(e.r.x), float32(e.r.y), float32(e.r.w), float32(e.r.h), color.RGBA{150, 75, 0, 255}, true)
	}
	for _, e := range g.room.players {
		vector.FillRect(screen, float32(e.r.x), float32(e.r.y), float32(e.r.w), float32(e.r.h), color.RGBA{0, 0, 255, 255}, true)
	}
	for _, e := range g.room.items {
		vector.FillRect(screen, float32(e.r.x), float32(e.r.y), float32(e.r.w), float32(e.r.h), color.RGBA{0, 255, 0, 255}, true)
	}
	for _, e := range g.room.npcs {
		vector.FillRect(screen, float32(e.r.x), float32(e.r.y), float32(e.r.w), float32(e.r.h), color.RGBA{255, 255, 0, 255}, true)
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
