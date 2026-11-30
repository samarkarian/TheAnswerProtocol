package server

import (
	"fmt"
	"os"

	"github.com/samarkarian/TheAnswerProtocol/internal/protocol"
)

func leaveRoom(player *Player, registry *Registry) {

	previousRoom := player.currentRoom
	registry.mu.Lock()
	player.currentRoom = ""
	registry.mu.Unlock()
	err := notifyRoomChange(registry, player, previousRoom)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
	}
}

func quit(player *Player) {

	response, err := protocol.FormatOK(protocol.MsgBye)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		if _, err := fmt.Fprint(player.conn, protocol.FormatErr(protocol.ErrSendFailed)); err != nil {
			fmt.Fprintln(os.Stderr, err)
		}
		return
	}
	if _, err := fmt.Fprint(player.conn, response); err != nil {
		fmt.Fprintln(os.Stderr, err)
	}
}
