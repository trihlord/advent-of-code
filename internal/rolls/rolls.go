package rolls

const (
	forkliftableRoll = '@'
	forkliftedRoll   = '.'
)

var neighbourOffsets = [][2]int{{-1, 0}, {-1, -1}, {1, -1}, {0, -1}}

type Roll byte

func (r Roll) IsForkliftable() bool {
	return r == forkliftableRoll
}

type RollWarehouse struct {
	width      int
	rolls      []*Roll
	neighbours map[int][]int
}

func NewRollWarehouse(width int) *RollWarehouse {
	return &RollWarehouse{width: width, neighbours: make(map[int][]int)}
}

func (w RollWarehouse) Len() int {
	return len(w.rolls)
}

func (w *RollWarehouse) neighboursAt(i int) []int {
	var nn []int
	x, y := i%w.width, i/w.width
	for _, o := range neighbourOffsets {
		if ox, oy := x+o[0], y+o[1]; ox >= 0 && ox < w.width && oy >= 0 {
			if j := ox + oy*w.width; j >= 0 && j < i {
				nn = append(nn, j)
			}
		}
	}
	return nn
}

func (w *RollWarehouse) Append(roll *Roll) {
	w.rolls = append(w.rolls, roll)
	l := len(w.rolls) - 1
	for _, n := range w.neighboursAt(l) {
		w.neighbours[l] = append(w.neighbours[l], n)
		w.neighbours[n] = append(w.neighbours[n], l)
	}
}

func (w RollWarehouse) IsForkliftableAt(i int) bool {
	if !w.rolls[i].IsForkliftable() {
		return false
	}
	c := 0
	for _, n := range w.neighbours[i] {
		if w.rolls[n].IsForkliftable() {
			c++
		}
	}
	return c < 4
}

func (w *RollWarehouse) RemoveAt(ii []int) {
	for _, i := range ii {
		*w.rolls[i] = forkliftedRoll
	}
}
