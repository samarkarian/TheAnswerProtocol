package gui

import (
	"errors"
	"fmt"
	"image/color"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/samarkarian/TheAnswerProtocol/internal/client"
	"github.com/samarkarian/TheAnswerProtocol/internal/direction"
)

type playScreen struct {
	net *bridge

	p     player
	room  roomLayout
	debug bool
	fonts fonts

	// direction of the door being crossed, "" when not moving
	moving direction.Direction
	logs   []string
	err    string
}

const inboxSize = 64

func newPlayScreen(c *client.Client, f fonts, debug bool) *playScreen {
	b := bridge{
		c:     c,
		inbox: make(chan any, inboxSize),
	}
	b.listen()
	b.enterRoom("")
	return &playScreen{
		net: &b,
		p: player{
			rect{
				defaultRoomTopX + defaultRoomWidth/2 - playerWidth/2,
				defaultRoomTopY + defaultRoomHeight/2 - playerHeight/2,
				playerWidth,
				playerHeight,
			},
		},
		debug: debug,
		fonts: f,
	}
}

func (ps *playScreen) apply(msg any) {
	switch m := msg.(type) {
	case lookResult:
		d := ps.moving
		ps.moving = ""
		if m.err != nil {
			if ps.room.id == "" {
				ps.err = m.err.Error()
				return
			}
			var se *client.ServerError
			if errors.As(m.err, &se) {
				ps.logs = append(ps.logs, se.Message)
			} else {
				ps.logs = append(ps.logs, m.err.Error())
			}
			x, y := d.Delta()
			ps.p.r.x -= float64(x) * playerSpeed
			ps.p.r.y -= float64(y) * playerSpeed
			return
		}
		ps.room = buildLayout(m.look)
		od, _ := d.Opposite()
		ps.p.spawnPoint(ps.room, od)
	case disconnected:
		if m.err != nil {
			ps.logs = append(ps.logs, "disconnected: "+m.err.Error())
		} else {
			ps.logs = append(ps.logs, "disconnected")
		}
	case eventMsg:
		ps.logs = append(ps.logs, m.msg.Category+" "+m.msg.Type+" "+m.msg.Payload)
	}
}

func (ps *playScreen) drainInbox() {
	for {
		select {
		case msg := <-ps.net.inbox:
			ps.apply(msg)
		default:
			return
		}
	}
}

func (ps *playScreen) update() (screen, error) {
	ps.drainInbox()
	if inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
		return ps, ebiten.Termination
	}
	if ps.room.id == "" || ps.moving != "" {
		return ps, nil
	}
	ps.p.move(
		ebiten.IsKeyPressed(ebiten.KeyArrowUp) || ebiten.IsKeyPressed(ebiten.KeyW),
		ebiten.IsKeyPressed(ebiten.KeyDown) || ebiten.IsKeyPressed(ebiten.KeyS),
		ebiten.IsKeyPressed(ebiten.KeyArrowLeft) || ebiten.IsKeyPressed(ebiten.KeyA),
		ebiten.IsKeyPressed(ebiten.KeyArrowRight) || ebiten.IsKeyPressed(ebiten.KeyD),
		ps.room.walls,
	)
	for _, door := range ps.room.doors {
		if ps.p.r.intersects(door.r) {
			ps.moving = door.dir
			ps.net.enterRoom(door.dir)
			return ps, nil
		}
	}
	return ps, nil
}

func (ps *playScreen) loadingScreen(dst *ebiten.Image) {
	val := uint8(ebiten.Tick() % 50)
	if val > 25 {
		val = 50 - val
	}
	dst.Fill(color.RGBA{
		val,
		val,
		val,
		255,
	})
	op := &text.DrawOptions{}
	op.PrimaryAlign = text.AlignCenter
	op.SecondaryAlign = text.AlignCenter
	op.GeoM.Translate(screenWidth/2, screenHeight/2)
	text.Draw(dst, "Loading room...", ps.fonts.titleFace, op)
	if ps.err != "" {
		op.GeoM.Translate(0, ps.fonts.titleFace.Size*2)
		text.Draw(dst, ps.err, ps.fonts.titleFace, op)
	}
}

func (ps *playScreen) draw(dst *ebiten.Image) {
	if ps.room.id == "" {
		ps.loadingScreen(dst)
		return
	}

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
		op.PrimaryAlign = text.AlignEnd
		op.SecondaryAlign = text.AlignEnd
		op.GeoM.Translate(screenWidth, screenHeight)
		exits := []string{"Additional exits:"}
		for _, extra := range ps.room.extraExits {
			exits = append(exits, "    -"+string(extra.dir)+": "+extra.to)
		}
		text.Draw(dst, strings.Join(exits, "\n"), ps.fonts.txtFace, op)
	}

	op = &text.DrawOptions{}
	op.LineSpacing = ps.fonts.txtFace.Size
	op.SecondaryAlign = text.AlignEnd
	op.GeoM.Translate(0, screenHeight)
	text.Draw(dst, strings.Join(ps.logs[len(ps.logs)-min(len(ps.logs), 10):], "\n"), ps.fonts.txtFace, op)

	if ps.debug {
		op := &text.DrawOptions{}
		op.LineSpacing = ps.fonts.txtFace.Size
		text.Draw(dst, fmt.Sprintf("TPS: %.0f\nFPS: %.0f\nx, y: %.2f, %.2f\nCurrent room: %s\nClient name: %s",
			ebiten.ActualTPS(), ebiten.ActualFPS(), ps.p.r.x, ps.p.r.y, ps.room.id, ps.net.c.Name()), ps.fonts.txtFace, op)
	}
}
