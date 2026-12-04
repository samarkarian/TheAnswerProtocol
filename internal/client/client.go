package client

import (
	"bufio"
	"errors"
	"fmt"
	"net"
	"sync"
	"sync/atomic"
	"time"

	"github.com/samarkarian/TheAnswerProtocol/internal/protocol"
)

var (
	// ErrClosed is returned by commands sent or waiting when the connection ends.
	ErrClosed = errors.New("client: connection closed")
	// ErrBadGreeting is returned by New if the greeting is invalid.
	ErrBadGreeting = errors.New("client: unexpected greeting")
	// ErrServerClosed is returned by Err when the server closed the connection without QUIT.
	ErrServerClosed = errors.New("client: server closed")
)

const (
	eventBuffer     = 64
	greetingTimeout = 5 * time.Second // delay before timeout when waiting for the greeting
	connectTimeout  = 5 * time.Second
)

// result is what a command receives: the server response, or why there is none.
type result struct {
	msg protocol.Message
	err error
}

// Client is a connection to a TAP server, safe for use by several goroutines.
type Client struct {
	conn    net.Conn
	scanner *bufio.Scanner

	closing atomic.Bool // set by Quit and Close: the end of the connection is expected

	mu      sync.Mutex
	pending []chan result // one per command sent, in order
	closed  bool
	err     error  // why the connection ended, nil after a normal QUIT
	name    string // set by Connect

	events chan protocol.Message // closed by the read goroutine when it ends
	done   chan struct{}         // closed when the read goroutine has ended
}

// New reads the greeting on conn and starts reading the server's lines.
// On error, conn is closed.
func New(conn net.Conn) (*Client, error) {
	server := bufio.NewScanner(conn)

	if err := conn.SetReadDeadline(time.Now().Add(greetingTimeout)); err != nil {
		_ = conn.Close()
		return nil, fmt.Errorf("client: %w", err)
	}
	if !server.Scan() {
		_ = conn.Close()
		if server.Err() == nil {
			return nil, ErrClosed
		}
		return nil, fmt.Errorf("%w: %w", ErrClosed, server.Err())
	}
	greeting, err := protocol.ParseLine(server.Text())
	if err != nil || greeting.Kind != protocol.KindOK || protocol.ParseKV(greeting.Data)["proto"] != "1" {
		_ = conn.Close()
		return nil, fmt.Errorf("%w: %q", ErrBadGreeting, server.Text())
	}
	if err := conn.SetReadDeadline(time.Time{}); err != nil {
		_ = conn.Close()
		return nil, fmt.Errorf("client: %w", err)
	}

	c := &Client{
		conn:    conn,
		scanner: server,
		events:  make(chan protocol.Message, eventBuffer),
		done:    make(chan struct{}),
	}

	go c.readLoop()
	return c, nil
}

// Dial connects to the TAP server at addr, such as "localhost:4243".
func Dial(addr string) (*Client, error) {
	conn, err := net.DialTimeout("tcp", addr, connectTimeout)
	if err != nil {
		return nil, fmt.Errorf("client: %w", err)
	}
	return New(conn)
}

// Name returns the name accepted by the server, or "" before Connect succeeds.
func (c *Client) Name() string {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.name
}

// Events returns the events sent by the server. It must be read continuously,
// from its own goroutine: while it is full, responses are not delivered either.
// It is closed when the connection ends.
func (c *Client) Events() <-chan protocol.Message {
	return c.events
}

// Done returns a channel that is closed when the connection has ended.
// Err then reports why.
func (c *Client) Done() <-chan struct{} {
	return c.done
}

// Err returns why the connection ended, or nil if it is still open, ended with QUIT or after a Close.
func (c *Client) Err() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.err
}

// Close closes the connection. It is safe to call several times.
func (c *Client) Close() error {
	c.closing.Store(true)

	if err := c.conn.Close(); err != nil && !errors.Is(err, net.ErrClosed) {
		return fmt.Errorf("client: %w", err)
	}
	return nil
}
