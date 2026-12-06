package cafeteria

import (
	"path/filepath"
	"testing"
)

func TestAppend(t *testing.T) {
	rr := &idRanges{fresh: map[int]int{3: 5}}
	rr.append(10, 14)
	if got, want := len(rr.fresh), 2; got != want {
		t.Fatalf("len got %d, want %d", got, want)
	}
}

func TestDelete(t *testing.T) {
	rr := &idRanges{fresh: map[int]int{16: 20, 12: 18}}
	rr.delete()
	if got, want := len(rr.fresh), 1; got != want {
		t.Fatalf("len got %d, want %d", got, want)
	}
	if got, want := rr.fresh[12], 20; got != want {
		t.Fatalf("val got %d, want %d", got, want)
	}
}

func TestContains(t *testing.T) {
	testCases := []struct {
		name string
		in   int
		out  bool
	}{
		{
			name: "not conatins",
			in:   1,
			out:  false,
		},
		{
			name: "contains",
			in:   5,
			out:  true,
		},
	}
	rr := &idRanges{fresh: map[int]int{3: 5}}
	for _, tC := range testCases {
		t.Run(tC.name, func(t *testing.T) {
			if got, want := rr.contains(tC.in), tC.out; got != want {
				t.Fatalf("got %t, want %t", got, want)
			}
		})
	}
}

func TestSolve(t *testing.T) {
	testCases := []struct {
		name string
		in   string
		out  int
	}{
		{
			name: "example",
			in:   "example.txt",
			out:  3,
		},
		// TODO: solve input
		{
			name: "input",
			in:   "input.txt",
			out:  577,
		},
	}
	for _, tC := range testCases {
		t.Run(tC.name, func(t *testing.T) {
			count, err := solve(filepath.Join("testdata", tC.in))
			if err != nil {
				t.Fatal(err)
			}
			if got, want := count, tC.out; got != want {
				t.Fatalf("got %d, want %d", got, want)
			}
		})
	}
}
