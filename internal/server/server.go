package server

import (
	"fmt"
	"net"
	"os"

	"github.com/samarkarian/TheAnswerProtocol/internal/protocol"
	"github.com/samarkarian/TheAnswerProtocol/internal/world"
)

type GameServer struct {
	Game     *world.World
	Registry *Registry
}

func loadHostileEnemies(gameServer *GameServer) {

	for _, npc := range gameServer.Game.NPCs {
		if npc.Hostile {
			hostileEnemy := newEnemy(npc.Stats.HP)
			gameServer.Registry.enemies[npc.ID] = hostileEnemy
		}
	}
}

func loadGameData() (*world.World, error) {

	game, err := world.Load("data/world.json")
	if err != nil {
		return nil, err
	}

	if err := game.Validate(); err != nil {
		return nil, err
	}

	return game, nil
}

func Start() error {

	game, err := loadGameData()
	if err != nil {
		return err
	}
	gameServer := GameServer{
		Game:     game,
		Registry: newRegistry(),
	}

	loadHostileEnemies(&gameServer)

	ln, err := net.Listen("tcp", "0.0.0.0:4243")
	if err != nil {
		return err
	}

	for {
		conn, err := ln.Accept()
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			continue
		}
		s, err := protocol.FormatOK("hello proto=1")
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			if _, err := fmt.Fprint(conn, protocol.FormatErr(protocol.ErrSendFailed)); err != nil {
				fmt.Fprintln(os.Stderr, err)
			}
			if err := conn.Close(); err != nil {
				fmt.Fprintln(os.Stderr, err)
			}
			continue
		}
		if _, err := fmt.Fprint(conn, s); err != nil {
			fmt.Fprintln(os.Stderr, err)
		}
		go handleConnection(newPlayer(conn), &gameServer)
	}
}
