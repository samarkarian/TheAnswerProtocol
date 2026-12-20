package server

import (
	"errors"
	"sync"
)

var ErrNameAlreadyUsed = errors.New("name already used")

type Registry struct {
	mu      sync.RWMutex
	groupMu sync.Mutex
	players map[string]*Player
	enemies map[string]*Enemy
}

func newRegistry() *Registry {
	return &Registry{
		players: make(map[string]*Player),
		enemies: make(map[string]*Enemy),
	}
}

type Enemy struct {
	hp    int
	alive bool
}

func newEnemy(hp int) *Enemy {
	return &Enemy{
		hp:    hp,
		alive: true,
	}
}

func (registry *Registry) add(name string, player *Player) error {

	registry.mu.Lock()
	defer registry.mu.Unlock()
	if _, ok := registry.players[name]; ok {
		return ErrNameAlreadyUsed
	}
	player.name = name
	registry.players[name] = player

	return nil
}

func (registry *Registry) remove(name string) error {

	registry.mu.Lock()
	defer registry.mu.Unlock()
	delete(registry.players, name)

	return nil
}

func (registry *Registry) getPlayersInRoom(currentRoom string) []*Player {

	registry.mu.RLock()
	defer registry.mu.RUnlock()

	players := []*Player{}
	for _, v := range registry.players {
		if v.currentRoom == currentRoom {
			players = append(players, v)
		}
	}

	return players
}
