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
