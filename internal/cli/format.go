package cli

import (
	"maps"
	"slices"
	"strings"

	"github.com/samarkarian/TheAnswerProtocol/internal/protocol"
)

func formatLook(look protocol.LookResponse) []string {
	var lines []string
	lines = append(lines, "> Room name: "+look.Room.Name)
	lines = append(lines, "> Room description: "+look.Room.Description)
	if len(look.Players) > 0 {
		lines = append(lines, "> Player(s) in the room: "+strings.Join(look.Players, ", "))
	}
	if len(look.NPCs) > 0 {
		lines = append(lines, "> NPC(s) in the room: "+strings.Join(look.NPCs, ", "))
	}
	if len(look.Items) > 0 {
		lines = append(lines, "> Item(s) in the room: "+strings.Join(look.Items, ", "))
	}
	lines = append(lines, "Exits:")
	for _, d := range slices.Sorted(maps.Keys(look.Room.Exits)) {
		lines = append(lines, string(d)+"->"+look.Room.Exits[d])
	}
	return lines
}

func formatRaw(evt protocol.Message) string {
	if evt.Type != "" {
		return evt.Category + " " + evt.Type + " " + evt.Payload
	}
	return evt.Category + " " + evt.Payload
}

func formatEvent(evt protocol.Message) string {
	switch evt.Type {
	case protocol.PresenceEvent:
		action, name, err := protocol.ParsePresence(evt.Payload)
		if err != nil {
			return formatRaw(evt)
		}
		switch action {
		case protocol.PresenceEnter:
			return name + " entered the room"
		case protocol.PresenceLeave:
			return name + " left the room"
		default:
			return formatRaw(evt)
		}
	case protocol.TypeChat:
		name, message, err := protocol.ParseChat(evt.Payload)
		if err != nil {
			return formatRaw(evt)
		}
		return "[" + evt.Category + "] " + name + ": " + message
	default:
		return formatRaw(evt)
	}
}

func formatQuests(quests []protocol.QuestProgress) []string {
	var lines []string
	if len(quests) == 0 {
		return []string{"No quests in progress."}
	}
	lines = append(lines, "Quests:")
	for _, quest := range quests {
		lines = append(lines, "Quest ID: "+quest.QuestID)
		if quest.Progress != "" {
			lines = append(lines, "Quest progress: "+quest.Progress)
		}
		lines = append(lines, "Quest status: "+quest.Status)
	}
	return lines
}
