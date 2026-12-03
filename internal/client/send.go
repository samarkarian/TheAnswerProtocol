package client

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/samarkarian/TheAnswerProtocol/internal/protocol"
)

// ErrSendFailed is returned when a command cannot be written to the server.
var ErrSendFailed = errors.New("client: send failed")

// sendTimeout is how long writing a command to the server may take.
const sendTimeout = 5 * time.Second

// ServerError is an ERR response from the server.
type ServerError struct {
	Code    int
	Message string
}

// Error returns the code and message of the server ERR response.
func (e *ServerError) Error() string {
	return fmt.Sprintf("client: server error %d %s", e.Code, e.Message)
}

// enqueue writes cmd to the server and adds reply to the queue, in one locked step.
func (c *Client) enqueue(cmd string, reply chan result) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.closed {
		return ErrClosed
	}
	if err := c.conn.SetWriteDeadline(time.Now().Add(sendTimeout)); err != nil {
		return fmt.Errorf("%w: %w", ErrSendFailed, err)
	}
	if _, err := fmt.Fprint(c.conn, cmd); err != nil {
		return fmt.Errorf("%w: %w", ErrSendFailed, err)
	}
	c.pending = append(c.pending, reply)
	return nil
}

// Send sends a command and waits for its response, or for ctx to be done.
// An ERR response is returned as a *ServerError.
func (c *Client) Send(ctx context.Context, name, args string) (protocol.Message, error) {
	if err := ctx.Err(); err != nil {
		return protocol.Message{}, err
	}

	cmd, err := protocol.FormatCommand(name, args)
	if err != nil {
		return protocol.Message{}, err
	}
	reply := make(chan result, 1)

	if err := c.enqueue(cmd, reply); err != nil {
		if errors.Is(err, ErrSendFailed) {
			_ = c.conn.Close() // read goroutine will call shutdown
		}
		return protocol.Message{}, err
	}

	select {
	case res := <-reply:
		if res.err != nil {
			return protocol.Message{}, res.err
		}
		if res.msg.Kind == protocol.KindErr {
			return protocol.Message{}, &ServerError{Code: res.msg.Code, Message: res.msg.ErrMsg}
		}
		return res.msg, nil
	case <-ctx.Done():
		return protocol.Message{}, ctx.Err()
	}
}
