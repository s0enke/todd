package cached

import (
	"testing"

	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/staleness"
)

// A map built with another toolchain is stale whole, even on the same
// files (#967): another compiler or setting may cover other lines.
func TestStaleThroughToolchain(t *testing.T) {
	for _, c := range []struct {
		name    string
		now     string
		wantAll bool
	}{
		{"the same toolchain", "go1.25", false},
		{"another toolchain", "go1.26", true},
	} {
		t.Run(c.name, func(t *testing.T) {
			was := keptOfCalc()
			was.Tree.Toolchain = "go1.25"
			now := keptOfCalc().Tree
			now.Toolchain = c.now

			stale, all := staleness.StaleThrough(was, now, t.TempDir(), func([]lang.Line) (map[lang.Line]lang.Stand, error) { return nil, nil })

			if all != c.wantAll || len(stale) != 0 {
				t.Errorf("stale %v, all %v; want none, all %v", stale, all, c.wantAll)
			}
		})
	}
}
