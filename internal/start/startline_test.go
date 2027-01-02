package start

import (
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/runwire"
	"github.com/s0enke/todd/internal/vcs/vcstest"
)

// The line of a start says whether the start saved its record: it does not
// if a file changed during the run (Q157, #1700).
func TestStartLineSaysWhetherItSaved(t *testing.T) {
	const run = "echo ran calc.toy 2; echo pass test_add"
	for _, tc := range []struct {
		name  string
		saved bool
	}{
		{"the tree stays", true},
		{"a file changes during the run", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := ownCache(t)
			root, repo := vcstest.Committed(t, calc(add))
			script := run
			if !tc.saved {
				script = "echo changed > '" + filepath.Join(root, "calc_test.toy") + "'; " + run
			}

			Before(runwire.Broker, runwire.Kept, repo, scripted{script: script}, c, root)

			if lines := startLines(t, c); len(lines) != 1 || lines[0]["saved"] != tc.saved {
				t.Errorf("start lines %v, want one with saved %v", lines, tc.saved)
			}
		})
	}
}
