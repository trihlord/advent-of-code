package printing_department

import (
	"github.com/trihlord/aoc/internal/file"
	"github.com/trihlord/aoc/internal/rolls"
)

func newRollWarehouse(filename string) (*rolls.RollWarehouse, error) {
	var w *rolls.RollWarehouse
	for line, err := range file.ReadLines(filename) {
		if err != nil {
			return nil, err
		}
		if w == nil {
			w = rolls.NewRollWarehouse(len(line))
		}
		for _, b := range []byte(line) {
			r := rolls.Roll(b)
			w.Append(&r)
		}
	}
	return w, nil
}

func CountRollsForkliftable(filename string) (int, error) {
	w, err := newRollWarehouse(filename)
	if err != nil {
		return 0, err
	}
	c := 0
	for i := range w.Len() {
		if w.IsForkliftableAt(i) {
			c++
		}
	}
	return c, nil
}
