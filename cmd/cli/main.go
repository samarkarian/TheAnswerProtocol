package main

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/samarkarian/TheAnswerProtocol/internal/client"
	"github.com/samarkarian/TheAnswerProtocol/internal/direction"
	"github.com/samarkarian/TheAnswerProtocol/internal/protocol"
)

func main() {
	c, err := client.Dial("localhost:4243")
	if err != nil {
		fmt.Printf("err: %v\n", err)
	}
	sendScanner := bufio.NewReader(os.Stdin)
	for {
		line, _, err := sendScanner.ReadLine()
		if err != nil {
			fmt.Println("sender err: ", err)
			continue
		}
		keyword, msg, _ := strings.Cut(string(line), " ")
		switch keyword {
		case protocol.CmdChat:
			scope, msg, _ := strings.Cut(string(line), " ")
			if err := c.Chat(context.TODO(), scope, msg); err != nil {
				fmt.Println(err)
			}
		case protocol.CmdConnect:
			if err := c.Connect(context.TODO(), msg); err != nil {
				fmt.Println(err)
			}
		case protocol.CmdLook:
			if _, err := c.Look(context.TODO()); err != nil {
				fmt.Println(err)
			}
		case protocol.CmdMove:
			if _, err := c.Move(context.TODO(), direction.Direction(msg)); err != nil {
				fmt.Println(err)
			}
		}
	}
}
