package server

import (
	"fmt"
	"os"

	"github.com/samarkarian/TheAnswerProtocol/internal/protocol"
)

func status(player *Player, gameServer *GameServer) string {

	currentState := ""
	if player.target != "" {
		currentState = "combat"
	} else {
		currentState = "healthy"
	}

	playerStatus := protocol.PlayerStatus{
		HP:     player.hp,
		MaxHP:  gameServer.Game.Player.HP,
		Status: currentState,
	}

	response, err := protocol.FormatOKJSON(playerStatus)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return protocol.FormatErr(protocol.ErrSendFailed)
	}

	return response
}
