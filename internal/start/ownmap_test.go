package start

import (
	"maps"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/cachedir"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runwire"
	"github.com/s0enke/todd/internal/vcs/vcstest"
)

// scripted is toy whose coverage run is the shell script. It lists no
// packages.
type scripted struct {
	toy.Toy
	script string
}

func (s scripted) Units(time.Duration, []lang.Unit) *lang.Analysis {
	return &lang.Analysis{Argv: []string{"sh", "-c", s.script}}
}

func (scripted) DepsCommand() []string { return []string{"true"} }

// The map beside the record of a start is the map of its own run, also if no
// kept map is of this tree: here the kept maps cannot be saved (#1700).
func TestBeforeSavesTheMapOfItsOwnRun(t *testing.T) {
	c := ownCache(t)
	root, repo := vcstest.Committed(t, calc(add))
	path, err := cachedir.Path(root, "maps.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(path, "in the way"), 0o755); err != nil { // no file can take a directory's place
		t.Fatal(err)
	}

	_, started, problem := Before(runwire.Broker, runwire.Kept, repo, scripted{script: "echo ran calc.toy 2; echo pass test_add"}, c, root)

	k := keptOf(root)
	if !started || problem != "" || !k.mapped || !maps.Equal(k.cov.Tree.Files, calc(add).hashes()) || !maps.Equal(k.units(), map[lang.UnitID]bool{{".", "test_add"}: true}) {
		t.Errorf("started %v, problem %q, map %v (%v); want a start with the map of its run", started, problem, k.cov, k.mapped)
	}
}

// If a file changes during the run of a start, the start saves nothing: what
// the cache dir holds stays, and the next check starts again (Q157).
func TestBeforeSavesNothingOfATreeThatChanged(t *testing.T) {
	const run = "echo ran calc.toy 2; echo pass test_add"
	for _, tc := range []struct {
		name string
		read map[string]string
	}{
		{"since the check read it", maps.Clone(calc(add))},
		{"in a check that read nothing", nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := ownCache(t)
			root, repo := vcstest.Committed(t, calc(add))
			was{calc(sub), calc(sub)}.save(t, root)
			before := keptOf(root)
			c.Read = tc.read
			l := scripted{script: "echo changed > '" + filepath.Join(root, "calc_test.toy") + "'; " + run}

			_, started, problem := Before(runwire.Broker, runwire.Kept, repo, l, c, root)

			if after := keptOf(root); !started || problem != "" || !maps.Equal(after.record.Files, before.record.Files) || !maps.Equal(after.seen, before.seen) || !maps.Equal(after.units(), before.units()) {
				t.Errorf("started %v, problem %q, kept %+v; want a start that leaves %+v", started, problem, after, before)
			}
			c.Read = nil
			if _, again, _ := Before(runwire.Broker, runwire.Kept, repo, scripted{script: run}, c, root); !again {
				t.Error("no start of the next check, want one")
			}
		})
	}
}
