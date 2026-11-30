package server

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/samarkarian/TheAnswerProtocol/internal/protocol"
)


func inventoryPlayer(player *Player) {

	data, err := json.Marshal(player.inventory)
	if err != nil {
		fmt.Fprint(os.Stderr, err)
	}

	response := fmt.Sprintf("%s %v\n", protocol.KindOK, string(data))
	if _, err = fmt.Fprint(player.conn, response); err != nil {
		fmt.Fprint(os.Stderr, err)
	}

}
