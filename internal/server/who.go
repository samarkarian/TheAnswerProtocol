package server

import (
	"fmt"
	"os"

	"github.com/samarkarian/TheAnswerProtocol/internal/protocol"
)

func who(registry *Registry, player *Player) error {

	s := fmt.Sprintf("%s=%d", protocol.FieldPlayers, len(registry.players))
	response, err := protocol.FormatOK(s)
	if err != nil {
		return err
	}

	_, err = fmt.Fprint(player.conn, response)
	if err != nil {
		fmt.Fprint(os.Stderr, err)
	}

	return nil
}
