package server

import (
	"fmt"
	"os"
	"slices"

	"github.com/samarkarian/TheAnswerProtocol/internal/protocol"
)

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

func drop(gameServer *GameServer, item string, player *Player) string {

	gameServer.Registry.mu.Lock()
	defer gameServer.Registry.mu.Unlock()

	dataItem, ok := checkItemAvailable(gameServer, item)
	if !ok {
		return protocol.FormatErr(protocol.ErrItemNotFound)
	}

	if !checkItemInventory(dataItem.ID, player) {
		return protocol.FormatErr(protocol.ErrItemNotInInventory)
	}

	dataRoom, ok := gameServer.Game.Room(player.currentRoom)
	if !ok {
		fmt.Fprintln(os.Stderr, ErrRoomNotFound)
		return protocol.FormatErr(protocol.ErrSendFailed)
	}

	dataRoom.Items = append(dataRoom.Items, dataItem.ID)
	player.inventory = removeEntity(player.inventory, dataItem.ID)

	response, err := protocol.FormatOK(fmt.Sprintf("%s=%s", protocol.FieldDropped, dataItem.ID))
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return protocol.FormatErr(protocol.ErrSendFailed)
	}

	return response
}
