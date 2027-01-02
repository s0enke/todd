package plain

import (
	"os"
	"reflect"
	"testing"

	"github.com/s0enke/todd/internal/domainevent"
	"github.com/s0enke/todd/internal/domainevent/domaineventtest"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/testrun"
)

// The plain adapter on a real run of toy, with no kept map and no store
// (#1729): each question starts one run, the answer is that of the files in
// dir at that time, and the user's cache directory stays empty.
func TestPlainMapsOfARealRun(t *testing.T) {
	cache := t.TempDir()
	t.Setenv("XDG_CACHE_HOME", cache)
	t.Setenv("HOME", cache) // macOS: os.UserCacheDir does not read XDG_CACHE_HOME
	dir := t.TempDir()
	fixture.WriteFiles(t, dir, map[string]string{
		"calc.toy":      "add() {\n\techo $(($1 + $2))\n}\n",
		"calc_test.toy": ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\ntest_sub() {\n\t[ \"$(add 2 3)\" = -1 ]\n}\n",
	})
	unit := func(test string, line int, failed bool) lang.Unit {
		ran := []lang.Block{{File: "calc.toy", From: 2, To: 2}, {File: "calc_test.toy", From: line, To: line}}
		return lang.Unit{Package: ".", Test: test, Ran: ran, Failed: failed}
	}
	c := runner.LoadConfig()
	var heard domaineventtest.Memory
	c.Events = &heard
	p := Maps{L: toy.Toy{}, C: c, Dir: dir}
	runs := func() (n int) {
		for _, e := range heard.Events() {
			if _, ok := e.(domainevent.ToolRan); ok {
				n++
			}
		}
		return n
	}
	ask := func(name string, only, want []lang.Unit) {
		t.Helper()
		before := runs()
		a := p.Units("", nil, only)
		if n := runs() - before; n != 1 {
			t.Errorf("%s: %d tool runs, want 1", name, n)
		}
		for _, units := range [][]lang.Unit{a.Ran, a.Map.Units} {
			for i := range units {
				units[i].Elapsed, units[i].Read = 0, nil // a timing, and what toy's own tests pin
			}
		}
		if w := (testrun.MapA{Map: lang.CoverageMap{Units: want, Packages: map[string]string{".": "."}}, Ran: want}); !reflect.DeepEqual(a, w) {
			t.Errorf("%s: got %+v, want %+v", name, a, w)
		}
	}

	all := []lang.Unit{unit("test_add", 3, false), unit("test_sub", 6, true)}
	ask("every unit", nil, all)
	ask("every unit again", nil, all)
	ask("one unit", []lang.Unit{{Package: ".", Test: "test_add"}}, all[:1])
	fixture.WriteFiles(t, dir, map[string]string{"calc.toy": "add() {\n\techo $(($1 - $2))\n}\n"})
	ask("every unit of the changed files", nil, []lang.Unit{unit("test_add", 3, true), unit("test_sub", 6, false)})

	kept, err := os.ReadDir(cache)
	if err != nil || len(kept) > 0 {
		t.Errorf("the cache directory holds %v (%v), want nothing", kept, err)
	}
}
