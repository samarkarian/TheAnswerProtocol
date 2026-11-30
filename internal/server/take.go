package server

import (
	"fmt"
	"os"
	"slices"
	"strings"

	"github.com/samarkarian/TheAnswerProtocol/internal/protocol"
)

func removeItem(items []string, target string) []string {
    return slices.DeleteFunc(items, func(item string) bool {
        return item == target
    })
}

func take(gameServer *GameServer, item string, player *Player) {

	gameServer.Registry.mu.Lock()
	defer gameServer.Registry.mu.Unlock()

	item = fmt.Sprintf("%s.%s", protocol.FieldItems, strings.ToLower(item))
	dataItem, ok := gameServer.Game.Item(item)
	if !ok {
		_, err := fmt.Fprint(player.conn, protocol.FormatErr(protocol.ErrItemNotFound))
		if err != nil {
			fmt.Fprint(os.Stderr, err)
		}
		return
	}

	dataRoom, ok := gameServer.Game.Room(player.currentRoom)
	if !ok {
		fmt.Fprint(os.Stderr, ErrRoomNotFound)
		return
	}

	if !slices.Contains(dataRoom.Items, dataItem.ID) {
		if _, err := fmt.Fprint(player.conn, protocol.FormatErr(protocol.ErrItemNotFound)); err != nil {
			fmt.Fprint(os.Stderr, err)
		}
		return
	}

	dataRoom.Items = removeItem(dataRoom.Items, dataItem.ID)
    // dataItem.Obtainable = false
    player.inventory = append(player.inventory, dataItem.ID)

    response, err := protocol.FormatOK(fmt.Sprintf("%s=%s", protocol.FieldTaken, dataItem.ID))
    if err != nil {
        fmt.Fprint(os.Stderr, err)
        return
    }

	_, err = fmt.Fprint(player.conn, response)
	if err != nil {
		fmt.Fprint(os.Stderr, err)
	}
}