package toytest

import (
	"os/exec"
	"path/filepath"
	"reflect"
	"slices"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang"
)

// said is what argv prints when it runs in dir.
func said(t *testing.T, dir string, argv []string) string {
	t.Helper()
	cmd := exec.Command(argv[0], argv[1:]...)
	cmd.Dir = dir
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("%q: %v", argv, err)
	}
	return string(out)
}

func TestPassesAskedPassesTheUnitsAndNotesTheTree(t *testing.T) {
	t.Parallel()
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	fixture.WriteFiles(t, dir, map[string]string{"calc.toy": "the code\n"})
	for _, tc := range []struct {
		name string
		only []lang.Unit
		want string
	}{
		{"every unit", nil, "pass test_all\n"},
		{"two units", []lang.Unit{{Test: "test_a"}, {Test: "test_b"}}, "pass test_a\npass test_b\n"},
		{"no unit", []lang.Unit{}, ""},
	} {
		log := filepath.Join(t.TempDir(), "log")
		if got := said(t, dir, PassesAsked{Log: log}.Units(0, tc.only).Argv); got != tc.want {
			t.Errorf("%s: said %q, want %q", tc.name, got, tc.want)
		}
		if got := AskedLines(t, log); !slices.Equal(got, []string{dir, "the code"}) {
			t.Errorf("%s: noted %q, want the dir and calc.toy", tc.name, got)
		}
	}
}

func TestAskedUnitsNotesEachRunAndStopsAtAStop(t *testing.T) {
	t.Parallel()
	k := AskedUnits{Asked: filepath.Join(t.TempDir(), "asked")}
	if got := AskedLines(t, k.Asked); got != nil {
		t.Errorf("before a run: noted %q, want nothing", got)
	}
	argv := k.UnitsCommand(nil, []lang.Unit{{Test: "a"}, {Test: "gone_b"}, {Test: "stop_c"}, {Test: "d"}})
	if got := said(t, t.TempDir(), argv); got != "pass a\nfail stop_c\n" {
		t.Errorf("said %q, want a passed and the run ended at stop_c", got)
	}
	said(t, t.TempDir(), k.UnitsCommand(nil, []lang.Unit{{Test: "e"}}))
	if got := AskedLines(t, k.Asked); !slices.Equal(got, []string{"a gone_b stop_c d", "e"}) {
		t.Errorf("noted %q, want one line for each run", got)
	}
}

func TestCommandedRunsItsArgvForEachQuestion(t *testing.T) {
	t.Parallel()
	k := Commanded{Argv: []string{"echo", "x"}}
	for name, got := range map[string][]string{
		"TestCommand":         k.TestCommand(0),
		"UnitsCommand":        k.UnitsCommand(nil, nil),
		"FirstFailureCommand": k.FirstFailureCommand(nil, nil),
	} {
		if !slices.Equal(got, k.Argv) {
			t.Errorf("%s: got %q, want %q", name, got, k.Argv)
		}
	}
}

func TestFingerprintsOfTheFakes(t *testing.T) {
	t.Parallel()
	for want, got := range map[string][]string{
		"asked\n":     AskedUnits{}.Fingerprint(),
		"commanded\n": Commanded{}.Fingerprint(),
		"looked up\n": LookedUp{}.Fingerprint(),
	} {
		if out := said(t, t.TempDir(), got); out != want {
			t.Errorf("said %q, want %q", out, want)
		}
	}
}

func TestCoverageRunsOfTheFakes(t *testing.T) {
	t.Parallel()
	if got := said(t, t.TempDir(), UnitsBy{Script: "echo hi"}.Units(0, nil).Argv); got != "hi\n" {
		t.Errorf("UnitsBy said %q, want what its script says", got)
	}
	if got := said(t, t.TempDir(), SeenOnly{}.Units(0, nil).Argv); got != "pass test_seen\n" {
		t.Errorf("SeenOnly said %q", got)
	}
	if got := (EmptyOnTimeout{}).Units(0, nil).Argv; !slices.Equal(got, []string{"sleep", "5"}) {
		t.Errorf("EmptyOnTimeout runs %q, want a sleep", got)
	}
	if m, err := (EmptyOnTimeout{}).ParseUnits(nil); err != nil || !reflect.DeepEqual(m, lang.CoverageMap{}) {
		t.Errorf("EmptyOnTimeout reads %+v (%v), want an empty map", m, err)
	}
}

func TestTellsUnseenNotesWhatItIsAskedFor(t *testing.T) {
	t.Parallel()
	var limit time.Duration
	var only []lang.Unit
	want := []lang.Unit{{Test: "test_a"}}
	a := TellsUnseen{Limit: &limit, Only: &only}.UnitsOfUnseen(time.Minute, want)
	if got := said(t, t.TempDir(), a.Argv); got != "build-failed unused.toy\n" {
		t.Errorf("said %q, want a file that does not build", got)
	}
	if limit != time.Minute || !reflect.DeepEqual(only, want) {
		t.Errorf("noted %v and %v, want a minute and %v", limit, only, want)
	}
}

func TestRecordsReadsEachLine(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	if got := Records(t, filepath.Join(dir, "none")); got != nil {
		t.Errorf("no file: got %v, want none", got)
	}
	fixture.WriteFiles(t, dir, map[string]string{"log": "{\"msg\":\"a\"}\n{\"msg\":\"b\"}\n"})
	if got := Records(t, filepath.Join(dir, "log")); !reflect.DeepEqual(got, []map[string]any{{"msg": "a"}, {"msg": "b"}}) {
		t.Errorf("got %v, want the two records", got)
	}
}

func TestSmallHelpers(t *testing.T) {
	t.Parallel()
	if got := NamesOf([]lang.Unit{{Test: "a"}, {Test: "b"}}); !slices.Equal(got, []string{"a", "b"}) {
		t.Errorf("NamesOf: got %q", got)
	}
	want := lang.Bindings{"calc.toy": {"add": {{Name: "x.F", Path: "p"}}}}
	if got := Bound("p"); !reflect.DeepEqual(got, want) {
		t.Errorf("Bound: got %v, want %v", got, want)
	}
	select {
	case <-FireNow(time.Hour):
	default:
		t.Error("FireNow has not fired")
	}
}
