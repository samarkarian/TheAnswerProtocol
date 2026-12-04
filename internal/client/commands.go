package client

import (
	"context"
	"errors"
	"strings"

	"github.com/samarkarian/TheAnswerProtocol/internal/protocol"
)

// ErrUnexpectedServerResponse is returned when the server response is not what the command expected
var ErrUnexpectedServerResponse = errors.New("client: unexpected server response")

// Connect sends the CONNECT commands and handle the server response
func (c *Client) Connect(ctx context.Context, name string) error {
	if _, err := c.Send(ctx, protocol.CmdConnect, name); err != nil {
		return err
	}
	c.mu.Lock()
	c.name = strings.ToLower(name)
	c.mu.Unlock()
	return nil
}
