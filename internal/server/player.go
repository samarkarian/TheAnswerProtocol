package server

import (
	"fmt"
	"net"
	"os"

	"github.com/samarkarian/TheAnswerProtocol/internal/protocol"
)

type Player struct {
	conn        net.Conn
	name        string
	currentRoom string
}

func newPlayer(conn net.Conn) *Player {
	return &Player{
		conn: conn,
	}
}

func getAllPlayers(registry *Registry) []*Player {

	var allPlayers []*Player

	for _, p := range registry.players {
		allPlayers = append(allPlayers, p)
	}

	return allPlayers
}

func statsPlayers(registry *Registry) error {

	s := fmt.Sprintf("%s=%d", protocol.FieldPlayers, len(registry.players))
	response, err := protocol.FormatEvent(protocol.ScopeStats, "", s)
	if err != nil {
		return err
	}

	allPlayers := getAllPlayers(registry)
	for _, player := range allPlayers {
		_, err = fmt.Fprint(player.conn, response)
		if err != nil {
			fmt.Fprint(os.Stderr, err)
		}
	}

	return nil
}
