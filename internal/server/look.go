package server

import (
	"errors"
	"slices"

	"github.com/samarkarian/TheAnswerProtocol/internal/protocol"
)

var ErrRoomNotFound = errors.New("room not found")

func look(gameServer *GameServer, commandArgs string, player *Player) (string, error) {

	ok := protocol.ParseNoArgs(commandArgs)
	if !ok {
		return protocol.FormatErr(protocol.ErrBadRequest), nil
	}

	dataRoom, ok := gameServer.Game.Room(player.currentRoom)
	if !ok {
		return protocol.FieldEmpty, ErrRoomNotFound
	}

	lookRoom := protocol.Room{
		ID:          dataRoom.ID,
		Name:        dataRoom.Name,
		Description: dataRoom.Description,
		Exits:       dataRoom.Exits,
	}

	players := []string{}
	for _, player := range gameServer.Registry.getPlayersInRoom(player.currentRoom) {
		players = append(players, player.name)
	}

	gameServer.Registry.mu.RLock()
	defer gameServer.Registry.mu.RUnlock()

	dataRoomItems := slices.Clone(dataRoom.Items)

	npcs := []string{}
	for _, npc := range dataRoom.NPCs {
		if npcIsPresent(gameServer.Registry, npc) {
			npcs = append(npcs, npc)
		}
	}
	lookResponse := protocol.LookResponse{
		Room:    lookRoom,
		Players: players,
		Items:   dataRoomItems,
		NPCs:    npcs,
	}

	response, err := protocol.FormatOKJSON(lookResponse)
	if err != nil {
		return protocol.FieldEmpty, err
	}

	return response, nil
}
