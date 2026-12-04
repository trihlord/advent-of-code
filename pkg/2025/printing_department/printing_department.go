package printing_department

import (
	"github.com/trihlord/aoc/internal/file"
	"github.com/trihlord/aoc/internal/rolls"
)

func newRollWarehouse(filename string) (*rolls.RollWarehouse, error) {
	var rw *rolls.RollWarehouse
	for line, err := range file.ReadLines(filename) {
		if err != nil {
			return nil, err
		}
		if rw == nil {
			rw = rolls.NewRollWarehouse(len(line))
		}
		for _, b := range []byte(line) {
			r := rolls.Roll(b)
			rw.Append(&r)
		}
	}
	return rw, nil
}

func CountRollsForkliftable(filename string) (int, error) {
	c := 0
	rw, err := newRollWarehouse(filename)
	if err != nil {
		return 0, err
	}
	for i := range rw.Len() {
		if rw.IsForkliftableAt(i) {
			c++
		}
	}
	return c, nil
}
