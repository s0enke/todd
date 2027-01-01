package refactor

import (
	"crypto/sha256"
	"encoding/hex"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/s0enke/todd/internal/base"
	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
)

// The last green's map moves through a production file's deletion
// (#1026): a deleted line's block is gone from the map, a kept line's
// block stays (#1554).
func TestLastGreenMapDropsADeletedLine(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir())
	root := fixture.Committed(t, map[string]string{"calc.toy": toyCalc, "calc_test.toy": toyTests})
	calc := sha256.Sum256([]byte(toyCalc))
	tests := sha256.Sum256([]byte(toyTests))
	head := covermap.Taken{
		Tree: covermap.Tree{Files: map[string]string{"calc.toy": hex.EncodeToString(calc[:]), "calc_test.toy": hex.EncodeToString(tests[:])}},
		Map: lang.CoverageMap{Units: []lang.Unit{
			{Package: ".", Test: "test_add", Ran: []lang.Block{{File: "calc.toy", From: 3, To: 3}}},
			{Package: ".", Test: "test_sub", Ran: []lang.Block{{File: "calc.toy", From: 6, To: 6}}},
		}},
	}
	if err := runwire.Kept.SaveHead(root, head); err != nil {
		t.Fatal(err)
	}
	since := base.Of(git.Adapter{}, toy.Toy{}, root)
	fixture.WriteFile(t, filepath.Join(root, "calc.toy"), "# calc\nadd() {\n"+toyAddLine+"\n}\nsub() {\n}\n")

	cov, problem := base.LastGreenMap(runwire.Kept, git.Adapter{}, toy.Toy{}, runner.Config{}, root, since)

	want := []lang.Unit{
		{Package: ".", Test: "test_add", Ran: []lang.Block{{File: "calc.toy", From: 3, To: 3}}},
		{Package: ".", Test: "test_sub"},
	}
	if problem != "" || !reflect.DeepEqual(cov.Units, want) {
		t.Errorf("map %+v, problem %q; want %+v", cov.Units, problem, want)
	}
}
