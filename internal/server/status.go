package server

import (
	"errors"
	"fmt"
	"os"

	"github.com/samarkarian/TheAnswerProtocol/internal/protocol"
)

var ErrNpcNotFound = errors.New("npc not found")

func status(player *Player, gameServer *GameServer) string {

	var currentState string
	if player.target != protocol.FieldEmpty {
		npc, exist := gameServer.Registry.enemies[player.target]
		if !exist {
			fmt.Fprintln(os.Stderr, ErrNpcNotFound, player.target)
		}
		gameServer.Registry.mu.RLock()
		if exist && npc.alive {
			currentState = protocol.FieldCombat
			gameServer.Registry.mu.RUnlock()
		} else {
			currentState = protocol.FieldHealthy
			gameServer.Registry.mu.RUnlock()
		}
	} else {
		currentState = protocol.FieldHealthy
	}

	playerStatus := protocol.PlayerStatus{
		HP:      player.hp,
		MaxHP:   gameServer.Game.Player.MaxHP,
		Status:  currentState,
		Attack:  player.attack,
		Defense: player.defense,
	}

	response, err := protocol.FormatOKJSON(playerStatus)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return protocol.FormatErr(protocol.ErrSendFailed)
	}

	return response
}
