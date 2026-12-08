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
RLoop:
	for {
		if c.Err() != nil {
			fmt.Println("closed -> ", c.Err())
			return
		}
		line, _, err := sendScanner.ReadLine()
		if err != nil {
			fmt.Println("sender err: ", err)
			continue
		}
		keyword, msg, _ := strings.Cut(string(line), " ")
		switch keyword {
		case protocol.CmdChat:
			scope, msg, _ := strings.Cut(string(msg), " ")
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
		case protocol.CmdTalk:
			if _, err := c.Talk(context.TODO(), msg); err != nil {
				fmt.Println(err)
			}
		case protocol.CmdWho:
			if _, err := c.Who(context.TODO()); err != nil {
				fmt.Println(err)
			}
		case protocol.CmdTake:
			if _, err := c.Take(context.TODO(), msg); err != nil {
				fmt.Println(err)
			}
		case protocol.CmdDrop:
			if _, err := c.Drop(context.TODO(), msg); err != nil {
				fmt.Println(err)
			}
		case protocol.CmdInventory:
			if _, err := c.Inventory(context.TODO()); err != nil {
				fmt.Println(err)
			}
		case protocol.CmdStatus:
			if _, err := c.Status(context.TODO()); err != nil {
				fmt.Println(err)
			}
		case protocol.CmdQuest:
			if _, err := c.Quest(context.TODO(), msg); err != nil {
				fmt.Println(err)
			}
		case protocol.CmdQuests:
			if _, err := c.Quests(context.TODO()); err != nil {
				fmt.Println(err)
			}
		case protocol.CmdAttack:
			if _, err := c.Attack(context.TODO(), msg); err != nil {
				fmt.Println(err)
			}
		case protocol.CmdQuit:
			if err := c.Quit(context.TODO()); err != nil {
				fmt.Println(err)
			} else {
				fmt.Println("waiting for quit...")
				<-c.Done()
				fmt.Println("quit")
				break RLoop
			}
		case protocol.CmdGroup:
			sub, name, err := protocol.ParseGroupArgs(msg)
			if err != nil {
				fmt.Println(err)
				break
			}
			switch sub {
			case protocol.GroupCreate:
				if _, err := c.GroupCreate(context.TODO()); err != nil {
					fmt.Println(err)
				}
			case protocol.GroupInvite:
				if err := c.GroupInvite(context.TODO(), name); err != nil {
					fmt.Println(err)
				}
			case protocol.GroupJoin:
				if _, err := c.GroupJoin(context.TODO(), name); err != nil {
					fmt.Println(err)
				}
			case protocol.GroupLeave:
				if err := c.GroupLeave(context.TODO()); err != nil {
					fmt.Println(err)
				}
			}
		}
	}
}
