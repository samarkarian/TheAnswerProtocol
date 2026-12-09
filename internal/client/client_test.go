package client

import (
	"bufio"
	"context"
	"errors"
	"io"
	"net"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/samarkarian/TheAnswerProtocol/internal/protocol"
)

// testTimeout bounds every wait in the tests, so that a bug fails a test
// instead of hanging it.
const testTimeout = 2 * time.Second

const greeting = "OK hello proto=1\n"

// fakeServer is the server side of a net.Pipe. Its methods must be called
// from the test goroutine. net.Pipe has no buffer: every write blocks until
// the other side reads it, so the server must read each command the client sends.
type fakeServer struct {
	t      *testing.T
	conn   net.Conn
	reader *bufio.Reader
}

// pipe returns a fake server and the client side of the connection, unused.
func pipe(t *testing.T) (*fakeServer, net.Conn) {
	t.Helper()
	server, conn := net.Pipe()
	t.Cleanup(func() {
		_ = server.Close()
		_ = conn.Close()
	})
	if err := server.SetDeadline(time.Now().Add(testTimeout)); err != nil {
		t.Fatalf("set server deadline: %v", err)
	}
	return &fakeServer{t: t, conn: server, reader: bufio.NewReader(server)}, conn
}

// connect returns a client that has read the greeting of a fake server.
func connect(t *testing.T) (*fakeServer, *Client) {
	t.Helper()
	srv, conn := pipe(t)
	// New reads the greeting, so it must be written from another goroutine.
	// A failed write makes New fail, which is checked below.
	go func() { _, _ = io.WriteString(srv.conn, greeting) }()

	c, err := New(conn)
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}
	t.Cleanup(func() { _ = c.Close() })
	return srv, c
}

// readLine returns the next command sent by the client, without its "\n".
func (s *fakeServer) readLine() string {
	s.t.Helper()
	line, err := s.reader.ReadString('\n')
	if err != nil {
		s.t.Fatalf("server: read command: %v", err)
	}
	return strings.TrimSuffix(line, "\n")
}

// expect reads the next command and fails the test if it is not want.
func (s *fakeServer) expect(want string) {
	s.t.Helper()
	if got := s.readLine(); got != want {
		s.t.Fatalf("server received %q, want %q", got, want)
	}
}

// send writes raw to the client in a single write.
func (s *fakeServer) send(raw string) {
	s.t.Helper()
	if _, err := io.WriteString(s.conn, raw); err != nil {
		s.t.Fatalf("server: write %q: %v", raw, err)
	}
}

// reply is the result of a Send run by sendAsync.
type reply struct {
	msg protocol.Message
	err error
}

// sendAsync runs c.Send in its own goroutine, since Send blocks until the
// response arrives and the fake server runs in the test goroutine.
func sendAsync(ctx context.Context, c *Client, name, args string) <-chan reply {
	ch := make(chan reply, 1)
	go func() {
		msg, err := c.Send(ctx, name, args)
		ch <- reply{msg: msg, err: err}
	}()
	return ch
}

// wait returns the next value received on ch, or fails the test after testTimeout.
func wait[T any](t *testing.T, ch <-chan T, what string) T {
	t.Helper()
	select {
	case v := <-ch:
		return v
	case <-time.After(testTimeout):
		t.Fatalf("timed out waiting for %s", what)
		var zero T
		return zero
	}
}

// wantOK fails the test unless r is an OK response carrying data.
func wantOK(t *testing.T, r reply, data string) {
	t.Helper()
	if r.err != nil {
		t.Fatalf("Send() error = %v, want OK %q", r.err, data)
	}
	if r.msg.Kind != protocol.KindOK || r.msg.Data != data {
		t.Fatalf("Send() = %+v, want OK %q", r.msg, data)
	}
}

// nextEvent returns the next event, or fails the test if Events is closed.
func nextEvent(t *testing.T, c *Client) protocol.Message {
	t.Helper()
	select {
	case ev, ok := <-c.Events():
		if !ok {
			t.Fatal("Events() closed, want an event")
		}
		return ev
	case <-time.After(testTimeout):
		t.Fatal("timed out waiting for an event")
		return protocol.Message{}
	}
}

// noEvent fails the test if an event is waiting on Events.
func noEvent(t *testing.T, c *Client) {
	t.Helper()
	select {
	case ev, ok := <-c.Events():
		if ok {
			t.Fatalf("unexpected event %+v", ev)
		}
	default:
	}
}

// wantEnded fails the test unless the connection has ended with Err() == want
// (checked with errors.Is), Done and Events being closed.
func wantEnded(t *testing.T, c *Client, want error) {
	t.Helper()
	wait(t, c.Done(), "Done()")
	if _, ok := <-c.Events(); ok {
		t.Error("Events() still open after Done()")
	}
	// errors.Is(err, nil) reports whether err is nil.
	if err := c.Err(); !errors.Is(err, want) {
		t.Errorf("Err() = %v, want %v", err, want)
	}
}

func TestNewGreeting(t *testing.T) {
	tests := []struct {
		name     string
		greeting string
		wantErr  error
	}{
		{"valid", "OK hello proto=1\n", nil},
		{"CRLF", "OK hello proto=1\r\n", nil},
		{"proto among other pairs", "OK hello motd=hi proto=1\n", nil},
		{"wrong version", "OK hello proto=2\n", ErrBadGreeting},
		{"no version", "OK hello\n", ErrBadGreeting},
		{"ERR", "ERR 500 BUSY\n", ErrBadGreeting},
		{"event", "EVT GLOBAL CHAT bob hi\n", ErrBadGreeting},
		{"not a message", "hello proto=1\n", ErrBadGreeting},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			srv, conn := pipe(t)
			go func() { _, _ = io.WriteString(srv.conn, tt.greeting) }()

			c, err := New(conn)
			if tt.wantErr == nil {
				if err != nil {
					t.Fatalf("New() error = %v, want nil", err)
				}
				_ = c.Close()
				return
			}
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("New() error = %v, want %v", err, tt.wantErr)
			}
			if c != nil {
				t.Errorf("New() client = %p, want nil on error", c)
			}
			// New must close conn when it fails.
			if _, err := conn.Write([]byte("x")); !errors.Is(err, io.ErrClosedPipe) {
				t.Errorf("conn.Write() after failed New error = %v, want %v", err, io.ErrClosedPipe)
			}
		})
	}
}

// This test uses real TCP: on a net.Pipe whose other side is closed,
// SetReadDeadline already fails, which never happens on a TCP connection.
func TestNewServerClosesBeforeGreeting(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = ln.Close() })
	go func() {
		if conn, err := ln.Accept(); err == nil {
			_ = conn.Close()
		}
	}()

	conn, err := net.DialTimeout("tcp", ln.Addr().String(), testTimeout)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = conn.Close() })

	if _, err := New(conn); !errors.Is(err, ErrClosed) {
		t.Fatalf("New() error = %v, want %v", err, ErrClosed)
	}
}

func TestNewGreetingTimeout(t *testing.T) {
	if testing.Short() {
		t.Skip("waits for greetingTimeout")
	}
	t.Parallel()
	_, conn := pipe(t)
	if err := conn.SetDeadline(time.Time{}); err != nil {
		t.Fatal(err)
	}

	start := time.Now()
	_, err := New(conn)
	if !errors.Is(err, os.ErrDeadlineExceeded) {
		t.Fatalf("New() error = %v, want %v", err, os.ErrDeadlineExceeded)
	}
	if elapsed := time.Since(start); elapsed > greetingTimeout+time.Second {
		t.Errorf("New() returned after %v, want about %v", elapsed, greetingTimeout)
	}
}

// The greeting and the next line arrive in one write: the line after the
// greeting must not be lost, so the read goroutine must reuse New's scanner.
func TestNewKeepsLinesAfterGreeting(t *testing.T) {
	srv, conn := pipe(t)
	go func() { _, _ = io.WriteString(srv.conn, greeting+"EVT GLOBAL CHAT bob hi\n") }()

	c, err := New(conn)
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}
	t.Cleanup(func() { _ = c.Close() })

	ev := nextEvent(t, c)
	if ev.Category != protocol.ScopeGlobal || ev.Type != "CHAT" || ev.Payload != "bob hi" {
		t.Errorf("event = %+v, want GLOBAL CHAT \"bob hi\"", ev)
	}
}

func TestClose(t *testing.T) {
	_, c := connect(t)

	if err := c.Close(); err != nil {
		t.Fatalf("Close() error = %v", err)
	}
	wantEnded(t, c, nil)
	if err := c.Close(); err != nil {
		t.Errorf("second Close() error = %v, want nil", err)
	}
}
