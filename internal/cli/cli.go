// Package cli implements the interactive command-line client.
package cli

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"sync"
	"time"

	"github.com/samarkarian/TheAnswerProtocol/internal/client"
	"github.com/samarkarian/TheAnswerProtocol/internal/protocol"
)

const (
	quitTimeout    = 5 * time.Second // how long to wait for the server to answer QUIT
	commandTimeout = 5 * time.Second // timeout for all commands
)

type session struct {
	mu  sync.Mutex
	out io.Writer
	c   *client.Client
}

func (s *session) display(format string, a ...any) {
	s.mu.Lock()
	defer s.mu.Unlock()
	_, _ = fmt.Fprintf(s.out, format, a...)
}

func (s *session) quit() {
	ctx, cancel := context.WithTimeout(context.Background(), quitTimeout)
	defer cancel()

	if err := s.c.Quit(ctx); err != nil {
		s.display("quit error: %s, exiting\n", err)
	}
}

// Run runs an interactive session on c. It reads one command per line from
// in, sends it to the server and writes the results, errors and server events
// to out.
//
// Command keywords are case-insensitive and empty lines are ignored. Unknown
// commands are sent as is and the raw response is printed. Each command must
// be answered within commandTimeout.
//
// Run returns when the user types QUIT, when in reaches end of file, when ctx
// is cancelled, or when the connection ends. In the first three cases it sends
// QUIT first and returns nil; otherwise it returns c.Err().
//
// in is read from a separate goroutine that may stay blocked after Run
// returns. c may still be open when Run returns (for example if QUIT failed):
// the caller must close it.
func Run(ctx context.Context, c *client.Client, in io.Reader, out io.Writer) error {
	lines := make(chan string)
	s := session{
		out: out,
		c:   c,
	}
	go func() {
		scanner := bufio.NewScanner(in)
		for scanner.Scan() {
			lines <- scanner.Text()
		}
		if err := scanner.Err(); err != nil {
			s.display("client: %s\n", err)
		}
		close(lines)
	}()

	go func() {
		for evt := range c.Events() {
			switch evt.Type {
			case protocol.PresenceEvent:
				action, name, err := protocol.ParsePresence(evt.Payload)
				if err != nil {
					s.display("%s\n", err)
					break
				}
				switch action {
				case protocol.PresenceEnter:
					s.display("%s entered the room\n", name)
				case protocol.PresenceLeave:
					s.display("%s left the room\n", name)
				}
			case "CHAT":
				name, message, err := protocol.ParseChat(evt.Payload)
				if err != nil {
					s.display("%s\n", err)
					break
				}
				s.display("[%s] %s: %s\n", evt.Category, name, message)
			default:
				if evt.Type != "" {
					s.display("%s %s %s\n", evt.Category, evt.Type, evt.Payload)
				} else {
					s.display("%s %s\n", evt.Category, evt.Payload)
				}
			}
		}
	}()

	for {
		select {
		case line, ok := <-lines:
			if !ok {
				s.quit()
				return nil
			}
			if s.sendCommand(ctx, line) {
				return nil
			}
		case <-ctx.Done():
			s.quit()
			return nil
		case <-c.Done():
			return c.Err()
		}
	}
}
