package check

import (
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/base"
	"github.com/s0enke/todd/internal/domainevent"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
)

// When the upstream base under the last green moved (a pull), a deny that
// names the files changed since names those upstream delivered, and the
// check emits them in an event (#1254).
func TestCheckTestNamesUpstreamMoved(t *testing.T) {
	t.Setenv("TODD_TEST_TIMEOUT", "60s")
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	calc := "add() {\n\techo $(($1 + $2))\n}\n"
	green := ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\n"
	files := map[string]string{"calc.toy": calc, "calc_test.toy": green}
	origin := fixture.Committed(t, files)
	root := filepath.Join(t.TempDir(), "clone")
	fixture.Git(t, origin, "clone", "-q", origin, root)
	r, _ := base.Next(toy.Toy{}, base.Record{}, files, base.Step{Allowed: true, Green: true, Judged: true})
	r.Base = fixture.Git(t, root, "rev-parse", "HEAD")
	if err := base.Save(root, r); err != nil {
		t.Fatal(err)
	}
	fixture.WriteFile(t, filepath.Join(origin, "calc.toy"), calc+"sub() {\n\techo $(($1 - $2))\n}\n")
	fixture.Git(t, origin, "commit", "-q", "-am", "upstream")
	fixture.Git(t, root, "pull", "-q", "--ff-only")
	fixture.WriteFile(t, filepath.Join(root, "calc_test.toy"), strings.Replace(green, "= 5", "= 9", 1))
	content := green + "test_add_zero() {\n\t[ \"$(add 2 0)\" = 2 ]\n}\n"
	conf := runner.LoadConfig()
	heard := hear(&conf)

	got := checkTest(runwire.Broker, runwire.Kept, git.Adapter{}, toy.Toy{}, conf, root, "calc_test.toy", content)

	want := ". Changed since the last green (also by git: merge, checkout): calc.toy, calc_test.toy; delivered by upstream: calc.toy"
	if got.Cause != "test-passes" || !strings.HasSuffix(got.Reason, want) {
		t.Errorf("got %s %q (reason %q), want test-passes ending %q", got.Verdict, got.Cause, got.Reason, want)
	}
	moved := []domainevent.LastGreenUpstreamMoved{{Old: r.Base, New: fixture.Git(t, root, "rev-parse", "HEAD"), Files: []string{"calc.toy"}}}
	if got := eventsOf[domainevent.LastGreenUpstreamMoved](heard); !reflect.DeepEqual(got, moved) {
		t.Errorf("got the upstream moves %+v, want %+v", got, moved)
	}
}
