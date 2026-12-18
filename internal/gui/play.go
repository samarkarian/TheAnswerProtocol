package gui

import (
	"fmt"
	"image/color"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/samarkarian/TheAnswerProtocol/internal/client"
	"github.com/samarkarian/TheAnswerProtocol/internal/direction"
	"github.com/samarkarian/TheAnswerProtocol/internal/protocol"
)

type playScreen struct {
	c *client.Client

	p     player
	room  roomLayout
	debug bool
	fonts fonts
}

func newPlayScreen(c *client.Client, f fonts, debug bool) *playScreen {
	return &playScreen{
		c: c,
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
}

func (ps *playScreen) update() (screen, error) {
	if inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
		return ps, ebiten.Termination
	}
	ps.p.move(
		ebiten.IsKeyPressed(ebiten.KeyArrowUp) || ebiten.IsKeyPressed(ebiten.KeyW),
		ebiten.IsKeyPressed(ebiten.KeyDown) || ebiten.IsKeyPressed(ebiten.KeyS),
		ebiten.IsKeyPressed(ebiten.KeyArrowLeft) || ebiten.IsKeyPressed(ebiten.KeyA),
		ebiten.IsKeyPressed(ebiten.KeyArrowRight) || ebiten.IsKeyPressed(ebiten.KeyD),
		ps.room.walls,
	)
	return ps, nil
}

func (ps *playScreen) draw(dst *ebiten.Image) {
	dst.Fill(color.RGBA{20, 20, 50, 255})
	for _, r := range ps.room.walls {
		fillRect(dst, r, color.RGBA{255, 255, 255, 255})
	}
	for _, e := range ps.room.doors {
		fillRect(dst, e.r, color.RGBA{150, 75, 0, 255})
	}
	for _, e := range ps.room.players {
		fillRect(dst, e.r, color.RGBA{0, 0, 255, 255})
		drawLabel(dst, e, ps.fonts.txtFace)
	}
	for _, e := range ps.room.items {
		fillRect(dst, e.r, color.RGBA{0, 255, 0, 255})
		drawLabel(dst, e, ps.fonts.txtFace)
	}
	for _, e := range ps.room.npcs {
		fillRect(dst, e.r, color.RGBA{255, 255, 0, 255})
		drawLabel(dst, e, ps.fonts.txtFace)
	}
	fillRect(dst, ps.p.r, color.RGBA{255, 0, 0, 255})

	op := &text.DrawOptions{}
	op.PrimaryAlign = text.AlignCenter
	op.GeoM.Translate(screenWidth/2, 0)
	text.Draw(dst, ps.room.name, ps.fonts.titleFace, op)

	op.GeoM.Translate(0, ps.fonts.titleFace.Size+10)
	text.Draw(dst, ps.room.description, ps.fonts.txtFace, op)

	if len(ps.room.extraExits) > 0 {
		op := &text.DrawOptions{}
		op.LineSpacing = ps.fonts.txtFace.Size
		op.SecondaryAlign = text.AlignEnd
		op.GeoM.Translate(0, screenHeight)
		exits := []string{"Additional exits:"}
		for _, extra := range ps.room.extraExits {
			exits = append(exits, "    -"+string(extra.dir)+": "+extra.to)
		}
		text.Draw(dst, strings.Join(exits, "\n"), ps.fonts.txtFace, op)
	}

	if ps.debug {
		op := &text.DrawOptions{}
		op.LineSpacing = ps.fonts.txtFace.Size
		text.Draw(dst, fmt.Sprintf("TPS: %.0f\nFPS: %.0f\nx, y: %.2f, %.2f\nCurrent room: %s\nClient name: %s",
			ebiten.ActualTPS(), ebiten.ActualFPS(), ps.p.r.x, ps.p.r.y, ps.room.id, ps.c.Name()), ps.fonts.txtFace, op)
	}
}
