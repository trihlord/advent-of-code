package cafeteria

import (
	"maps"
	"slices"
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
	for i := range kk {
		if i == 0 {
			continue
		}
		prev, curr := kk[i-1], kk[i]
		if curr > prev+rr.fresh[prev] {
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

func solve(filePath string) (int, error) {
	return 0, nil
}
