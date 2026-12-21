package gui

import (
	"math"

	"github.com/samarkarian/TheAnswerProtocol/internal/direction"
)

type player struct {
	r rect
}

const playerSpeed = 8.0 // px per tick

// move moves the player according to the pressed directions. Diagonal
// movement is normalized so that it is not faster than straight movement.
// The X axis is resolved first, then the Y axis: on each axis, the player
// stops flush against the nearest wall instead of entering it, which lets it
// slide along walls.
func (p *player) move(up, down, left, right bool, walls []rect) {
	dx, dy := 0.0, 0.0
	if up {
		dy -= playerSpeed
	}
	if down {
		dy += playerSpeed
	}
	if left {
		dx -= playerSpeed
	}
	if right {
		dx += playerSpeed
	}
	if dx != 0 && dy != 0 {
		dx *= 1 / math.Sqrt2
		dy *= 1 / math.Sqrt2
	}

	if dx != 0 {
		x := p.r.x + dx
		moved := rect{x, p.r.y, p.r.w, p.r.h}
		for _, wall := range walls {
			if !moved.intersects(wall) {
				continue
			}
			if dx > 0 {
				x = min(x, wall.x-p.r.w)
			} else {
				x = max(x, wall.x+wall.w)
			}
		}
		p.r.x = x
	}
	if dy != 0 {
		y := p.r.y + dy
		moved := rect{p.r.x, y, p.r.w, p.r.h}
		for _, wall := range walls {
			if !moved.intersects(wall) {
				continue
			}
			if dy > 0 {
				y = min(y, wall.y-p.r.h)
			} else {
				y = max(y, wall.y+wall.h)
			}
		}
		p.r.y = y
	}
}

func (p *player) spawnPoint(layout roomLayout, from direction.Direction) {
	if from == "" {
		p.r.x = screenWidth/2 - p.r.w/2
		p.r.y = screenHeight/2 - p.r.h/2
		return
	}
	for _, door := range layout.doors {
		if door.dir == from {
			switch door.dir {
			case direction.North:
				p.r.x = door.r.x + door.r.w/2 - p.r.w/2
				p.r.y = door.r.y + door.r.h
			case direction.East:
				p.r.x = door.r.x - p.r.w
				p.r.y = door.r.y + door.r.h/2 - p.r.h/2
			case direction.South:
				p.r.x = door.r.x + door.r.w/2 - p.r.w/2
				p.r.y = door.r.y - p.r.h
			case direction.West:
				p.r.x = door.r.x + door.r.w
				p.r.y = door.r.y + door.r.h/2 - p.r.h/2
			}
			return
		}
	}
	p.r.x = screenWidth/2 - p.r.w/2
	p.r.y = screenHeight/2 - p.r.h/2
}
