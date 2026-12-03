package server

import (
	"fmt"
	"os"

	"github.com/samarkarian/TheAnswerProtocol/internal/protocol"
)

func who(registry *Registry, commandArgs string) string {

	if !protocol.ParseNoArgs(commandArgs) {
		return protocol.FormatErr(protocol.ErrBadRequest)
	}

	registry.mu.RLock()
	nbPlayers := len(registry.players)
	registry.mu.RUnlock()

	s := fmt.Sprintf("%s=%d", protocol.FieldPlayers, nbPlayers)
	response, err := protocol.FormatOK(s)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return protocol.FormatErr(protocol.ErrSendFailed)
	}

	return response
}
