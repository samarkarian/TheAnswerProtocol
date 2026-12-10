package cli

import (
	"bufio"
	"context"
	"fmt"
	"io"

	"github.com/samarkarian/TheAnswerProtocol/internal/client"
)

type CLI struct {
	out io.Writer
	in  io.Reader
}

func (cli *CLI) display(format string, a ...any) {
	_, _ = fmt.Fprintf(cli.out, format, a...)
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
				_ = c.Quit(ctx)
				return nil
			}
			if quit := sendCommand(ctx, c, &cli, line); quit {
				return nil
			}
		case <-ctx.Done():
			_ = c.Quit(context.Background())
			return nil
		case <-c.Done():
			return c.Err()
		}
	}
}
