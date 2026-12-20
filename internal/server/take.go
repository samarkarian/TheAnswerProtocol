package server

import (
	"fmt"
	"os"
	"slices"
	"strings"

	"github.com/samarkarian/TheAnswerProtocol/internal/protocol"
	"github.com/samarkarian/TheAnswerProtocol/internal/world"
)

func removeEntity(entity []string, target string) []string {

	result := []string{}

	for _, item := range entity {
		if item != target {
			result = append(result, item)
		}
	}

	return result
}

func checkItemAvailable(gameServer *GameServer, item string) (world.Item, bool) {

	for _, dataItem := range gameServer.Game.Items {
		if strings.EqualFold(item, dataItem.ID) ||
			strings.EqualFold(item, dataItem.Name) {
			return dataItem, true
		}
	}

	return world.Item{}, false
}

func checkItemRoom(gameServer *GameServer, itemID string, player *Player) (*world.Room, bool) {

	dataRoom, ok := gameServer.Game.Room(player.currentRoom)
	if !ok {
		fmt.Fprintln(os.Stderr, ErrRoomNotFound)
		return dataRoom, false
	}

	if !slices.Contains(dataRoom.Items, itemID) {
		return dataRoom, false
	}

	return dataRoom, true
}

func take(gameServer *GameServer, item string, player *Player) string {

	gameServer.Registry.mu.Lock()
	defer gameServer.Registry.mu.Unlock()

	dataItem, ok := checkItemAvailable(gameServer, item)
	if !ok {
		return protocol.FormatErr(protocol.ErrItemNotFound)
	}

	dataRoom, ok := checkItemRoom(gameServer, dataItem.ID, player)
	if !ok {
		return protocol.FormatErr(protocol.ErrItemNotFound)
	}

	if !dataItem.Obtainable {
		return protocol.FormatErr(protocol.ErrItemNotObtainable)
	}

	if len(player.inventory) >= maxItems {
		return protocol.FormatErr(protocol.ErrMaxItemsInInventory)
	}

	dataRoom.Items = removeEntity(dataRoom.Items, dataItem.ID)
	player.inventory = append(player.inventory, dataItem.ID)

	response, err := protocol.FormatOK(fmt.Sprintf("%s=%s", protocol.FieldTaken, dataItem.ID))
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return protocol.FormatErr(protocol.ErrSendFailed)
	}

	return response
}
