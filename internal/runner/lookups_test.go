package runner

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
)

// lookedUp is toy with a toolchain fingerprint: its check's outcome cache
// starts.
type lookedUp struct{ toy.Toy }

func (lookedUp) Fingerprint() []string { return []string{"echo", "looked up"} }

// A check's outcome cache gives the count of its store lookups (#1591):
// none before it starts, each Get after; reading it never blocks.
func TestOutcomeCacheLookups(t *testing.T) {
	c := LoadConfig()
	c.Cache = filepath.Join(t.TempDir(), "outcomes")
	oc := &OutcomeCache{Lang: lookedUp{}, Root: t.TempDir()}
	read := func() int {
		got := make(chan int, 1)
		go func() {
			n, _ := oc.Lookups()
			got <- n
		}()
		select {
		case n := <-got:
			return n
		case <-time.After(10 * time.Second):
			t.Fatal("Lookups blocks")
			return 0
		}
	}

	if n := read(); n != 0 {
		t.Errorf("before the cache starts: %d lookups, want 0", n)
	}
	oc.Start(git.Adapter{}, c).Get(nil, func(func([]lang.Unit) time.Duration) []string { return []string{"test"} })
	if n := read(); n != 1 {
		t.Errorf("after one Get: %d lookups, want 1", n)
	}
}
