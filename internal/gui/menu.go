package gui

import (
	"context"
	"errors"
	"fmt"
	"image/color"
	"net"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/samarkarian/TheAnswerProtocol/internal/client"
	"github.com/samarkarian/TheAnswerProtocol/internal/protocol"
)

type connectResult struct {
	c   *client.Client
	err error
}

const connectTimeout = 5 * time.Second

type menuScreen struct {
	addr       string
	debug      bool
	fonts      fonts
	fields     []textField
	connectBtn rect

	pending chan connectResult

	focus         int // index of the focused field, -1 if none
	displayCursor bool
	errIndex      int // index of the field that caused the error
	err           string
}

func newMenuScreen(addr string, f fonts, debug bool) *menuScreen {
	return &menuScreen{
		addr:  addr,
		debug: debug,
		fonts: f,
		fields: []textField{
			{
				label:  "Server address",
				r:      rect{screenWidth/2 - 100, screenHeight/2 - 12, 200, 24},
				value:  []rune(addr),
				maxLen: 64,
			},
			{
				label:  "Username",
				r:      rect{screenWidth/2 - 100, screenHeight/2 + 60 - 12, 200, 24},
				maxLen: 24,
			},
		},
		connectBtn: rect{screenWidth/2 - 300/2, screenHeight/2 + 140, 300, 80},
	}
}

const (
	errGeneral    = -1
	fieldAddr     = 0
	fieldUsername = 1
)

func (m *menuScreen) updateFocus() {
	clicked := inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft)
	tab := inpututil.IsKeyJustPressed(ebiten.KeyTab)
	if clicked {
		m.focus = -1
		x, y := ebiten.CursorPositionF()
		for i := range m.fields {
			if m.fields[i].r.contains(x, y) {
				m.focus = i
				break
			}
		}
	} else if tab {
		m.focus = (m.focus + 1) % len(m.fields)
	}
}

func (m *menuScreen) updateTyping(field *textField) {
	runes := ebiten.AppendInputChars(nil)
	if len(runes) > 0 {
		field.insert(runes)
	}
	pressed := inpututil.KeyPressDuration(ebiten.KeyBackspace)
	if pressed == 1 || (pressed >= 30 && pressed%3 == 0) {
		field.backspace()
	}
	m.displayCursor = ebiten.Tick()%60 > 30
}

func (m *menuScreen) submit() (screen, error) {
	if m.pending != nil {
		return m, nil
	}
	_, _, err := net.SplitHostPort(string(m.fields[fieldAddr].value))
	if err != nil {
		m.err = err.Error()
		m.errIndex = fieldAddr
		return m, nil
	}

	err = protocol.ValidateUsername(string(m.fields[fieldUsername].value))
	if err != nil {
		m.err = err.Error()
		m.errIndex = fieldUsername
		return m, nil
	}

	addr := string(m.fields[fieldAddr].value)
	name := string(m.fields[fieldUsername].value)
	ch := make(chan connectResult, 1)
	m.pending = ch
	m.err = ""
	go func() {
		c, err := client.Dial(addr)
		if err != nil {
			ch <- connectResult{c, err}
			return
		}
		ctx, cancel := context.WithTimeout(context.Background(), connectTimeout)
		defer cancel()
		err = c.Connect(ctx, name)
		if err != nil {
			_ = c.Close()
			c = nil
		}
		ch <- connectResult{c, err}
	}()
	return m, nil
}

func (m *menuScreen) update() (screen, error) {
	select {
	case res := <-m.pending:
		if res.err != nil {
			var se *client.ServerError
			m.errIndex = errGeneral
			if errors.As(res.err, &se) {
				m.err = se.Message
			} else {
				m.err = res.err.Error()
			}
		} else {
			return newPlayScreen(res.c, m.fonts, m.debug), nil
		}
		m.pending = nil
	default:
	}

	m.updateFocus()
	if m.focus >= 0 {
		m.updateTyping(&m.fields[m.focus])
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
		if m.focus >= 0 {
			m.focus = -1
			return m, nil
		}
		return m, ebiten.Termination
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyEnter) || inpututil.IsKeyJustPressed(ebiten.KeyNumpadEnter) {
		return m.submit()
	}
	if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
		x, y := ebiten.CursorPositionF()
		if m.connectBtn.contains(x, y) {
			return m.submit()
		}
	}
	return m, nil
}

func (m *menuScreen) draw(dst *ebiten.Image) {
	for i, field := range m.fields {
		op := &text.DrawOptions{}
		op.LineSpacing = m.fonts.txtFace.Size
		op.SecondaryAlign = text.AlignEnd
		op.GeoM.Translate(field.r.x, field.r.y)
		if i == m.errIndex && m.err != "" {
			text.Draw(dst, field.label+": ", m.fonts.txtFace, op)
			op.ColorScale.ScaleWithColor(color.RGBA{255, 0, 0, 255})
			w, _ := text.Measure(field.label+": ", m.fonts.txtFace, 0)
			op.GeoM.Translate(w, 0)
			text.Draw(dst, m.err, m.fonts.txtFace, op)
		} else {
			text.Draw(dst, field.label, m.fonts.txtFace, op)
		}

		if i == m.focus {
			outline := rect{field.r.x - 2, field.r.y - 2, field.r.w + 4, field.r.h + 4}
			fillRect(dst, outline, color.RGBA{255, 255, 255, 255})
		}
		fillRect(dst, field.r, color.RGBA{30, 30, 30, 255})
		op = &text.DrawOptions{}
		op.LineSpacing = m.fonts.txtFace.Size
		textY := field.r.y + field.r.h/2 - m.fonts.txtFace.Size/2
		op.GeoM.Translate(field.r.x, textY)
		text.Draw(dst, string(field.value), m.fonts.txtFace, op)
		if i == m.focus && m.displayCursor {
			w, _ := text.Measure(string(field.value), m.fonts.txtFace, 0)
			fillRect(dst, rect{field.r.x + w, textY, 2, m.fonts.txtFace.Size}, color.RGBA{255, 255, 255, 255})
		}
	}
	if m.errIndex == errGeneral && m.err != "" {
		op := &text.DrawOptions{}
		op.ColorScale.ScaleWithColor(color.RGBA{255, 0, 0, 255})
		op.SecondaryAlign = text.AlignEnd
		op.GeoM.Translate(m.connectBtn.x, m.connectBtn.y)
		text.Draw(dst, m.err, m.fonts.txtFace, op)
	}
	connectTxt := "CONNECT"
	if m.pending != nil {
		connectTxt = "CONNECTING"
	}
	drawButton(dst, connectTxt, m.connectBtn, m.fonts.titleFace, color.RGBA{20, 20, 20, 255}, color.RGBA{255, 255, 255, 255})
	op := &text.DrawOptions{}
	op.PrimaryAlign = text.AlignCenter
	op.GeoM.Translate(screenWidth/2, 20)
	text.Draw(dst, "Main Menu", m.fonts.titleFace, op)
	if m.debug {
		op := &text.DrawOptions{}
		op.LineSpacing = m.fonts.txtFace.Size
		text.Draw(dst, fmt.Sprintf("TPS: %.0f\nFPS: %.0f\naddr: %s",
			ebiten.ActualTPS(), ebiten.ActualFPS(), m.addr), m.fonts.txtFace, op)
	}
}
