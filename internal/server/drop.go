package server

import (
	"fmt"
	"os"
	"slices"
	"strings"

	"github.com/samarkarian/TheAnswerProtocol/internal/protocol"
)

func dropItems(gameServer *GameServer, player *Player) {

	gameServer.Registry.mu.Lock()
	defer gameServer.Registry.mu.Unlock()

	dataRoom, ok := gameServer.Game.Room(player.currentRoom)
	if !ok {
		fmt.Fprint(os.Stderr, ErrRoomNotFound)
		return
	}

	for _, item := range player.inventory {
		dataRoom.Items = append(dataRoom.Items, item)
	}

}

func drop(gameServer *GameServer, item string, player *Player) {

	gameServer.Registry.mu.Lock()
	defer gameServer.Registry.mu.Unlock()

	item = fmt.Sprintf("%s.%s", protocol.FieldItems, strings.ToLower(item))
	dataItem, ok := gameServer.Game.Item(item)
	if !ok {
		if _, err := fmt.Fprint(player.conn, protocol.FormatErr(protocol.ErrItemNotFound)); err != nil {
			fmt.Fprint(os.Stderr, err)
		}
		return
	}

	if !slices.Contains(player.inventory, dataItem.ID) {
		if _, err := fmt.Fprint(player.conn, protocol.FormatErr(protocol.ErrItemNotInInventory)); err != nil {
			fmt.Fprint(os.Stderr, err)
		}
		return
	}

	dataRoom, ok := gameServer.Game.Room(player.currentRoom)
	if !ok {
		fmt.Fprint(os.Stderr, ErrRoomNotFound)
		return
	}

	dataRoom.Items = append(dataRoom.Items, dataItem.ID)
    // dataItem.Obtainable = true
    player.inventory = removeItem(player.inventory, dataItem.ID)

	response, err := protocol.FormatOK(
        fmt.Sprintf("%s=%s", protocol.FieldDropped, dataItem.ID),
    )
    if err != nil {
        fmt.Fprint(os.Stderr, err)
        return
    }

	if _, err := fmt.Fprint(player.conn, response); err != nil {
		fmt.Fprint(os.Stderr, err)
	}

}