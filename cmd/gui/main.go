package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/samarkarian/TheAnswerProtocol/internal/gui"
)

func run() int {
	addr := flag.String("addr", "localhost:4243", "server address")
	debug := flag.Bool("debug", false, "enable debug mode")
	flag.Parse()
	if err := gui.Run(*addr, *debug); err != nil {
		fmt.Fprintln(os.Stderr, "tap:", err)
		return 1
	}
	return 0
}

func main() {
	os.Exit(run())
}
