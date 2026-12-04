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

// Look sends the LOOK command and handle the server response
func (c *Client) Look(ctx context.Context) (protocol.LookResponse, error) {
	msg, err := c.Send(ctx, protocol.CmdLook, "")
	lookResponse := protocol.LookResponse{}
	if err != nil {
		return lookResponse, err
	}

	if err := json.Unmarshal([]byte(msg.Data), &lookResponse); err != nil {
		return lookResponse, fmt.Errorf("%w: %w", ErrUnexpectedServerResponse, err)
	}

	return lookResponse, nil
}
