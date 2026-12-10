package cli

import (
	"context"
	"strings"

	"github.com/samarkarian/TheAnswerProtocol/internal/direction"
	"github.com/samarkarian/TheAnswerProtocol/internal/protocol"
)

// sendCommand sends the command and reports whether the session must stop.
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
		scope, text, _ := strings.Cut(msg, " ")
		if err := s.c.Chat(ctx, scope, text); err != nil {
			s.display("%s\n", err)
		}
	case protocol.CmdConnect:
		if err := s.c.Connect(ctx, msg); err != nil {
			s.display("%s\n", err)
			break
		}
		s.display("Welcome to the server %s!\n", s.c.Name())
	case protocol.CmdLook:
		look, err := s.c.Look(ctx)
		if err != nil {
			s.display("%s\n", err)
			break
		}
		s.display("> Room name: %s\n", look.Room.Name)
		s.display("> Room description: %s\n", look.Room.Description)
		s.display("> Player(s) in the room: %s\n", strings.Join(look.Players, ", "))
		if len(look.NPCs) > 0 {
			s.display("> NPC(s) in the room: %s\n", strings.Join(look.NPCs, ", "))
		}
		if len(look.Items) > 0 {
			s.display("> Item(s) in the room: %s\n", strings.Join(look.Items, ", "))
		}
	case protocol.CmdMove:
		dir, ok := direction.Parse(msg)
		if !ok {
			s.display("invalid direction: %q\n", msg)
			break
		}
		roomID, err := s.c.Move(ctx, dir)
		if err != nil {
			s.display("%s\n", err)
			break
		}
		s.display("You've entered %s.\n", roomID)
	case protocol.CmdTalk:
		dialogue, err := s.c.Talk(ctx, msg)
		if err != nil {
			s.display("%s\n", err)
			break
		}
		s.display("%s: %s\n", msg, dialogue)
	case protocol.CmdWho:
		players, err := s.c.Who(ctx)
		if err != nil {
			s.display("%s\n", err)
			break
		}
		s.display("%d player(s) online.\n", players)
	case protocol.CmdTake:
		itemID, err := s.c.Take(ctx, msg)
		if err != nil {
			s.display("%s\n", err)
			break
		}
		s.display("+1 %s\n", itemID)
	case protocol.CmdDrop:
		itemID, err := s.c.Drop(ctx, msg)
		if err != nil {
			s.display("%s\n", err)
			break
		}
		s.display("-1 %s\n", itemID)
	case protocol.CmdInventory:
		inventory, err := s.c.Inventory(ctx)
		if err != nil {
			s.display("%s\n", err)
			break
		}
		if len(inventory) > 0 {
			s.display("Inventory: %s\n", strings.Join(inventory, ", "))
		} else {
			s.display("Inventory is empty.\n")
		}
	case protocol.CmdStatus:
		playerStatus, err := s.c.Status(ctx)
		if err != nil {
			s.display("%s\n", err)
			break
		}
		s.display("%d/%dhp, status: %s\n", playerStatus.HP, playerStatus.MaxHP, playerStatus.Status)
	case protocol.CmdQuest:
		questOffer, err := s.c.Quest(ctx, msg)
		if err != nil {
			s.display("%s\n", err)
			break
		}
		s.display("Quest ID: %s\n", questOffer.QuestID)
		s.display("Quest description: %s\n", questOffer.Description)
		s.display("Quest reward: %s\n", questOffer.Reward)
		s.display("Quest status: %s\n", questOffer.Status)
	case protocol.CmdQuests:
		progression, err := s.c.Quests(ctx)
		if err != nil {
			s.display("%s\n", err)
			break
		}
		s.display("Quests:\n")
		for _, questProgression := range progression {
			s.display("Quest ID: %s\n", questProgression.QuestID)
			s.display("Quest progress: %s\n", questProgression.Progress)
			s.display("Quest status: %s\n", questProgression.Status)
		}
	case protocol.CmdAttack:
		attack, err := s.c.Attack(ctx, msg)
		if err != nil {
			s.display("%s\n", err)
			break
		}
		s.display("Attack on %s:\n", msg)
		s.display("You dealt %d damage\n", attack.Damage)
		s.display("npc: %d / you: %dhp\n", attack.TargetHP, attack.AttackerHP)
		s.display("status: %s\n", attack.Status)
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
			groupID, err := s.c.GroupCreate(ctx)
			if err != nil {
				s.display("%s\n", err)
				break
			}
			s.display("You've created a group (id: %s)\n", groupID)
		case protocol.GroupInvite:
			if err := s.c.GroupInvite(ctx, name); err != nil {
				s.display("%s\n", err)
				break
			}
			s.display("Invitation sent.\n")
		case protocol.GroupJoin:
			groupID, err := s.c.GroupJoin(ctx, name)
			if err != nil {
				s.display("%s\n", err)
				break
			}
			s.display("You've joined a group (id: %s)\n", groupID)
		case protocol.GroupLeave:
			if err := s.c.GroupLeave(ctx); err != nil {
				s.display("%s\n", err)
				break
			}
			s.display("You've left the group.\n")
		}
	default:
		resp, err := s.c.Send(ctx, keyword, msg)
		if err != nil {
			s.display("%s\n", err)
			return false
		}
		s.display("%s\n", resp.Data)
	}
	return false
}
