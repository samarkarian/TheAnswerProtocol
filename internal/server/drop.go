package server

import (
	"errors"
	"fmt"
	"os"
	"slices"

	"github.com/samarkarian/TheAnswerProtocol/internal/protocol"
	"github.com/samarkarian/TheAnswerProtocol/internal/world"
)

var ErrQuestNotFound = errors.New("quest not found")

func fetch(gameServer *GameServer, player *Player, itemID string, quest *world.Quest, progress *activeQuest) (string, bool) {

	_, ok := npcInRoom(gameServer, quest.Giver, player)
	if !ok {
		return protocol.FormatErr(protocol.ErrNPCNotFound), false
	}

	player.inventory = removeEntity(player.inventory, itemID)
	progress.count += 1
	if progress.count == quest.Count {
		progress.status = protocol.FieldCompleted
		player.inventory = append(player.inventory, quest.Reward)
		return questEvent(quest.ID), true
	}

	return protocol.FieldEmpty, false
}

func deliver(gameServer *GameServer, player *Player, itemID string, quest *world.Quest, progress *activeQuest) (string, bool) {

	_, ok := npcInRoom(gameServer, quest.To, player)
	if !ok {
		return protocol.FormatErr(protocol.ErrNPCNotFound), false
	}

	player.inventory = removeEntity(player.inventory, itemID)
	progress.count += 1
	if progress.count == quest.Count {
		progress.status = protocol.FieldCompleted
		player.inventory = append(player.inventory, quest.Reward)
		return questEvent(quest.ID), true
	}

	return protocol.FieldEmpty, false
}

func questDropItem(gameServer *GameServer, player *Player, itemID string) (string, bool) {

	var response string

	for key, val := range player.quests {
		quest, ok := gameServer.Game.Quest(key)
		if !ok {
			fmt.Fprintln(os.Stderr, ErrQuestNotFound)
			continue
		}
		if quest.Target == itemID && val.status == protocol.FieldActive {
			if quest.Type == world.QuestFetch {
				response, ok = fetch(gameServer, player, itemID, quest, val)
				if ok {
					return response, true
				}
			}
			if quest.Type == world.QuestDeliver {
				response, ok = deliver(gameServer, player, itemID, quest, val)
				if ok {
					return response, true
				}
			}
		}
	}

	return protocol.FieldEmpty, false
}

func dropItems(gameServer *GameServer, player *Player) {

	gameServer.Registry.mu.Lock()
	defer gameServer.Registry.mu.Unlock()

	dataRoom, ok := gameServer.Game.Room(player.currentRoom)
	if !ok {
		fmt.Fprintln(os.Stderr, ErrRoomNotFound)
		return
	}

	dataRoom.Items = append(dataRoom.Items, player.inventory...)

}

func checkItemInventory(itemID string, player *Player) bool {

	return slices.Contains(player.inventory, itemID)
}

func drop(gameServer *GameServer, item string, player *Player) (string, string) {

	gameServer.Registry.mu.Lock()
	defer gameServer.Registry.mu.Unlock()

	dataItem, ok := checkItemAvailable(gameServer, item)
	if !ok {
		return protocol.FormatErr(protocol.ErrItemNotFound), protocol.FieldEmpty
	}

	if !checkItemInventory(dataItem.ID, player) {
		return protocol.FormatErr(protocol.ErrItemNotInInventory), protocol.FieldEmpty
	}

	dataRoom, ok := gameServer.Game.Room(player.currentRoom)
	if !ok {
		fmt.Fprintln(os.Stderr, ErrRoomNotFound)
		return protocol.FormatErr(protocol.ErrSendFailed), protocol.FieldEmpty
	}

	congratsResponse, ok := questDropItem(gameServer, player, dataItem.ID)
	if !ok {
		congratsResponse = protocol.FieldEmpty
	}

	dataRoom.Items = append(dataRoom.Items, dataItem.ID)
	player.inventory = removeEntity(player.inventory, dataItem.ID)

	response, err := protocol.FormatOK(fmt.Sprintf("%s=%s", protocol.FieldDropped, dataItem.ID))
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return protocol.FormatErr(protocol.ErrSendFailed), protocol.FieldEmpty
	}

	return response, congratsResponse
}
