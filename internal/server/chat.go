package server

import (
	"fmt"
	"os"

	"github.com/samarkarian/TheAnswerProtocol/internal/protocol"
)

func chat(cmdArgs string, player *Player, registry *Registry) {

	scope, message, err := protocol.ParseChatArgs(cmdArgs)
	if err != nil {
		if _, err := fmt.Fprint(player.conn, protocol.FormatErr(protocol.ErrBadRequest)); err != nil {
			fmt.Fprintln(os.Stderr, err)
		}
		return
	}

	if _, err := fmt.Fprint(player.conn, protocol.KindOK + "\n"); err != nil {
    	fmt.Fprintln(os.Stderr, err)
	}

	playerMsg := fmt.Sprintf("%s %s", player.name, message)
	response, err := protocol.FormatEvent(scope, protocol.CmdChat, playerMsg)
	if err != nil {
		fmt.Fprint(os.Stderr, err)
	}

	var targetPlayers []*Player

	switch scope {
	case protocol.ScopeGlobal:
		targetPlayers = getPlayers(registry)
	case protocol.ScopeRoom:
		targetPlayers = registry.getPlayersInRoom(player.currentRoom)
	case protocol.ScopeGroup:
		//
		// GROUP
		//
	}

	for _, targetPlayer := range targetPlayers {
		if _, err := fmt.Fprint(targetPlayer.conn, response); err != nil {
			fmt.Fprint(os.Stderr, err)
		}
	}
}
