package server

import (
	"fmt"
	"os"

	"github.com/samarkarian/TheAnswerProtocol/internal/protocol"
)

func LeaveRoom(player *Player, gameServer *GameServer) {

	previousRoom := player.currentRoom
	gameServer.Registry.mu.Lock()
	player.currentRoom = ""
	gameServer.Registry.mu.Unlock()
	err := notifyRoomChange(gameServer, player, previousRoom)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
	}
}

func Quit(player *Player) {

	response, err := protocol.FormatOK("bye")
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
