package server

import (
	"errors"
	"slices"

	"github.com/samarkarian/TheAnswerProtocol/internal/protocol"
)

var ErrRoomNotFound = errors.New("room not found")

func look(gameServer *GameServer, currentRoom string, commandArgs string) (string, error) {

	ok := protocol.ParseNoArgs(commandArgs)
	if !ok {
		return protocol.FormatErr(protocol.ErrBadRequest), nil
	}

	dataRoom, ok := gameServer.Game.Room(currentRoom)
	if !ok {
		return "", ErrRoomNotFound
	}

	lookRoom := protocol.Room{
		ID:          dataRoom.ID,
		Name:        dataRoom.Name,
		Description: dataRoom.Description,
		Exits:       dataRoom.Exits,
	}

	players := []string{}
	for _, player := range gameServer.Registry.getPlayersInRoom(currentRoom) {
		players = append(players, player.name)
	}

	gameServer.Registry.mu.RLock()
	dataRoomItems := slices.Clone(dataRoom.Items)

	lookResponse := protocol.LookResponse{
		Room:    lookRoom,
		Players: players,
		Items:   dataRoomItems,
		NPCs:    dataRoom.NPCs,
	}

	gameServer.Registry.mu.RUnlock()

	response, err := protocol.FormatOKJSON(lookResponse)
	if err != nil {
		return "", err
	}

	return response, nil
}
