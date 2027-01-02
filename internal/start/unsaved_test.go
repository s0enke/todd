package start

import (
	"maps"
	"os"
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/cachedir"
	"github.com/s0enke/todd/internal/runwire"
	"github.com/s0enke/todd/internal/vcs/vcstest"
)

// A start whose record cannot be saved leaves the seen tree as it was: a
// tree that is seen without its record would be judged against an older one.
// The next check starts again (#2044).
func TestBeforeOfARecordNotSaved(t *testing.T) {
	c := ownCache(t)
	root, repo := vcstest.Committed(t, calc(add))
	was{nil, calc(sub)}.save(t, root)
	path, err := cachedir.Path(root, "last-green.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(path, "in the way"), 0o755); err != nil { // no file can take a directory's place
		t.Fatal(err)
	}
	l := canned{cov: passes, log: filepath.Join(t.TempDir(), "log")}

	for range 2 {
		if _, started, problem := Before(runwire.Broker, runwire.Kept, repo, l, c, root); !started || problem != "" {
			t.Errorf("started %v, problem %q; want a start", started, problem)
		}
		if k := keptOf(root); !maps.Equal(k.seen, calc(sub).code().hashes()) {
			t.Errorf("seen tree %v, want it as it was", k.seen)
		}
	}
}
