package client

import (
	"fmt"

	"github.com/samarkarian/TheAnswerProtocol/internal/protocol"
)

// readLoop dispatches every line from the server until the connection ends.
func (c *Client) readLoop() {
	defer close(c.done)
	defer close(c.events)

	for c.scanner.Scan() {
		result := result{}
		result.msg, result.err = protocol.ParseLine(c.scanner.Text())
		if result.err != nil {
			continue
		}
		switch result.msg.Kind {
		case protocol.KindEvent:
			c.events <- result.msg
		case protocol.KindOK, protocol.KindErr:
			c.deliver(result)
		}
	}
	c.shutdown(c.scanner.Err())
}

// deliver gives res to the oldest command waiting for a response.
func (c *Client) deliver(res result) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if len(c.pending) == 0 {
		return
	}
	c.pending[0] <- res
	c.pending = c.pending[1:]
}

// shutdown marks the client closed and fails every command still waiting.
func (c *Client) shutdown(err error) {
	c.mu.Lock()
	c.closed = true
	c.err = err
	waiting := c.pending
	c.pending = nil
	c.mu.Unlock()

	for _, reply := range waiting {
		if err != nil {
			reply <- result{err: fmt.Errorf("%w: %w", ErrClosed, err)}
		} else {
			reply <- result{err: ErrClosed}
		}
	}
}
