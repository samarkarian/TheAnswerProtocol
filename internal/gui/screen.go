package gui

import "github.com/hajimehoshi/ebiten/v2"

type screen interface {
	update() (screen, error) // returns the screen to show next (itself to stay)
	draw(dst *ebiten.Image)
}
