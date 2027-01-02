package start

import (
	"maps"
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/base"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/runwire"
	"github.com/s0enke/todd/internal/vcs/vcstest"
)

// The seen tree has an allowed edit of a code file that the listing leaves
// out. If the file is on disk as todd saw it, the next check makes no start
// (#1700).
func TestBeforeAfterAnEditOfAnIgnoredFile(t *testing.T) {
	for _, tc := range []struct {
		name   string
		onDisk files
		starts bool
	}{
		{"on disk as seen", files{"new_gen.toy": add}, false},
		{"on disk with other content", files{"new_gen.toy": sub}, true},
		{"not on disk", nil, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := ownCache(t)
			root, repo := vcstest.Committed(t, calc(add)) // it does not list new_gen.toy
			fixture.WriteFiles(t, root, tc.onDisk)
			seen := calc(add).code()
			seen["new_gen.toy"] = add
			save(t, root, "last-green.json", base.Record{Files: calc(sub).hashes()})
			save(t, root, "seen-tree.json", seen.hashes())

			_, started, problem := Before(runwire.Broker, runwire.Kept, repo, canned{cov: passes, log: filepath.Join(t.TempDir(), "log")}, c, root)

			if started != tc.starts || problem != "" {
				t.Errorf("started %v, problem %q; want %v", started, problem, tc.starts)
			}
			if k := keptOf(root); tc.starts && !maps.Equal(k.seen, calc(add).code().hashes()) {
				t.Errorf("seen tree %v after a start, want the listed code", k.seen)
			}
		})
	}
}
