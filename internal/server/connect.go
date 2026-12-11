package server

import (
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/samarkarian/TheAnswerProtocol/internal/protocol"
)

var (
	ErrPlayerAlreadyConnected = errors.New("player already connected")
	ErrInvalidUsername        = errors.New("invalid username")
)

func validateConnect(player *Player, commandArgs string) error {

	if player.name != protocol.FieldEmpty {
		return ErrPlayerAlreadyConnected
	}

	if err := protocol.ValidateUsername(commandArgs); err != nil {
		return ErrInvalidUsername
	}

	return nil
}

func registerPlayer(player *Player, commandArgs string, gameServer *GameServer) error {

	name := strings.ToLower(commandArgs)
	if err := gameServer.Registry.add(name, player); err != nil {
		return err
	}

	return nil
}

func initializePlayer(player *Player, gameServer *GameServer) {

	gameServer.Registry.mu.Lock()
	player.currentRoom = gameServer.Game.Spawn
	player.hp = gameServer.Game.Player.HP
	player.attack = gameServer.Game.Player.Attack
	player.defense = gameServer.Game.Player.Defense
	gameServer.Registry.mu.Unlock()

}

func sendConnectResponse(player *Player) error {

	response, err := protocol.FormatOK(protocol.MsgConnected)
	if err != nil {
		return err
	}

	if _, err := fmt.Fprint(player.conn, response); err != nil {
		return err
	}

	return nil
}

func notifyPlayerConnected(player *Player, gameServer *GameServer) error {

	if err := notifyRoomChange(gameServer.Registry, player, protocol.FieldEmpty); err != nil {
		return err
	}

	if err := statsPlayers(gameServer.Registry); err != nil {
		return err
	}

	return nil
}

func sendConnectError(player *Player, err error) bool {

	errorCode := protocol.ErrBadRequest

	if errors.Is(err, ErrNameAlreadyUsed) {
		errorCode = protocol.ErrNameInUse
	}

	if _, err := fmt.Fprint(player.conn,
		protocol.FormatErr(errorCode)); err != nil {
		return true
	}

	return false
}

func connect(player *Player, commandArgs string, gameServer *GameServer) bool {

	if err := validateConnect(player, commandArgs); err != nil {
		return sendConnectError(player, err)
	}

	if err := registerPlayer(player, commandArgs, gameServer); err != nil {
		return sendConnectError(player, err)
	}

	initializePlayer(player, gameServer)

	if err := sendConnectResponse(player); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return true
	}

	if err := notifyPlayerConnected(player, gameServer); err != nil {
		fmt.Fprintln(os.Stderr, err)
	}

	return false
}
