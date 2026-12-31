package check

import (
	"errors"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/result"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
)

// nameless is toy whose PackagesOf cannot read the listing.
type nameless struct{ toy.Toy }

func (nameless) PackagesOf([]byte, []string) (map[string]string, error) {
	return nil, errors.New("no JSON")
}

const namelessTest = ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\n"

// mappedBesideNewPackage is a project with the map of HEAD, and then a new
// package gen, so a check asks which packages it can run.
func mappedBesideNewPackage(t *testing.T) (root string, c runner.Config) {
	t.Helper()
	t.Setenv("HOME", t.TempDir()) // os.UserCacheDir ignores XDG_CACHE_HOME on macOS
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	root = fixture.Committed(t, map[string]string{"calc.toy": "add() {\n\techo $(($1 + $2))\n}\n", "calc_test.toy": namelessTest})
	c = runner.LoadConfig()
	c.Base, c.TestTimeout = "HEAD", 10*time.Second
	if s, problem := result.BeforeOf(runwire.Kept, git.Adapter{}, toy.Toy{}, c, root, nil); problem != "" {
		t.Fatalf("%+v: %s", s, problem)
	}
	fixture.WriteFile(t, filepath.Join(root, "gen/gen.toy"), "#toy:build ignore\ngen() {\n\t:\n}\n")
	return root, c
}

// A red test edit beside a listing that fails is a todd-error with the
// message of the listing (#2201, Q104): the red result does not hide it.
func TestRedTestEditWhoseListingFails(t *testing.T) {
	root, c := mappedBesideNewPackage(t)

	v := checkTest(runwire.Broker, runwire.Kept, git.Adapter{}, nameless{}, c, root, "calc_test.toy", strings.Replace(namelessTest, "= 5", "= 6", 1))

	if v.Verdict != "deny" || v.Cause != "todd-error" || !strings.Contains(v.Reason, "no JSON") {
		t.Errorf("got %+v, want todd-error with the message of the listing", v)
	}
}

// The caller gets the problem of the base's listing, though the changed tests
// pass there.
func TestBaseGreenReturnsTheProblemOfTheListing(t *testing.T) {
	root, c := mappedBesideNewPackage(t)
	fixture.WriteFile(t, filepath.Join(root, "calc_test.toy"), namelessTest+"test_zero() {\n\t[ \"$(add 0 0)\" = 0 ]\n}\n")

	if _, problem := baseGreen(runwire.Kept, git.Adapter{}, nameless{}, c, root); !strings.Contains(problem, "no JSON") {
		t.Errorf("got the problem %q, want the message of the listing", problem)
	}
}
