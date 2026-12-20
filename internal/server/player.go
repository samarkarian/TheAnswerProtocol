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
	quests      map[string]*activeQuest
	groupPlayer *GroupPlayer
	inGroup     bool
}

type activeQuest struct {
	status string
	count  int
}

type GroupPlayer struct {
	id            string
	leader        string
	members       []*Player
	pendingInvite []*Player
}

func newPlayer(conn net.Conn) *Player {
	return &Player{
		conn:      conn,
		inventory: []string{},
		quests:    make(map[string]*activeQuest),
		inGroup:   false,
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

func getSinglePlayer(registry *Registry, guest string) *Player {

	registry.mu.RLock()
	defer registry.mu.RUnlock()

	for _, p := range registry.players {
		if p.name == guest {
			guestPlayer := p
			return guestPlayer
		}
	}

	return nil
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
