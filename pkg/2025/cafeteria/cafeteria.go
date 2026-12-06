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

func (rr *idRanges) contains(i int) bool {
	for low, high := range rr.fresh {
		if i >= low && i <= high {
			return true
		}
	}
	return false
}

func (rr *idRanges) countContains(ii []int) int {
	count := 0
	for _, i := range ii {
		if rr.contains(i) {
			count++
		}
	}
	return count
}

func solve(filePath string) (int, error) {
	rr := &idRanges{fresh: make(map[int]int)}
	ii := []int{}
	done := false
	for line, err := range file.ReadLines(filePath) {
		if err != nil {
			return 0, err
		}
		if line == "" {
			done = true
			rr.delete()
		} else if done {
			i, err := strconv.Atoi(line)
			if err != nil {
				return 0, err
			}
			ii = append(ii, i)
		} else {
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
	}
	return rr.countContains(ii), nil
}
