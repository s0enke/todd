package outcomes_test

import (
	"path/filepath"
	"strconv"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/outcomes"
)

// BenchmarkLookups is the measurement of #1591: 3,030 lookups with one
// files set in this repository's tree, all miss. Each iteration takes a new
// files set, so it hashes the tree as a check does for its first lookup
// with that set. It uses only what main has too, so the same file measures
// both:
//
//	go test -run '^$' -bench Lookups ./internal/outcomes
func BenchmarkLookups(b *testing.B) {
	root, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		b.Fatal(err)
	}
	c := outcomes.StartWith(git.Adapter{}, b.TempDir(), outcomes.Run{Root: root}, []byte("toolchain"), true)
	if c == nil {
		b.Fatal("no outcome cache")
	}
	n := 0
	for b.Loop() {
		n++
		files := map[string]string{"internal/outcomes/check.go": "package outcomes // mutant " + strconv.Itoa(n) + "\n"}
		for i := range 3030 {
			c.Get(files, func(func([]lang.Unit) time.Duration) []string { return []string{"go", "test", "-run", strconv.Itoa(i)} })
		}
	}
}
