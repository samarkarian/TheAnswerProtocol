package server

import (
	"fmt"
	"math/rand"
	"os"
	"strings"

	"github.com/samarkarian/TheAnswerProtocol/internal/protocol"
	"github.com/samarkarian/TheAnswerProtocol/internal/world"
)

func npcIsPresent(registry *Registry, npcID string) bool {

	enemy, ok := registry.enemies[npcID]
	if !ok {
		return true
	}
	return enemy.alive
}

func npcInRoom(gameServer *GameServer, npcId string, player *Player) (*world.NPC, bool) {

	dataRoom, ok := gameServer.Game.Room(player.currentRoom)
	if !ok {
		fmt.Fprintln(os.Stderr, ErrRoomNotFound)
		return nil, false
	}

	for _, npc := range dataRoom.NPCs {
		dataNpc, ok := gameServer.Game.NPC(npc)
		if !ok {
			return nil, false
		}
		if strings.EqualFold(dataNpc.ID, npcId) || strings.EqualFold(dataNpc.Name, npcId) {
			if npcIsPresent(gameServer.Registry, dataNpc.ID) {
				return dataNpc, true
			}
		}
	}

	return nil, false
}

func talk(gameServer *GameServer, npcId string, player *Player) string {

	if protocol.ParseNoArgs(npcId) {
		return protocol.FormatErr(protocol.ErrBadRequest)
	}

	gameServer.Registry.mu.RLock()
	defer gameServer.Registry.mu.RUnlock()

	dataNpc, ok := npcInRoom(gameServer, npcId, player)
	if !ok {
		return protocol.FormatErr(protocol.ErrNPCNotFound)
	}
	choice := rand.Intn(len(dataNpc.Dialogue))
	response, err := protocol.FormatOK(dataNpc.Dialogue[choice])
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return protocol.FormatErr(protocol.ErrSendFailed)
	}

	return response
}
