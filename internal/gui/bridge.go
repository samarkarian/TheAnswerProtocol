package gui

import (
	"context"
	"time"

	"github.com/samarkarian/TheAnswerProtocol/internal/client"
	"github.com/samarkarian/TheAnswerProtocol/internal/direction"
	"github.com/samarkarian/TheAnswerProtocol/internal/protocol"
)

type lookResult struct {
	look protocol.LookResponse
	err  error
}

type eventMsg struct{ msg protocol.Message }

type disconnected struct{ err error }

type bridge struct {
	c     *client.Client
	inbox chan any
}

const commandTimeout = 2 * time.Second

func (b *bridge) enterRoom(dir direction.Direction) {
	go func() {
		if dir != "" {
			ctx, cancel := context.WithTimeout(context.Background(), commandTimeout)
			defer cancel()
			if _, err := b.c.Move(ctx, dir); err != nil {
				b.inbox <- lookResult{err: err}
				return
			}
		}
		ctx, cancel := context.WithTimeout(context.Background(), commandTimeout)
		defer cancel()
		look, err := b.c.Look(ctx)
		b.inbox <- lookResult{look, err}
	}()
}

func (b *bridge) listen() {
	go func() {
		for e := range b.c.Events() {
			b.inbox <- eventMsg{e}
		}
		b.inbox <- disconnected{b.c.Err()}
	}()
}
