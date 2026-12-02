package client

import (
	"bufio"
	"errors"
	"fmt"
	"net"
	"sync"
	"time"

	"github.com/samarkarian/TheAnswerProtocol/internal/protocol"
)

var (
	ErrClosed      = errors.New("client: connection closed")
	ErrBadGreeting = errors.New("client: unexpected greeting")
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

	mu       sync.Mutex
	pending  []chan result // one per command sent, in order
	closed   bool
	quitting bool  // QUIT sent: end of the connection expected
	err      error // why the connection ended, nil after a normal QUIT

	events chan protocol.Message // closed by the read goroutine when it ends
	done   chan struct{}         // closed when the read goroutine has ended
}

// New reads the greeting on conn and starts reading the server's lines.
// On error, conn is closed.
func New(conn net.Conn) (*Client, error) {
	server := bufio.NewScanner(conn)

	conn.SetReadDeadline(time.Now().Add(5 * time.Second))
	if !server.Scan() {
		conn.Close()
		return nil, ErrClosed
	}
	greeting, err := protocol.ParseLine(server.Text())
	if err != nil || greeting.Kind != protocol.KindOK || protocol.ParseKV(greeting.Data)["proto"] != "1" {
		conn.Close()
		return nil, fmt.Errorf("%w: %q", ErrBadGreeting, server.Text())
	}
	conn.SetReadDeadline(time.Time{})

	c := Client{
		conn:    conn,
		scanner: server,
		events:  make(chan protocol.Message, 64),
	}

	go c.readLoop()
	return &c, nil
}

// Dial connects to the TAP server at addr, such as "localhost:4243".
func Dial(addr string) (*Client, error) {
	conn, err := net.DialTimeout("tcp", addr, 15*time.Second)
	if err != nil {
		return nil, fmt.Errorf("client: %w", err)
	}
	return New(conn)
}
