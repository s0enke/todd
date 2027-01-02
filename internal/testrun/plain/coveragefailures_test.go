package plain

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/domainevent"
	"github.com/s0enke/todd/internal/domainevent/domaineventtest"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/lang/toy/toytest"
	"github.com/s0enke/todd/internal/runner"
)

// readsFailure is toy whose output reads as one failed unit.
type readsFailure struct{ toy.Toy }

func (readsFailure) FailedOutput(stdout []byte) []lang.Failure {
	return []lang.Failure{{Package: ".", Test: "test_sub", Lines: []string{string(stdout)}}}
}

// A plain run tells once what each of its failed units printed (#802).
func TestPlainMapsLogsItsFailures(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	fixture.WriteFiles(t, dir, map[string]string{"calc_test.toy": "test_sub() {\n\tfalse\n}\n"})
	c := runner.LoadConfig()
	var heard domaineventtest.Memory
	c.Events = &heard

	Maps{L: readsFailure{}, C: c, Dir: dir}.Units("", nil, nil)

	var got []string
	for _, e := range heard.Events() {
		if failed, ok := e.(domainevent.TestFailed); ok {
			got = append(got, failed.Test)
		}
	}
	if !slices.Equal(got, []string{"test_sub"}) {
		t.Errorf("failing tests %v, want test_sub once", got)
	}
}

// A unit asked for twice runs once (#548).
func TestPlainMapsRunsAUnitAskedTwiceOnce(t *testing.T) {
	t.Parallel()
	sub := lang.Unit{Package: ".", Test: "test_sub"}
	p := Maps{L: toytest.PassesAsked{Log: filepath.Join(t.TempDir(), "log")}, C: runner.LoadConfig(), Dir: t.TempDir()}

	a := p.Units("", nil, []lang.Unit{sub, sub})

	if a.Problem != "" || !slices.Equal(toytest.NamesOf(a.Ran), []string{"test_sub"}) {
		t.Errorf("got %+v, want test_sub run once", a)
	}
}

// A real run of a test file that does not parse is a problem, with no unit
// and no map (#145).
func TestPlainMapsOfAnUnparsableTestFileIsAProblem(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	fixture.WriteFiles(t, dir, map[string]string{
		"calc.toy":      "add() {\n\techo $(($1 + $2))\n}\n",
		"calc_test.toy": ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\ntest_broken() {\n",
	})

	a := Maps{L: toy.Toy{}, C: runner.LoadConfig(), Dir: dir}.Units("", nil, nil)

	if !strings.Contains(a.Problem, "could not build the coverage map") || a.TimedOut || a.Ran != nil || a.Map.Units != nil {
		t.Errorf("got %+v, want only a problem", a)
	}
}
