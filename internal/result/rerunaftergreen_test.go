package result

import (
	"bufio"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/base"
	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runwire"
)

// AfterGreen's coverage run, red only from a pre-existing failure, runs the
// counted tests of its package again before it is green, and logs that it
// did (#1218).
func TestAfterGreenRerunsPreexistingPackage(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	tests := toyFailing + "test_zero() {\n\t[ \"$(zero)\" = 0 ]\n}\n"
	root := fixture.Committed(t, map[string]string{"calc.toy": toyCalc, "zero.toy": toyZero, "calc_test.toy": ". ./zero.toy\n" + tests})
	calc, zero := sha256.Sum256([]byte(toyCalc)), sha256.Sum256([]byte(toyZero))
	head := covermap.Taken{
		Tree: covermap.Tree{Files: map[string]string{"calc.toy": hex.EncodeToString(calc[:]), "zero.toy": hex.EncodeToString(zero[:])}},
		Map: lang.CoverageMap{Units: []lang.Unit{
			{Package: ".", Test: "test_add", Failed: true, Ran: []lang.Block{{File: "calc.toy", From: 1, To: 3}}},
			{Package: ".", Test: "test_zero", Ran: []lang.Block{{File: "zero.toy", From: 1, To: 3}}},
		}},
	}
	if err := runwire.Kept.SaveLastGreen(root, head); err != nil { // T0 is HEAD's tree
		t.Fatal(err)
	}
	base.Of(git.Adapter{}, toy.Toy{}, root) // todd's first check: T0
	log := filepath.Join(t.TempDir(), "metrics.jsonl")
	c := config().LogTo(log)
	c.T0 = true

	s, problem := AfterGreen(runwire.Kept, git.Adapter{}, toy.Toy{}, c, root, map[string]string{"zero.toy": "zero() {\n\techo $((0))\n}\n"})

	if problem != "" || s.Result != lang.Green {
		t.Errorf("got %v %q, units %v; want green: test_zero passes again without test_add", s.Result, problem, s.Units)
	}
	f, err := os.Open(log)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()
	for lines := bufio.NewScanner(f); lines.Scan(); {
		var line struct {
			Msg   string
			Units int
		}
		if json.Unmarshal(lines.Bytes(), &line) == nil && line.Msg == "rerun" && line.Units == 1 {
			return
		}
	}
	t.Error("no rerun line with 1 unit in the metrics log")
}
