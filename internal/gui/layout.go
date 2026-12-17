package gui

import (
	"maps"
	"slices"

	"github.com/samarkarian/TheAnswerProtocol/internal/direction"
	"github.com/samarkarian/TheAnswerProtocol/internal/protocol"
)

const (
	defaultRoomWidth  = 1200
	defaultRoomHeight = 800
	defaultThickness  = 8
	defaultRoomTopX   = screenWidth/2 - defaultRoomWidth/2
	defaultRoomTopY   = screenHeight/2 - defaultRoomHeight/2
	defaultDoorSize   = 140

	playerSpawnX = defaultRoomTopX + defaultRoomWidth/2
	playerSpawnY = defaultRoomTopY + 3*defaultRoomHeight/4 - playerHeight/2
	playerHeight = 120
	playerWidth  = 40

	npcSpawnX = defaultRoomTopX + defaultRoomWidth/2
	npcSpawnY = defaultRoomTopY + defaultRoomHeight/4 - npcHeight/2
	npcHeight = 120
	npcWidth  = 40

	itemSpawnX = defaultRoomTopX + defaultRoomWidth/2
	itemSpawnY = defaultRoomTopY + 2*defaultRoomHeight/4 - itemSize/2
	itemSize   = 40 // items are squares
)

type door struct {
	dir direction.Direction
	to  string // room ID behind the door
	r   rect   // the opening in the wall
}

type entity struct {
	id string // what the server sent (ID for NPCs/items, name for players)
	r  rect
}

type roomLayout struct {
	id          string
	name        string
	description string
	walls       []rect // solid parts only: the door openings are gaps
	doors       []door
	npcs        []entity
	items       []entity
	players     []entity
	extraExits  []door // directions that have no wall (up, down…): no rect, HUD buttons
}

func placeEntities(entities []entity, baseX, baseY, width, gap int) {
	totalWidth := width*len(entities) + (len(entities)-1)*gap
	x := baseX - totalWidth/2
	for i := range entities {
		entities[i].r.x = float64(x)
		entities[i].r.y = float64(baseY)
		x += width + gap
	}
}

// splitWall splits a full wall in 3 parts with a centered door.
func splitWall(wall rect, vertical bool, doorSize float64) (before, opening, after rect) {
	if vertical {
		side := (wall.h - doorSize) / 2
		before = rect{wall.x, wall.y, wall.w, side}
		opening = rect{wall.x, wall.y + side, wall.w, doorSize}
		after = rect{wall.x, wall.y + side + doorSize, wall.w, side}
		return before, opening, after
	}
	side := (wall.w - doorSize) / 2
	before = rect{wall.x, wall.y, side, wall.h}
	opening = rect{wall.x + side, wall.y, doorSize, wall.h}
	after = rect{wall.x + side + doorSize, wall.y, side, wall.h}
	return before, opening, after
}

func buildLayout(look protocol.LookResponse) roomLayout {
	layout := roomLayout{
		id:          look.Room.ID,
		name:        look.Room.Name,
		description: look.Room.Description,
	}
	for _, player := range look.Players {
		layout.players = append(layout.players, entity{
			id: player,
			r:  rect{0, 0, playerWidth, playerHeight},
		})
	}
	placeEntities(layout.players, playerSpawnX, playerSpawnY, playerWidth, 4)

	for _, item := range look.Items {
		layout.items = append(layout.items, entity{
			id: item,
			r:  rect{0, 0, itemSize, itemSize},
		})
	}
	placeEntities(layout.items, itemSpawnX, itemSpawnY, itemSize, 4)

	for _, npc := range look.NPCs {
		layout.npcs = append(layout.npcs, entity{
			id: npc,
			r:  rect{0, 0, npcWidth, npcHeight},
		})
	}
	placeEntities(layout.npcs, npcSpawnX, npcSpawnY, npcWidth, 4)

	known := make(map[direction.Direction]string)
	for _, d := range slices.Sorted(maps.Keys(look.Room.Exits)) {
		dir, ok := direction.Parse(string(d))
		if ok {
			known[dir] = look.Room.Exits[d]
		} else {
			layout.extraExits = append(layout.extraExits, door{
				dir: d,
				to:  look.Room.Exits[d],
				r:   rect{},
			})
		}
	}

	for _, d := range direction.All() {
		to, ok := known[d]
		wall := rect{}
		switch d {
		case direction.North:
			x := float64(defaultRoomTopX - defaultThickness)
			y := float64(defaultRoomTopY - defaultThickness)
			wall = rect{x, y, defaultRoomWidth + defaultThickness*2, defaultThickness}
		case direction.East:
			x := float64(defaultRoomWidth + defaultRoomTopX)
			y := float64(defaultRoomTopY)
			wall = rect{x, y, defaultThickness, defaultRoomHeight}
		case direction.South:
			x := float64(defaultRoomTopX - defaultThickness)
			y := float64(defaultRoomHeight + defaultRoomTopY)
			wall = rect{x, y, defaultRoomWidth + defaultThickness*2, defaultThickness}
		case direction.West:
			x := float64(defaultRoomTopX - defaultThickness)
			y := float64(defaultRoomTopY)
			wall = rect{x, y, defaultThickness, defaultRoomHeight}
		}
		if ok {
			before, opening, after := splitWall(wall, d == direction.East || d == direction.West, defaultDoorSize)
			layout.doors = append(layout.doors, door{
				dir: d,
				to:  to,
				r:   opening,
			})
			layout.walls = append(layout.walls, before)
			layout.walls = append(layout.walls, after)
			continue
		}
		layout.walls = append(layout.walls, wall)
	}

	return layout
}
