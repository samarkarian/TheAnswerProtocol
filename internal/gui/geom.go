package gui

type rect struct{ x, y, w, h float64 }

// intersects returns true if the other rect is intersecting with the current.
func (r rect) intersects(other rect) bool {
	xMin, xMax := r.x, r.x+r.w
	yMin, yMax := r.y, r.y+r.h

	oxMin, oxMax := other.x, other.x+other.w
	oyMin, oyMax := other.y, other.y+other.h

	return (oxMin < xMax && xMin < oxMax) && (oyMin < yMax && yMin < oyMax)
}

// contains returns true if coordinates (x and y) are contained by the rect.
func (r rect) contains(x, y float64) bool {
	return (x >= r.x && x < r.x+r.w) && (y >= r.y && y < r.y+r.h)
}
