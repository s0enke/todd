package start

import (
	"maps"
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/base"
	"github.com/s0enke/todd/internal/runwire"
	"github.com/s0enke/todd/internal/vcs/vcstest"
)

// The seen tree has a code file that the listing leaves out. The next check
// makes a start if .toddignore hides the file now, as the tests that todd runs
// are then others, and if the file is gone, also if todd saw it empty (#1700).
func TestBeforeWhenASeenFileLeftTheListing(t *testing.T) {
	for _, tc := range []struct {
		name, ignore, file, saw string
	}{
		{"hidden by .toddignore, on disk as seen", "calc_test.toy\n", "calc_test.toy", addTest},
		{"seen empty, not on disk", "", "new_gen.toy", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := ownCache(t)
			onDisk := calc(add)
			onDisk[".toddignore"] = tc.ignore
			root, repo := vcstest.Committed(t, onDisk)
			seen := calc(add).code()
			seen[tc.file] = tc.saw
			save(t, root, "last-green.json", base.Record{Files: calc(sub).hashes()})
			save(t, root, "seen-tree.json", seen.hashes())

			_, started, problem := Before(runwire.Broker, runwire.Kept, repo, canned{cov: passes, log: filepath.Join(t.TempDir(), "log")}, c, root)

			if !started || problem != "" {
				t.Errorf("started %v, problem %q; want a start", started, problem)
			}
			delete(seen, tc.file)
			if k := keptOf(root); !maps.Equal(k.seen, seen.hashes()) {
				t.Errorf("seen tree %v after a start, want %v", k.seen, seen.hashes())
			}
		})
	}
}
