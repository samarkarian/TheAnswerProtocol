package cli

import (
	"context"
	"strings"
	"time"

	"github.com/samarkarian/TheAnswerProtocol/internal/client"
	"github.com/samarkarian/TheAnswerProtocol/internal/direction"
	"github.com/samarkarian/TheAnswerProtocol/internal/protocol"
)

func sendCommand(ctx context.Context, c *client.Client, cli *CLI, line string) bool {
	line = strings.TrimSpace(line)
	keyword, msg, _ := strings.Cut(line, " ")
	keyword = strings.ToUpper(keyword)
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	switch keyword {
	case protocol.CmdChat:
		scope, msg, _ := strings.Cut(string(msg), " ")
		if err := c.Chat(ctx, scope, msg); err != nil {
			cli.display("%s\n", err)
		}
	case protocol.CmdConnect:
		if err := c.Connect(ctx, msg); err != nil {
			cli.display("%s\n", err)
		}
	case protocol.CmdLook:
		if _, err := c.Look(ctx); err != nil {
			cli.display("%s\n", err)
		}
	case protocol.CmdMove:
		dir, ok := direction.Parse(msg)
		if !ok {
			cli.display("invalid direction: %q\n", msg)
			break
		}
		if _, err := c.Move(ctx, dir); err != nil {
			cli.display("%s\n", err)
		}
	case protocol.CmdTalk:
		if _, err := c.Talk(ctx, msg); err != nil {
			cli.display("%s\n", err)
		}
	case protocol.CmdWho:
		if _, err := c.Who(ctx); err != nil {
			cli.display("%s\n", err)
		}
	case protocol.CmdTake:
		if _, err := c.Take(ctx, msg); err != nil {
			cli.display("%s\n", err)
		}
	case protocol.CmdDrop:
		if _, err := c.Drop(ctx, msg); err != nil {
			cli.display("%s\n", err)
		}
	case protocol.CmdInventory:
		if _, err := c.Inventory(ctx); err != nil {
			cli.display("%s\n", err)
		}
	case protocol.CmdStatus:
		if _, err := c.Status(ctx); err != nil {
			cli.display("%s\n", err)
		}
	case protocol.CmdQuest:
		if _, err := c.Quest(ctx, msg); err != nil {
			cli.display("%s\n", err)
		}
	case protocol.CmdQuests:
		if _, err := c.Quests(ctx); err != nil {
			cli.display("%s\n", err)
		}
	case protocol.CmdAttack:
		if _, err := c.Attack(ctx, msg); err != nil {
			cli.display("%s\n", err)
		}
	case protocol.CmdQuit:
		if err := c.Quit(ctx); err != nil {
			cli.display("%s\n", err)
		} else {
			return true
		}
	case protocol.CmdGroup:
		sub, name, err := protocol.ParseGroupArgs(msg)
		if err != nil {
			cli.display("%s\n", err)
			break
		}
		switch sub {
		case protocol.GroupCreate:
			if _, err := c.GroupCreate(ctx); err != nil {
				cli.display("%s\n", err)
			}
		case protocol.GroupInvite:
			if err := c.GroupInvite(ctx, name); err != nil {
				cli.display("%s\n", err)
			}
		case protocol.GroupJoin:
			if _, err := c.GroupJoin(ctx, name); err != nil {
				cli.display("%s\n", err)
			}
		case protocol.GroupLeave:
			if err := c.GroupLeave(ctx); err != nil {
				cli.display("%s\n", err)
			}
		}
	default:
		_, err := c.Send(ctx, keyword, msg)
		if err != nil {
			cli.display("%s\n", err)
		}
	}
	return false
}
