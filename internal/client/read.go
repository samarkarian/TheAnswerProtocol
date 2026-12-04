package client

import (
	"fmt"
	"strings"

	"github.com/samarkarian/TheAnswerProtocol/internal/protocol"
)

// readLoop dispatches every line from the server until the connection ends.
func (c *Client) readLoop() {
	defer close(c.done)
	defer close(c.events)

	for c.scanner.Scan() {
		res := result{}
		line := c.scanner.Text()

		// an empty line is not a message (RFC: message = 1*char LF): skip it
		if line == "" {
			continue
		}
		start, _, _ := strings.Cut(line, " ")
		res.msg, res.err = protocol.ParseLine(line)

		if start == string(protocol.KindEvent) {
			if res.err == nil {
				c.events <- res.msg
			}
			continue
		}
		c.deliver(res)
	}

	err := c.scanner.Err()
	switch {
	case c.closing.Load():
		c.shutdown(nil)
	case err == nil: // if EOF sent by server
		c.shutdown(ErrServerClosed)
	default:
		c.shutdown(err)
	}
	_ = c.conn.Close()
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
	if c.closed {
		c.mu.Unlock()
		return
	}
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
