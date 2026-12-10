package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/samarkarian/TheAnswerProtocol/internal/cli"
	"github.com/samarkarian/TheAnswerProtocol/internal/client"
)

func run() int {
	addr := flag.String("addr", "localhost:4243", "server address")
	flag.Parse()
	c, err := client.Dial(*addr)
	if err != nil {
		fmt.Fprintln(os.Stderr, "tap:", err)
		return 1
	}
	defer func() { _ = c.Close() }()
	ctx := context.Background()
	ctx, cancel := signal.NotifyContext(ctx, syscall.SIGINT, syscall.SIGTERM)
	defer cancel()
	err = cli.Run(ctx, c, os.Stdin, os.Stdout)
	if err != nil {
		fmt.Fprintln(os.Stderr, "tap:", err)
		return 1
	}
	return 0
}

func main() {
	os.Exit(run())
}
