package server

import (
	"fmt"
	"os"

	"github.com/samarkarian/TheAnswerProtocol/internal/protocol"
	"github.com/samarkarian/TheAnswerProtocol/internal/world"
)

func questEvent(questId string) string {

	payload := fmt.Sprintf("%s %s", protocol.QuestCompleted, questId)
	response, err := protocol.FormatEvent(protocol.ScopePlayer, protocol.CmdQuest, payload)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
	}

	return response
}

func quest(gameServer *GameServer, npcId string, player *Player) string {

	if protocol.ParseNoArgs(npcId) {
		return protocol.FormatErr(protocol.ErrBadRequest)
	}

	dataNpc, ok := npcInRoom(gameServer, npcId, player)
	if !ok {
		return protocol.FormatErr(protocol.ErrNPCNotFound)
	}

	if !dataNpc.AvailableQuest {
		return protocol.FormatErr(protocol.ErrNoQuestAvailable)
	}

	var quest *world.Quest
	for _, q := range gameServer.Game.Quests {
		if dataNpc.ID == q.Giver {
			quest, ok = gameServer.Game.Quest(q.ID)
			if !ok {
				return protocol.FormatErr(protocol.ErrNoQuestAvailable)
			}
		}
	}
	if quest == nil {
		return protocol.FormatErr(protocol.ErrNoQuestAvailable)
	}

	questPlayer, ok := player.quests[quest.ID]
	if !ok {
		activeQuestPlayer := &activeQuest{
			status: protocol.FieldActive,
			count:  0,
		}
		player.quests[quest.ID] = activeQuestPlayer
	} else if questPlayer.status == protocol.FieldCompleted {
		return protocol.FormatErr(protocol.ErrNoQuestAvailable)
	}

	questOffer := protocol.QuestOffer{
		QuestID:     quest.ID,
		Description: quest.Description,
		Reward:      quest.Reward,
		Status:      protocol.FieldActive,
	}

	response, err := protocol.FormatOKJSON(questOffer)
	if err != nil {
		return protocol.FormatErr(protocol.ErrSendFailed)
	}

	return response
}
