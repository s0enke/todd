package check

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/base"
	"github.com/s0enke/todd/internal/cycle"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
	"github.com/s0enke/todd/internal/vcs"
)

const (
	sumCode     = "add() {\n\techo $(($1 + $2))\n}\n"
	sumTest     = ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\n"
	excludedGen = "#toy:build ignore\ngen() {\n\techo 1\n}\n"
)

// greenAt is a project whose last green is files.
func greenAt(t *testing.T, files map[string]string) (root string) {
	t.Helper()
	t.Setenv("TODD_TEST_TIMEOUT", "60s")
	t.Setenv("TODD_EXEC", "")
	t.Setenv("HOME", t.TempDir()) // os.UserCacheDir ignores XDG_CACHE_HOME on macOS
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	root = fixture.Committed(t, files)
	last, _ := base.Next(toy.Toy{}, base.Record{}, files, base.Step{Allowed: true, Green: true, Judged: true})
	if err := base.Save(root, last); err != nil {
		t.Fatal(err)
	}
	return root
}

// checked is the verdict on the edit of file to content.
func checked(l lang.Language, root, file, content string) judge.Verdict {
	return Check(runwire.Broker, runwire.Kept, git.Adapter{}, l, runner.LoadConfig(), root, file, content)
}

// The edit that makes a red test pass is allowed while a file that no build
// compiles is new (#2201, Q158): no test can run its lines.
func TestImplementationBesideANewExcludedFile(t *testing.T) {
	const double = "double() {\n\techo $(($1 + 2))\n}\n"
	root := greenAt(t, map[string]string{"calc.toy": sumCode + double, "calc_test.toy": sumTest + "test_double() {\n\t[ \"$(double 2)\" = 4 ]\n}\n"})
	fixture.WriteFile(t, filepath.Join(root, "calc_test.toy"), sumTest+"test_double() {\n\t[ \"$(double 4)\" = 8 ]\n}\n")
	fixture.WriteFile(t, filepath.Join(root, "gen/gen.toy"), excludedGen)

	v := checked(toy.Toy{}, root, "calc.toy", sumCode+strings.Replace(double, "$1 + 2", "$1 * 2", 1))

	if v.Verdict != "allow" || v.Cause != "red" {
		t.Errorf("got %+v, want allow red", v)
	}
}

// genNamed is toy whose PackagesOf gives gen/gen.toy the name then while the
// file is excluded, and now while it is not; absent leaves it out.
type genNamed struct {
	toy.Toy
	then, now string
}

const absent = "absent"

func (g genNamed) PackagesOf(stdout []byte, files []string) (map[string]string, error) {
	names, err := g.Toy.PackagesOf(stdout, files)
	for _, f := range files {
		if f != "gen/gen.toy" {
			continue
		}
		name := g.then
		if _, built := names[f]; built {
			name = g.now
		}
		names[f] = name
		if name == absent {
			delete(names, f)
		}
	}
	return names, err
}

// A file that the tests could not run at the last green, and now can, is new
// code (#2201, Q158): the edit that deletes only the build tag of an untested
// file is denied for the lines that it did not change. A name that the
// language does not know says nothing, unless the file has one now.
func TestTagOfAnUntestedFileIsDeleted(t *testing.T) {
	for _, tc := range []struct {
		then, now string
		joined    bool
	}{
		{absent, "gen", true},
		{"", "gen", true},
		{absent, "", true},
		{"", "", false},
		{"gen", "gen", false},
	} {
		t.Run(tc.then+" to "+tc.now, func(t *testing.T) {
			root := greenAt(t, map[string]string{"calc.toy": sumCode, "calc_test.toy": sumTest, "gen/gen.toy": excludedGen})

			v := checked(genNamed{then: tc.then, now: tc.now}, root, "gen/gen.toy", strings.TrimPrefix(excludedGen, "#toy:build ignore\n"))

			if joined := v.Cause == "untested-change" && strings.Contains(v.Reason, "gen/gen.toy:2"); joined != tc.joined || !joined && v.Cause != "refactor" {
				t.Errorf("got %+v, want the whole file as new code: %v", v, tc.joined)
			}
		})
	}
}

// tagImported is toy whose Shape has the build tag as an import, as cgo's
// import "C" keeps a Go file out of a build without cgo.
type tagImported struct{ toy.Toy }

func (l tagImported) Shape(src []byte) (lang.Shape, error) {
	s, err := l.Toy.Shape(src)
	if rest, ok := strings.CutPrefix(s.Skeleton, "#toy:build ignore\n"); ok {
		s.Skeleton, s.Imports = rest, "#toy:build ignore\n"
	}
	return s, err
}

// The file joins the build also by an edit of its imports.
func TestImportThatExcludedAFileIsDeleted(t *testing.T) {
	root := greenAt(t, map[string]string{"calc.toy": sumCode, "calc_test.toy": sumTest, "gen/gen.toy": excludedGen})

	v := checked(tagImported{}, root, "gen/gen.toy", strings.TrimPrefix(excludedGen, "#toy:build ignore\n"))

	if v.Cause != "untested-change" || !strings.Contains(v.Reason, "gen/gen.toy:2") {
		t.Errorf("got %+v, want deny untested-change for the whole file", v)
	}
}

// excludedUnread is toy whose PackagesOf cannot read the listing of a tree
// where gen/gen.toy is excluded.
type excludedUnread struct{ toy.Toy }

func (l excludedUnread) DepsCommand() []string {
	return append([]string{"sh", "-c", `grep -qxF '#toy:build ignore' gen/gen.toy && echo unread; exec "$@"`, "sh"}, l.Toy.DepsCommand()...)
}

func (l excludedUnread) PackagesOf(stdout []byte, files []string) (map[string]string, error) {
	if strings.HasPrefix(string(stdout), "unread\n") {
		return nil, errors.New("no JSON at the last green")
	}
	return l.Toy.PackagesOf(stdout, files)
}

// A listing of the last green that todd cannot read is a todd-error with its
// command and its message (Q104).
func TestLastGreenWhoseListingIsUnread(t *testing.T) {
	root := greenAt(t, map[string]string{"calc.toy": sumCode, "calc_test.toy": sumTest, "gen/gen.toy": excludedGen})

	v := checked(excludedUnread{}, root, "gen/gen.toy", strings.TrimPrefix(excludedGen, "#toy:build ignore\n"))

	if v.Verdict != "deny" || v.Cause != "todd-error" || !strings.Contains(v.Reason, "no JSON at the last green") || !strings.Contains(v.Reason, strings.Join(excludedUnread{}.DepsCommand(), " ")) {
		t.Errorf("got %+v, want todd-error with the command and the message of the listing", v)
	}
}

// readsAll is toy that lists with argv and reads any output.
type readsAll struct {
	toy.Toy
	argv []string
}

func (l readsAll) DepsCommand() []string { return l.argv }

func (readsAll) PackagesOf([]byte, []string) (map[string]string, error) {
	return map[string]string{"calc.toy": "."}, nil
}

// A listing that did not end well is a problem, also if its output reads
// (Q104).
func TestPackagesInAFailedListing(t *testing.T) {
	atOnce := func(time.Duration) <-chan time.Time { // the limit fires at once
		ch := make(chan time.Time)
		close(ch)
		return ch
	}
	for name, tc := range map[string]struct {
		argv  []string
		after func(time.Duration) <-chan time.Time
		want  string // "" for no problem
	}{
		"ends well":              {[]string{"echo", "part"}, nil, ""},
		"fails after its output": {[]string{"sh", "-c", "echo part; exit 3"}, nil, "exit 3, timed out false, <nil>"},
		"fails with no output":   {[]string{"sh", "-c", "echo lost >&2; exit 3"}, nil, "exit 0, timed out false, test command failed (exit 3): lost"},
		"timed out":              {[]string{"sleep", "30"}, atOnce, "exit 0, timed out true, <nil>"},
	} {
		t.Run(name, func(t *testing.T) {
			c := runner.Config{TestTimeout: time.Minute}
			c.After = tc.after

			names, problem := packagesIn(readsAll{argv: tc.argv}, c, t.TempDir(), []string{"calc.toy"})

			if (problem == "") != (tc.want == "") || !strings.Contains(problem, tc.want) || (names == nil) != (tc.want != "") {
				t.Errorf("got %v and the problem %q, want the problem %q", names, problem, tc.want)
			}
		})
	}
}

// unreadBase is a base that has calc.toy with another skeleton, and that
// cannot read the other changed file.
type unreadBase struct{}

func (unreadBase) File(_ vcs.VCS, _, file string) ([]byte, error) {
	if file == "calc.toy" {
		return []byte("x=1\n" + sumCode), nil
	}
	return nil, errors.New("lost object")
}

func (unreadBase) ChangedBy(vcs.VCS, string) []string { return []string{"calc.toy", "other.toy"} }

// A tree that todd cannot copy, of the edit or of the last green, is a
// problem: todd does not know which files the tests can run (Q104).
func TestGatedWithoutACopyOfATree(t *testing.T) {
	root := greenAt(t, map[string]string{"calc.toy": sumCode, "calc_test.toy": sumTest})
	if err := os.Symlink(t.TempDir(), filepath.Join(root, "linked")); err != nil {
		t.Fatal(err)
	}
	c := runner.LoadConfig()
	files := map[string]string{"calc.toy": sumCode}

	if _, _, problem := gated(git.Adapter{}, toy.Toy{}, c, root, "linked/x.toy", sumCode, cycle.Rev("HEAD"), files); !strings.Contains(problem, "todd could not write the shadow copy") {
		t.Errorf("the tree of the edit: got the problem %q, want that of the copy", problem)
	}
	if _, _, problem := gated(git.Adapter{}, toy.Toy{}, c, root, "calc.toy", sumCode, unreadBase{}, files); !strings.Contains(problem, "lost object") {
		t.Errorf("the tree of the last green: got the problem %q, want that of the copy", problem)
	}
}

// An edit inside a function starts no listing of the last green: such an edit
// adds no file to the build. The map of the first edit is kept, so the second
// one has no other reason to list its last green.
func TestEditInAFunctionListsNoLastGreen(t *testing.T) {
	root := greenAt(t, map[string]string{"calc.toy": sumCode, "calc_test.toy": sumTest})
	l := treeLogged{log: filepath.Join(t.TempDir(), "listings")}
	first := strings.Replace(sumCode, "$1 + $2", "$2 + $1", 1)
	if v := checked(l, root, "calc.toy", first); v.Cause != "refactor" {
		t.Fatalf("got %+v, want allow refactor", v)
	}
	fixture.WriteFile(t, filepath.Join(root, "calc.toy"), first)
	before := l.listed(first, sumTest)

	if v := checked(l, root, "calc.toy", "add() {\n\techo \"$(($2 + $1))\"\n}\n"); v.Cause != "refactor" {
		t.Fatalf("got %+v, want allow refactor", v)
	}

	if n := l.listed(first, sumTest); n != before {
		t.Errorf("%d listings of the last green, want %d as before the edit", n, before)
	}
}

// The gate cannot tell which files the tests can run if it cannot read the
// listing: a todd-error with its command and its message (Q104).
func TestGateWhoseListingIsUnread(t *testing.T) {
	root := greenAt(t, map[string]string{"calc.toy": sumCode, "calc_test.toy": sumTest})

	v := checked(nameless{}, root, "calc.toy", strings.Replace(sumCode, "$1 + $2", "$2 + $1", 1))

	if v.Verdict != "deny" || v.Cause != "todd-error" || !strings.Contains(v.Reason, "no JSON") || !strings.Contains(v.Reason, strings.Join(nameless{}.DepsCommand(), " ")) {
		t.Errorf("got %+v, want todd-error with the command and the message of the listing", v)
	}
}
