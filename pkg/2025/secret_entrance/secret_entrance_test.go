package secret_entrance

import (
	"path/filepath"
	"testing"

	"github.com/trihlord/aoc/internal/file"
)

func TestPassword(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		in   string
		out  int
	}{
		{
			name: "example",
			in:   "example.txt",
			out:  3,
		},
		{
			name: "input",
			in:   "input.txt",
			out:  1182,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			lines := []string{}
			for line, err := range file.ReadLines(filepath.Join("testdata", test.in)) {
				if err != nil {
					t.Fatal(err)
				}
				lines = append(lines, line)
			}

			password, err := Password(lines)
			if err != nil {
				t.Fatal(err)
			}

			if got, want := password, test.out; got != want {
				t.Fatalf("got %d, want %d", got, want)
			}
		})
	}
}
