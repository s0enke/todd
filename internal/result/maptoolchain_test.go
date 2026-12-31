package result

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
	"github.com/s0enke/todd/internal/staleness"
)

// resultPrinted is toy with a toolchain fingerprint.
type resultPrinted struct{ toy.Toy }

func (resultPrinted) Fingerprint() []string { return []string{"echo", "result toolchain"} }

// The affected tests come from a map the same toolchain built (#967): on
// an unchanged tree none is affected, not all.
func TestAffectedUnitsSameToolchain(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	root, shadow := t.TempDir(), t.TempDir()
	for _, dir := range []string{root, shadow} {
		if err := os.WriteFile(filepath.Join(dir, "calc.toy"), []byte(toyCalc), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	l := resultPrinted{}
	head, err := staleness.Scan(git.Adapter{}, root, l)
	if err != nil {
		t.Fatal(err)
	}
	head.Environment = runner.MapEnvironment(l, config(), root)
	if err := runwire.Kept.SaveHead(root, covermap.Taken{Tree: head, Map: lang.CoverageMap{
		Units:    []lang.Unit{{Package: ".", Test: "test_add", Ran: []lang.Block{{File: "calc.toy", From: 2, To: 2}}}},
		Packages: map[string]string{".": "."},
	}}); err != nil {
		t.Fatal(err)
	}

	units, _ := unitsAffected(runwire.Kept, git.Adapter{}, l, config(), root, shadow)

	if units == nil || len(units) != 0 {
		t.Errorf("got %v (all: %v), want none", units, units == nil)
	}
}
