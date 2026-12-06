package cafeteria

import (
	"maps"
	"slices"
	"strconv"
	"strings"

	"github.com/trihlord/aoc/internal/file"
)

type idRanges struct {
	fresh map[int]int
}

func (rr *idRanges) append(low int, high int) {
	if val, ok := rr.fresh[low]; ok && val > high {
		return
	}
	rr.fresh[low] = high
}

func (rr *idRanges) delete() {
	kk := slices.Sorted(maps.Keys(rr.fresh))
	var prev int
	for i := range kk {
		if i == 0 {
			prev = i
			continue
		}
		curr := kk[i]
		if curr > rr.fresh[prev] {
			prev = curr
			continue
		}
		if rr.fresh[curr] > rr.fresh[prev] {
			rr.fresh[prev] = rr.fresh[curr]
		}
		delete(rr.fresh, curr)
	}
}

func (rr *idRanges) countContains() int {
	count := 0
	for low, high := range rr.fresh {
		count += high - low + 1
	}
	return count
}

func solve(filePath string) (int, error) {
	rr := &idRanges{fresh: make(map[int]int)}
	for line, err := range file.ReadLines(filePath) {
		if err != nil {
			return 0, err
		}
		if line == "" {
			break
		}
		parts := strings.Split(line, "-")
		left, right := parts[0], parts[1]
		low, err := strconv.Atoi(left)
		if err != nil {
			return 0, err
		}
		high, err := strconv.Atoi(right)
		if err != nil {
			return 0, err
		}
		rr.append(low, high)
	}
	rr.delete()
	return rr.countContains(), nil
}
