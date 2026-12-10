package cli

import (
	"context"
	"strings"

	"github.com/samarkarian/TheAnswerProtocol/internal/direction"
	"github.com/samarkarian/TheAnswerProtocol/internal/protocol"
)

func (s *session) sendCommand(ctx context.Context, line string) bool {
	line = strings.TrimSpace(line)
	if line == "" {
		return false
	}
	keyword, msg, _ := strings.Cut(line, " ")
	keyword = strings.ToUpper(keyword)
	ctx, cancel := context.WithTimeout(ctx, commandTimeout)
	defer cancel()
	switch keyword {
	case protocol.CmdChat:
		scope, msg, _ := strings.Cut(msg, " ")
		if err := s.c.Chat(ctx, scope, msg); err != nil {
			s.display("%s\n", err)
		}
	case protocol.CmdConnect:
		if err := s.c.Connect(ctx, msg); err != nil {
			s.display("%s\n", err)
		}
	case protocol.CmdLook:
		if _, err := s.c.Look(ctx); err != nil {
			s.display("%s\n", err)
		}
	case protocol.CmdMove:
		dir, ok := direction.Parse(msg)
		if !ok {
			s.display("invalid direction: %q\n", msg)
			break
		}
		if _, err := s.c.Move(ctx, dir); err != nil {
			s.display("%s\n", err)
		}
	case protocol.CmdTalk:
		if _, err := s.c.Talk(ctx, msg); err != nil {
			s.display("%s\n", err)
		}
	case protocol.CmdWho:
		if _, err := s.c.Who(ctx); err != nil {
			s.display("%s\n", err)
		}
	case protocol.CmdTake:
		if _, err := s.c.Take(ctx, msg); err != nil {
			s.display("%s\n", err)
		}
	case protocol.CmdDrop:
		if _, err := s.c.Drop(ctx, msg); err != nil {
			s.display("%s\n", err)
		}
	case protocol.CmdInventory:
		if _, err := s.c.Inventory(ctx); err != nil {
			s.display("%s\n", err)
		}
	case protocol.CmdStatus:
		if _, err := s.c.Status(ctx); err != nil {
			s.display("%s\n", err)
		}
	case protocol.CmdQuest:
		if _, err := s.c.Quest(ctx, msg); err != nil {
			s.display("%s\n", err)
		}
	case protocol.CmdQuests:
		if _, err := s.c.Quests(ctx); err != nil {
			s.display("%s\n", err)
		}
	case protocol.CmdAttack:
		if _, err := s.c.Attack(ctx, msg); err != nil {
			s.display("%s\n", err)
		}
	case protocol.CmdQuit:
		s.quit()
		return true
	case protocol.CmdGroup:
		sub, name, err := protocol.ParseGroupArgs(msg)
		if err != nil {
			s.display("%s\n", err)
			break
		}
		switch sub {
		case protocol.GroupCreate:
			if _, err := s.c.GroupCreate(ctx); err != nil {
				s.display("%s\n", err)
			}
		case protocol.GroupInvite:
			if err := s.c.GroupInvite(ctx, name); err != nil {
				s.display("%s\n", err)
			}
		case protocol.GroupJoin:
			if _, err := s.c.GroupJoin(ctx, name); err != nil {
				s.display("%s\n", err)
			}
		case protocol.GroupLeave:
			if err := s.c.GroupLeave(ctx); err != nil {
				s.display("%s\n", err)
			}
		}
	default:
		msg, err := s.c.Send(ctx, keyword, msg)
		if err != nil {
			s.display("%s\n", err)
			return false
		}
		s.display("%s\n", msg.Data)
	}
	return false
}
