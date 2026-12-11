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
	inventory   []string
	hp          int
	attack      int
	defense     int
	target      string
}

func newPlayer(conn net.Conn) *Player {
	return &Player{
		conn:      conn,
		inventory: []string{},
	}
}

func getPlayers(registry *Registry) []*Player {

	registry.mu.RLock()
	defer registry.mu.RUnlock()

	var allPlayers []*Player

	for _, p := range registry.players {
		allPlayers = append(allPlayers, p)
	}

	return allPlayers
}

func statsPlayers(registry *Registry) error {

	allPlayers := getPlayers(registry)

	s := fmt.Sprintf("%s=%d", protocol.FieldPlayers, len(allPlayers))
	response, err := protocol.FormatEvent(protocol.ScopeStats, protocol.FieldEmpty, s)
	if err != nil {
		return err
	}

	for _, player := range allPlayers {
		if _, err := fmt.Fprint(player.conn, response); err != nil {
			fmt.Fprintln(os.Stderr, err)
		}
	}

	return nil
}
