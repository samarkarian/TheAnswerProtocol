package server

import (
	"github.com/samarkarian/TheAnswerProtocol/internal/protocol"
)

func use(item string, player *Player, gameServer *GameServer) string {

	ok := protocol.ParseNoArgs(item)
	if ok {
		return protocol.FormatErr(protocol.ErrBadRequest)
	}

	dataItem, ok := checkItemAvailable(gameServer, item)
	if !ok {
		return protocol.FormatErr(protocol.ErrItemNotFound)
	}

	if !checkItemInventory(dataItem.ID, player) {
		return protocol.FormatErr(protocol.ErrItemNotInInventory)
	}

	if !dataItem.Consumable {
		return protocol.FormatErr(protocol.ErrItemNotConsumable)
	}

	playerHP := player.hp + dataItem.Heal
	if playerHP > gameServer.Game.Player.MaxHP {
		player.hp = gameServer.Game.Player.MaxHP
	} else {
		player.hp += dataItem.Heal
	}
	player.attack += dataItem.Attack
	player.defense += dataItem.Defense

	player.inventory = removeEntity(player.inventory, dataItem.ID)

	return status(player, gameServer)
}
