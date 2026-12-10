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

type CLI struct {
	mu  sync.Mutex
	out io.Writer
	in  io.Reader
}

func (cli *CLI) display(format string, a ...any) {
	cli.mu.Lock()
	defer cli.mu.Unlock()
	_, _ = fmt.Fprintf(cli.out, format, a...)
}

func (cli *CLI) quit(c *client.Client) {
	ctx, close := context.WithTimeout(context.Background(), 2*time.Second)
	defer close()

	if err := c.Quit(ctx); err != nil {
		cli.display("quit error: %s, exiting\n", err)
	}
}

func Run(ctx context.Context, c *client.Client, in io.Reader, out io.Writer) error {
	lines := make(chan string)
	cli := CLI{
		out: out,
		in:  in,
	}
	go func() {
		scanner := bufio.NewScanner(in)
		for scanner.Scan() {
			lines <- scanner.Text()
		}
		_ = scanner.Err()
		close(lines)
	}()

	go func() {
		for evt := range c.Events() {
			cli.display("%s\n", evt.Payload)
		}
	}()

	for {
		select {
		case line, ok := <-lines:
			if !ok {
				cli.quit(c)
				return nil
			}
			if quit := sendCommand(ctx, c, &cli, line); quit {
				return nil
			}
		case <-ctx.Done():
			cli.quit(c)
			return nil
		case <-c.Done():
			return c.Err()
		}
	}
}
