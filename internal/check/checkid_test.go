package check

import (
	"path/filepath"
	"reflect"
	"testing"

	"github.com/s0enke/todd/internal/base"
	"github.com/s0enke/todd/internal/domainevent"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
)

// The events of one check have the same check id as their origin: a reader
// of the metrics file joins its lines by it (#891, #1591, #2362).
func TestLinesOfACheckShareItsCheckID(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir()) // os.UserCacheDir on macOS
	t.Setenv("TODD_TEST_TIMEOUT", "60s")
	tests := ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\n"
	root := fixture.Committed(t, map[string]string{"calc.toy": "add() {\n\techo $(($1 + $2))\n}\n", "calc_test.toy": tests})
	l := fingerprinted{} // with an outcome store: the check looks up in it
	conf := runner.LoadConfig()
	conf.Cache = filepath.Join(t.TempDir(), "outcomes")
	base.EnsureMap(runwire.Kept, git.Adapter{}, l, runner.ForEdit(git.Adapter{}, conf, l, root), root)
	heard := hear(&conf)

	v := Check(runwire.Broker, runwire.Kept, git.Adapter{}, l, conf, root, "calc_test.toy", tests+"test_more() {\n\t[ \"$(add 2 3)\" = 6 ]\n}\n")

	ids := map[reflect.Type][]string{}
	for _, h := range heard.Heard() {
		kind := reflect.TypeOf(h.Event)
		ids[kind] = append(ids[kind], h.Of.CheckID)
	}
	ended := ids[reflect.TypeFor[domainevent.CheckEnded]()]
	if v.Cause != "red" || len(ended) != 1 || ended[0] == "" {
		t.Fatalf("verdict %+v, check ids %q of the end; want red and one id", v, ended)
	}
	for _, kind := range []reflect.Type{
		reflect.TypeFor[domainevent.CheckStarted](),
		reflect.TypeFor[domainevent.StoreLookupsCounted](),
		reflect.TypeFor[domainevent.CheckStoppedAtRed](),
	} {
		if got := ids[kind]; len(got) != 1 || got[0] != ended[0] {
			t.Errorf("check ids %q of %v, want %q once", got, kind, ended[0])
		}
	}
}
