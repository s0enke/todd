package plain

import (
	"os"
	"reflect"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
)

// The plain adapter on a real run of toy, with no kept map and no store
// (#1729): the answer is that of the files in dir at each question, and the
// user's cache directory stays empty.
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
	p := Maps{L: toy.Toy{}, C: runner.LoadConfig(), Dir: dir}
	ask := func(name string, only, want []lang.Unit) {
		t.Helper()
		a := p.Units("", nil, only)
		for i := range a.Ran {
			a.Ran[i].Elapsed, a.Ran[i].Read = 0, nil // a timing, and toy's own tests' business
		}
		if a.Problem != "" || a.TimedOut || !reflect.DeepEqual(a.Ran, want) || !reflect.DeepEqual(a.Map.Units, want) {
			t.Errorf("%s: got %+v, want %+v run and in the map", name, a, want)
		}
	}

	ask("every unit", nil, []lang.Unit{unit("test_add", 3, false), unit("test_sub", 6, true)})
	ask("one unit", []lang.Unit{{Package: ".", Test: "test_add"}}, []lang.Unit{unit("test_add", 3, false)})
	fixture.WriteFiles(t, dir, map[string]string{"calc.toy": "add() {\n\techo $(($1 - $2))\n}\n"})
	ask("every unit of the changed files", nil, []lang.Unit{unit("test_add", 3, true), unit("test_sub", 6, false)})

	kept, err := os.ReadDir(cache)
	if err != nil || len(kept) > 0 {
		t.Errorf("the cache directory holds %v (%v), want nothing", kept, err)
	}
}
