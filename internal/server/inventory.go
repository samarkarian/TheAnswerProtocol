package server

import (
	"fmt"
	"os"

	"github.com/samarkarian/TheAnswerProtocol/internal/protocol"
)

const maxItems = 2

func inventoryPlayer(player *Player) string {

	response, err := protocol.FormatOKJSON(player.inventory)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return protocol.FormatErr(protocol.ErrSendFailed)
	}

	return response
}
