package server

import (
	"errors"
	"fmt"
	"os"

	"github.com/samarkarian/TheAnswerProtocol/internal/direction"
	"github.com/samarkarian/TheAnswerProtocol/internal/protocol"
)

func notifyRoomChange(gameServer *GameServer, player *Player, previousRoom string) error {

	for _, activeUser := range gameServer.Registry.getPlayersInRoom(player.currentRoom) {
		if player.name != activeUser.name {
			payload := fmt.Sprintf("ENTER %s", player.name)
			response, err := protocol.FormatEvent("ROOM", "PRESENCE", payload)
			if err != nil {
				return err
			}
			_, err = fmt.Fprint(activeUser.conn, response)
			if err != nil {
				fmt.Fprintln(os.Stderr, err)
			}
		}
	}

	for _, activeUser := range gameServer.Registry.getPlayersInRoom(previousRoom) {
		if player.name != activeUser.name {
			payload := fmt.Sprintf("LEAVE %s", player.name)
			response, err := protocol.FormatEvent("ROOM", "PRESENCE", payload)
			if err != nil {
				return err
			}
			_, err = fmt.Fprint(activeUser.conn, response)
			if err != nil {
				fmt.Fprintln(os.Stderr, err)
			}
		}
	}

	return nil
}

func Move(gameServer *GameServer, command protocol.Command, player *Player) (string, string, error) {

	gameServer.Registry.mu.Lock()
	defer gameServer.Registry.mu.Unlock()

	activeRoom := player.currentRoom

	dataRoom, ok := gameServer.Game.Room(activeRoom)
	if !ok {
		return "", activeRoom, errors.New("room not found")
	}

	if command.Args == "" {
		return protocol.FormatErr(protocol.ErrBadRequest), activeRoom, nil
	}

	dir, ok := direction.Parse(command.Args)
	if !ok {
		return protocol.FormatErr(protocol.ErrNoExit), activeRoom, nil
	}

	nextRoom, ok := dataRoom.Exits[dir]
	if !ok {
		return protocol.FormatErr(protocol.ErrNoExit), activeRoom, nil
	}

	s := fmt.Sprintf("room=%s", nextRoom)
	response, err := protocol.FormatOK(s)
	if err != nil {
		return "", activeRoom, err
	}

	player.currentRoom = nextRoom

	return response, activeRoom, nil

}
