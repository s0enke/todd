package golang

import (
	"fmt"
	"slices"
	"testing"
)

// Each matched package is listed, whatever order the stream's packages come
// in: one after a skipped test variant is not lost. Go ranges over a map in
// a random order each time, so the stream is read 20 times.
func TestParseBuildDepsAnyOrder(t *testing.T) {
	stdout := `{"ImportPath": "example.com/calc", "Match": ["./..."]}` + "\n"
	for i := range 7 {
		stdout += fmt.Sprintf(`{"ImportPath": "example.com/calc [example.com/calc/t%d.test]", "Match": ["./..."], "ForTest": "example.com/calc"}`+"\n", i)
	}
	for range 20 {
		got, err := Go{}.ParseBuildDeps([]byte(stdout))

		if err != nil || !slices.Equal(got["example.com/calc"], []string{"example.com/calc"}) {
			t.Fatalf("got %v, %v; want example.com/calc listed", got, err)
		}
	}
}
