package cli

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"sync"
	"time"

	"github.com/samarkarian/TheAnswerProtocol/internal/client"
)

const (
	quitTimeout    = 5 * time.Second // timeout before force quitting the client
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
			s.display("%s\n", evt.Payload)
		}
	}()

	for {
		select {
		case line, ok := <-lines:
			if !ok {
				s.quit()
				return nil
			}
			if quit := s.sendCommand(ctx, line); quit {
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
