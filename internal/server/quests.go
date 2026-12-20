package server

import (
	"fmt"
	"os"

	"github.com/samarkarian/TheAnswerProtocol/internal/protocol"
)

func quests(gameServer *GameServer, player *Player, cmdArgs string) string {

	if !protocol.ParseNoArgs(cmdArgs) {
		return protocol.FormatErr(protocol.ErrBadRequest)
	}

	progressQuest := []*protocol.QuestProgress{}

	for _, quest := range gameServer.Game.Quests {
		val, ok := player.quests[quest.ID]
		if !ok {
			continue
		}
		if val.status == protocol.FieldActive {
			progress := fmt.Sprintf("%d/%d", val.count, quest.Count)
			progressStruct := &protocol.QuestProgress{
				QuestID:  quest.ID,
				Status:   val.status,
				Progress: progress,
			}
			progressQuest = append(progressQuest, progressStruct)
		} else {
			progressStruct := &protocol.QuestProgress{
				QuestID: quest.ID,
				Status:  val.status,
			}
			progressQuest = append(progressQuest, progressStruct)
		}
	}

	response, err := protocol.FormatOKJSON(progressQuest)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return protocol.FormatErr(protocol.ErrSendFailed)
	}

	return response
}
