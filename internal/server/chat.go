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
			return
		}
		return
	}

	okMsg := fmt.Sprintf("%s\n", protocol.KindOK)
	playerMsg := fmt.Sprintf("%s %s", player.name, message)
	response, err := protocol.FormatEvent(scope, protocol.CmdChat, playerMsg)
	if err != nil {
		if _, err := fmt.Fprint(player.conn, protocol.FormatErr(protocol.ErrBadRequest)); err != nil {
			fmt.Fprintln(os.Stderr, err)
			return
		}
		fmt.Fprintln(os.Stderr, err)
		return
	}

	var targetPlayers []*Player

	switch scope {
	case protocol.ScopeGlobal:
		targetPlayers = getPlayers(registry)
	case protocol.ScopeRoom:
		targetPlayers = registry.getPlayersInRoom(player.currentRoom)
	case protocol.ScopeGroup:
		if player.inGroup {
			registry.groupMu.Lock()
			targetPlayers = removePlayer(player.groupPlayer.members, player)
			registry.groupMu.Unlock()
			if len(targetPlayers) == 0 {
				response := protocol.FormatErr(protocol.ErrOnlyGroupMember)
				if _, err := fmt.Fprint(player.conn, response); err != nil {
					fmt.Fprintln(os.Stderr, err)
					return
				}
				return
			}
		} else {
			response := protocol.FormatErr(protocol.ErrNotInGroup)
			if _, err := fmt.Fprint(player.conn, response); err != nil {
				fmt.Fprintln(os.Stderr, err)
				return
			}
			return
		}
	}

	if _, err := fmt.Fprint(player.conn, okMsg); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return
	}
	for _, targetPlayer := range targetPlayers {
		if _, err := fmt.Fprint(targetPlayer.conn, response); err != nil {
			fmt.Fprintln(os.Stderr, err)
		}
	}
}
