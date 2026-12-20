package server

import (
	"fmt"
	"os"
	"time"

	"github.com/samarkarian/TheAnswerProtocol/internal/protocol"
	"github.com/samarkarian/TheAnswerProtocol/internal/world"
)

func defeat(player *Player, quest *world.Quest, progress *activeQuest) (string, bool) {

	progress.count += 1
	if progress.count == quest.Count {
		progress.status = protocol.FieldCompleted
		player.inventory = append(player.inventory, quest.Reward)
		return questEvent(quest.ID), true
	}
	return protocol.FieldEmpty, false
}

func questAttackEntity(gameServer *GameServer, player *Player, entity *world.NPC) (string, bool) {

	var response string

	for key, val := range player.quests {
		quest, ok := gameServer.Game.Quest(key)
		if !ok {
			fmt.Fprintln(os.Stderr, ErrQuestNotFound)
			continue
		}
		if quest.Target == entity.ID && val.status == protocol.FieldActive {
			if quest.Type == world.QuestDefeat {
				response, ok = defeat(player, quest, val)
				if ok {
					return response, true
				}
			}
		}
	}

	return protocol.FieldEmpty, false
}

func respawnNpc(registry *Registry, timer int, enemy *Enemy, entity *world.NPC, room string) {

	time.AfterFunc(time.Duration(timer)*time.Second, func() {
		registry.mu.Lock()

		enemy.hp = entity.Stats.HP
		enemy.alive = true
		registry.mu.Unlock()
		enemyRespawn(entity, registry, room)
	})
}

func respawnPlayer(gameServer *GameServer, player *Player) {

	player.inventory = []string{}
	previousRoom := player.currentRoom
	gameServer.Registry.mu.Lock()
	player.currentRoom = gameServer.Game.Spawn
	gameServer.Registry.mu.Unlock()
	if previousRoom != player.currentRoom {
		if err := notifyRoomChange(gameServer.Registry, player, previousRoom); err != nil {
			fmt.Fprintln(os.Stderr, err)
		}
	}
	player.hp = gameServer.Game.Player.RespawnHP
	player.attack = gameServer.Game.Player.Attack
	player.defense = gameServer.Game.Player.Defense
}

func combatSimulator(playerAttack float64, entityDefense float64) float64 {

	damageInflicted := float64(0)
	if playerAttack+entityDefense > 0 {
		damageInflicted = playerAttack * playerAttack / (playerAttack + entityDefense)
	}
	if damageInflicted < 1 {
		damageInflicted = 1
	}

	return damageInflicted
}

func combatEvent(event string, gameServer *GameServer, player *Player, alive bool) {

	playersInRoom := gameServer.Registry.getPlayersInRoom(player.currentRoom)
	if !alive {
		for _, playerInRoom := range playersInRoom {
			if _, err := fmt.Fprint(playerInRoom.conn, event); err != nil {
				fmt.Fprintln(os.Stderr, err)
			}
		}
	} else {
		for _, playerInRoom := range playersInRoom {
			if player.name != playerInRoom.name {
				if _, err := fmt.Fprint(playerInRoom.conn, event); err != nil {
					fmt.Fprintln(os.Stderr, err)
				}
			}
		}
	}
}

func handleEnemyDeath(gameServer *GameServer, entity *world.NPC, player *Player, enemy *Enemy) (string, string) {

	questResponse, _ := questAttackEntity(gameServer, player, entity)

	player.target = protocol.FieldEmpty
	enemy.alive = false
	event, err := protocol.FormatEvent(protocol.ScopeRoom, protocol.EvtDefeated, entity.ID)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
	}
	respawnNpc(gameServer.Registry, entity.Respawn, enemy, entity, player.currentRoom)

	return event, questResponse
}

func handlePlayerDeath(gameServer *GameServer, player *Player) string {

	player.target = protocol.FieldEmpty
	dropItems(gameServer, player)
	event, err := protocol.FormatEvent(protocol.ScopeRoom, protocol.EvtDefeated, player.name)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
	}

	return event
}

func respawnEvent(event string, registry *Registry, room string) {

	playersInRoom := registry.getPlayersInRoom(room)
	for _, playerInRoom := range playersInRoom {
		if _, err := fmt.Fprint(playerInRoom.conn, event); err != nil {
			fmt.Fprintln(os.Stderr, err)
		}
	}
}

func enemyRespawn(entity *world.NPC, registry *Registry, room string) {

	event, err := protocol.FormatEvent(protocol.ScopeRoom, protocol.EvtRespawn, entity.ID)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return
	}
	respawnEvent(event, registry, room)
}

func damage(gameServer *GameServer, entity *world.NPC, player *Player, enemy *Enemy) (protocol.AttackResult, string, string, string) {

	player.target = entity.ID

	playerAttack := float64(player.attack)
	playerDefense := float64(player.defense)
	entityAttack := float64(entity.Stats.Attack)
	entityDefense := float64(entity.Stats.Defense)

	damageInflicted := int(combatSimulator(playerAttack, entityDefense))
	enemy.hp -= damageInflicted
	if enemy.hp > 0 {
		player.hp -= int(combatSimulator(entityAttack, playerDefense))
	}

	if player.hp < 0 {
		player.hp = 0
	}
	if enemy.hp < 0 {
		enemy.hp = 0
	}

	var combatStatus string
	if enemy.hp == 0 {
		combatStatus = protocol.FieldVictory
	} else if player.hp == 0 {
		combatStatus = protocol.FieldDefeated
	} else {
		combatStatus = protocol.FieldCombat
	}

	attackResult := protocol.AttackResult{
		AttackerHP: player.hp,
		TargetHP:   enemy.hp,
		Damage:     damageInflicted,
		Status:     combatStatus,
	}

	attackEvent := protocol.AttackEvent{
		Attacker: player.name,
		Target:   entity.ID,
	}

	response, err := protocol.FormatJSON(attackEvent)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
	}

	event, err := protocol.FormatEvent(protocol.ScopeRoom, protocol.EvtCombat, response)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
	}

	if enemy.hp == 0 {
		enemyEvent, questResponse := handleEnemyDeath(gameServer, entity, player, enemy)
		gameServer.Registry.mu.Unlock()
		return attackResult, event, enemyEvent, questResponse
	}
	gameServer.Registry.mu.Unlock()

	if player.hp == 0 {
		playerEvent := handlePlayerDeath(gameServer, player)
		return attackResult, event, playerEvent, protocol.FieldEmpty
	}

	return attackResult, event, protocol.FieldEmpty, protocol.FieldEmpty
}

func attack(gameServer *GameServer, npcId string, player *Player) (string, string, string, string) {

	if protocol.ParseNoArgs(npcId) {
		return protocol.FormatErr(protocol.ErrBadRequest), protocol.FieldEmpty, protocol.FieldEmpty, protocol.FieldEmpty
	}

	gameServer.Registry.mu.Lock()

	dataNpc, ok := npcInRoom(gameServer, npcId, player)
	if !ok {
		gameServer.Registry.mu.Unlock()
		return protocol.FormatErr(protocol.ErrNPCNotFound), protocol.FieldEmpty, protocol.FieldEmpty, protocol.FieldEmpty
	}

	if !dataNpc.Hostile {
		gameServer.Registry.mu.Unlock()
		return protocol.FormatErr(protocol.ErrNPCNotHostile), protocol.FieldEmpty, protocol.FieldEmpty, protocol.FieldEmpty
	}

	attackResult, event, deathEvents, questResponse := damage(gameServer, dataNpc, player, gameServer.Registry.enemies[dataNpc.ID])

	response, err := protocol.FormatOKJSON(attackResult)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return protocol.FormatErr(protocol.ErrSendFailed), protocol.FieldEmpty, protocol.FieldEmpty, protocol.FieldEmpty
	}

	return response, event, deathEvents, questResponse
}
