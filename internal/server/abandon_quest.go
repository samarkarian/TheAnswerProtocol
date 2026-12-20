package server

import (
	"github.com/samarkarian/TheAnswerProtocol/internal/protocol"
)

func abandonQuest(gameServer *GameServer, player *Player, questID string) string {

	if protocol.ParseNoArgs(questID) {
		return protocol.FormatErr(protocol.ErrBadRequest)
	}

	questPlayer, ok := player.quests[questID]
	if !ok || questPlayer.status == protocol.FieldCompleted {
		return protocol.FormatErr(protocol.ErrNoQuestAvailable)
	}
	delete(player.quests, questID)

	response := quests(gameServer, player, protocol.FieldEmpty)

	return response
}
