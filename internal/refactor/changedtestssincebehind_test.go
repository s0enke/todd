package refactor

import (
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runwire"
)

// sinceStrengthened is sinceTests with a check added to test_sub.
const sinceStrengthened = ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\ntest_sub() {\n\t[ \"$(sub 3 2)\" = 1 ] && [ \"$(sub 5 2)\" = 3 ]\n}\n"

// behindRoot is sinceRoot whose map holds an older test_sub than the
// record: a green test edit moved the record and left the map behind.
func behindRoot(t *testing.T) string {
	t.Helper()
	root := sinceRoot(t)
	m, _ := runwire.Kept.Head(root)
	source := []byte(strings.Replace(sinceTests, "sub 3 2", "sub 2 1", 1))
	older, err := toy.Toy{}.Tests(source)
	if err != nil {
		t.Fatal(err)
	}
	m.Tree.Files["calc_test.toy"] = covermap.FileHash(source)
	m.Tree.Tests["calc_test.toy"] = covermap.TestFile{Tests: older}
	if err := runwire.Kept.SaveHead(root, m); err != nil {
		t.Fatal(err)
	}
	return root
}

// A test changed since the last green whose version there the map lacks
// is mapped at the last green, then judged (roborev 1810, #1579).
func TestChangedTestsSinceMapsATestTheMapLacks(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	root := behindRoot(t)
	fixture.WriteFile(t, filepath.Join(root, "calc_test.toy"), sinceStrengthened)

	got := judge.OfLost(LostBeforeMove(runwire.Broker, runwire.Kept, git.Adapter{}, toy.Toy{}, headConfig(), root, "calc.toy", sinceCalc))

	if got.Verdict != "allow" {
		t.Errorf("got %+v, want allow", got)
	}
	m, _ := runwire.Kept.LastGreen(root)
	if want, _ := (toy.Toy{}).Tests([]byte(sinceTests)); !reflect.DeepEqual(m.Tree.Tests["calc_test.toy"].Tests, want) {
		t.Errorf("last green's map holds %v, want the record's %v", m.Tree.Tests["calc_test.toy"].Tests, want)
	}
}

// A map in step with the record maps nothing again (#1579).
func TestChangedTestsSinceMapsNothingWithAMapInStep(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	root := sinceRoot(t)
	fixture.WriteFile(t, filepath.Join(root, "calc_test.toy"), sinceStrengthened)

	got := judge.OfLost(LostBeforeMove(runwire.Broker, runwire.Kept, git.Adapter{}, toy.Toy{}, headConfig(), root, "calc.toy", sinceCalc))

	if got.Verdict != "allow" {
		t.Errorf("got %+v, want allow", got)
	}
	if m, ok := runwire.Kept.LastGreen(root); ok {
		t.Errorf("last green's map written: %+v, want none", m)
	}
}

// unmappable is toy whose coverage map run fails.
type unmappable struct{ toy.Toy }

func (unmappable) Units(time.Duration, []lang.Unit) *lang.Analysis {
	return &lang.Analysis{Argv: []string{"false"}}
}

// A map run of the last green with a problem is todd's error (#1579).
func TestChangedTestsSinceDeniesAMapRunsProblem(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	root := behindRoot(t)
	fixture.WriteFile(t, filepath.Join(root, "calc_test.toy"), sinceStrengthened)

	got := judge.OfLost(LostBeforeMove(runwire.Broker, runwire.Kept, git.Adapter{}, unmappable{}, headConfig(), root, "calc.toy", sinceCalc))

	if got.Cause != "todd-error" || !strings.Contains(got.Reason, "coverage map") {
		t.Errorf("got %+v, want todd-error naming the coverage map run", got)
	}
}
