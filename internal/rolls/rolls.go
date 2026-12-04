package rolls

const (
	forkliftableRoll = '@'
	removedRoll      = '.'
)

var precedingRollNeighbourOffsets = [][2]int{{-1, 0}, {-1, -1}, {1, -1}, {0, -1}}

type Roll byte

func (r Roll) IsForkliftable() bool {
	return r == forkliftableRoll
}

type rollNeighbour struct {
	roll  *Roll
	rolls []*Roll
}

type RollWarehouse struct {
	width          int
	rollNeighbours []*rollNeighbour
}

func NewRollWarehouse(width int) *RollWarehouse {
	return &RollWarehouse{width: width}
}

func (w RollWarehouse) Len() int {
	return len(w.rollNeighbours)
}

func (w *RollWarehouse) precedingRollNeighboursAt(i int) []*rollNeighbour {
	var nn []*rollNeighbour
	x, y := i%w.width, i/w.width
	for _, o := range precedingRollNeighbourOffsets {
		if ox, oy := x+o[0], y+o[1]; ox >= 0 && ox < w.width && oy >= 0 {
			if j := ox + oy*w.width; j >= 0 && j < i {
				nn = append(nn, w.rollNeighbours[j])
			}
		}
	}
	return nn
}

func (w *RollWarehouse) Append(roll *Roll) {
	n := &rollNeighbour{roll: roll}
	w.rollNeighbours = append(w.rollNeighbours, n)
	l := len(w.rollNeighbours) - 1
	for _, pn := range w.precedingRollNeighboursAt(l) {
		w.rollNeighbours[l].rolls = append(w.rollNeighbours[l].rolls, pn.roll)
		pn.rolls = append(pn.rolls, roll)
	}
}

func (w RollWarehouse) IsForkliftableAt(i int) bool {
	n := w.rollNeighbours[i]
	if !n.roll.IsForkliftable() {
		return false
	}
	c := 0
	for _, r := range n.rolls {
		if r.IsForkliftable() {
			c++
		}
	}
	return c < 4
}

func (w *RollWarehouse) RemoveAt(ii []int) {
	for _, i := range ii {
		*w.rollNeighbours[i].roll = removedRoll
	}
}
