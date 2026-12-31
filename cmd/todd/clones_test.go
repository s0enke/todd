package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
)

const cloneCalc = "add() {\n\techo $(($1 + $2))\n}\n"

// twoClones are the clones a and b of one toy repository with two tests, each
// of its own file, in a new cache dir. mapped gives the coverage runs since its
// last call: the tests that each one asked for, "all" for every one.
func twoClones(t *testing.T) (a, b string, mapped func() []string) {
	t.Helper()
	t.Setenv("TODD_METRICS", "")
	t.Setenv("TODD_TEST_TIMEOUT", "60s")
	t.Setenv("TODD_MUTATION_TIMEOUT", "60s")
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir()) // macOS: UserCacheDir ignores XDG_CACHE_HOME
	a = fixture.Committed(t, map[string]string{
		"toy.mod":        "",
		"calc.toy":       cloneCalc,
		"calc_test.toy":  ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\n",
		"other.toy":      "twice() {\n\techo $(($1 * 2))\n}\n",
		"other_test.toy": ". ./other.toy\ntest_twice() {\n\t[ \"$(twice 4)\" = 8 ]\n}\n",
	})
	b = filepath.Join(t.TempDir(), "b")
	cloneGit(t, a, "clone", "-q", a, b)

	log := filepath.Join(t.TempDir(), "runs.log")
	prefix := filepath.Join(t.TempDir(), "prefix.sh")
	fixture.WriteFile(t, prefix, `#!/bin/sh
case "$3" in
toy_trace=1*) (shift 4; [ $# = 0 ] && echo all || echo "$*") >> `+log+` ;;
esac
exec "$@"
`)
	if err := os.Chmod(prefix, 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("TODD_EXEC", prefix)
	return a, b, func() []string {
		t.Helper()
		b, err := os.ReadFile(log)
		if err != nil && !os.IsNotExist(err) {
			t.Fatal(err)
		}
		if err := os.RemoveAll(log); err != nil {
			t.Fatal(err)
		}
		return strings.Fields(string(b)) // a run for no test, which only builds, left an empty line
	}
}

// cloneGit runs git in dir and gives its output.
func cloneGit(t *testing.T, dir string, args ...string) string {
	t.Helper()
	out, err := exec.Command("git", append([]string{"-C", dir, "-c", "user.name=t", "-c", "user.email=t@t"}, args...)...).CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
	return strings.TrimSpace(string(out))
}

// cloneEdit checks the edit of file in the clone at root and, if todd allows
// it, writes it there. It gives the verdict and its cause.
func cloneEdit(t *testing.T, root, file, content string) string {
	t.Helper()
	out, _, _ := mainRun(t, root, tempFile(t, content), nil, "check", root, file)
	var got struct{ Verdict, Cause string }
	decode(t, out, &got)
	if got.Verdict == "allow" {
		fixture.WriteFile(t, filepath.Join(root, file), content)
	}
	return got.Verdict + " " + got.Cause
}

// cloneMaps are the files of the kept and the proven maps in the cache.
func cloneMaps(t *testing.T) (files []string) {
	t.Helper()
	cache, err := os.UserCacheDir()
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"map-*.json", "proven-*.json"} {
		found, err := filepath.Glob(filepath.Join(cache, "todd", "*", name))
		if err != nil {
			t.Fatal(err)
		}
		files = append(files, found...)
	}
	return files
}

// A checkpoint in B starts from the map that A made of the pulled commit too,
// and the cleanup of the copy of a staged tree leaves the shared maps (#2081).
func TestACheckpointSharesTheMapsOfTheClones(t *testing.T) {
	for name, tree := range map[string]func(b string) []string{
		"the working tree": func(string) []string { return nil },
		"a staged tree": func(b string) []string {
			cloneGit(t, b, "add", "calc.toy")
			return []string{cloneGit(t, b, "write-tree")}
		},
	} {
		t.Run(name, func(t *testing.T) {
			a, b, mapped := twoClones(t)
			if got := cloneEdit(t, a, "calc.toy", "add() {\n\techo $(($2 + $1))\n}\n"); !strings.HasPrefix(got, "allow") {
				t.Fatalf("the edit in the first clone: %s, want allow", got)
			}
			cloneGit(t, a, "commit", "-qam", "swap")
			cloneGit(t, b, "pull", "-q")
			fixture.WriteFile(t, filepath.Join(b, "calc.toy"), "add() {\n\tsum=$(($2 + $1))\n\techo $sum\n}\n")
			before := cloneMaps(t)
			if runs := mapped(); len(before) == 0 || !strings.Contains(strings.Join(runs, " "), "all") {
				t.Fatalf("the first clone mapped %q and kept %q, want all tests and a map, or the test shows nothing", runs, before)
			}

			out, _, _ := mainRun(t, b, tempFile(t, ""), nil, append([]string{"check-tree", "HEAD"}, tree(b)...)...)

			var got struct{ Verdict, Cause string }
			decode(t, out, &got)
			if got.Verdict != "allow" {
				t.Errorf("the checkpoint: %s %s, want allow", got.Verdict, got.Cause)
			}
			for _, run := range mapped() {
				if run != "test_add" {
					t.Errorf("the second clone mapped %q, want only test_add", run)
				}
			}
			for _, file := range before {
				if _, err := os.Stat(file); err != nil {
					t.Errorf("a map of the first clone is gone after the checkpoint: %v", err)
				}
			}
		})
	}
}

// The last green is no part of what the clones share (#2081): code that is
// green in A, with its test, is untested code in B, which has no such test.
func TestACloneIsJudgedAgainstItsOwnLastGreen(t *testing.T) {
	a, b, _ := twoClones(t)
	if got := cloneEdit(t, b, "other.toy", "twice() {\n\techo $((2 * $1))\n}\n"); !strings.HasPrefix(got, "allow") {
		t.Fatalf("the edit in the second clone: %s, want allow: its last green", got)
	}
	sub := cloneCalc + "sub() {\n\techo $(($1 - $2))\n}\n"
	for _, edit := range [][2]string{
		{"calc_test.toy", ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\ntest_sub() {\n\t[ \"$(sub 5 3)\" = 2 ] || { echo \"want 2\"; return 1; }\n}\n"},
		{"calc.toy", cloneCalc + "sub() {\n\techo 0\n}\n"},
		{"calc.toy", sub},
	} {
		if got := cloneEdit(t, a, edit[0], edit[1]); !strings.HasPrefix(got, "allow") {
			t.Fatalf("the edit of %s in the first clone: %s, want allow", edit[0], got)
		}
	}

	if got := cloneEdit(t, b, "calc.toy", sub); got != "deny untested-change" {
		t.Errorf("the same code in the second clone: %s, want deny untested-change", got)
	}
}

// The check of a Bash call in B starts from the map that A made of the pulled
// commit too (#2081).
func TestABashCallSharesTheMapsOfTheClones(t *testing.T) {
	a, b, mapped := twoClones(t)
	if got := cloneEdit(t, a, "calc.toy", "add() {\n\techo $(($2 + $1))\n}\n"); !strings.HasPrefix(got, "allow") {
		t.Fatalf("the edit in the first clone: %s, want allow", got)
	}
	cloneGit(t, a, "commit", "-qam", "swap")
	cloneGit(t, b, "pull", "-q")
	if runs := mapped(); !strings.Contains(strings.Join(runs, " "), "all") {
		t.Fatalf("the first clone mapped %q, want all tests, or the test shows nothing", runs)
	}

	change := "add() {\n\tsum=$(($2 + $1))\n\techo $sum\n}\n"
	out := bashCall(t, b, "PostToolUse", func() { fixture.WriteFile(t, filepath.Join(b, "calc.toy"), change) })

	if got, _ := os.ReadFile(filepath.Join(b, "calc.toy")); string(got) != change {
		t.Errorf("answer %q, calc.toy %q; want the change kept", out, got)
	}
	runs := mapped()
	for _, run := range runs {
		if run != "test_add" {
			t.Errorf("the second clone mapped %q, want only test_add", run)
		}
	}
	if len(runs) == 0 {
		t.Error("the second clone mapped nothing, want test_add")
	}
}

// A maps a new commit and B pulls it: the coverage runs of B ask only for the
// test that the map of A leaves stale (#2081).
func TestACloneMapsOnlyWhatTheMapOfAnotherLeavesStale(t *testing.T) {
	a, b, mapped := twoClones(t)
	if got := cloneEdit(t, a, "calc.toy", "add() {\n\techo $(($2 + $1))\n}\n"); !strings.HasPrefix(got, "allow") {
		t.Fatalf("the edit in the first clone: %s, want allow", got)
	}
	cloneGit(t, a, "commit", "-qam", "swap")
	cloneGit(t, b, "pull", "-q")
	if runs := mapped(); !strings.Contains(strings.Join(runs, " "), "all") {
		t.Fatalf("the first clone mapped %q, want all tests, or the test shows nothing", runs)
	}

	if got := cloneEdit(t, b, "calc.toy", "add() {\n\tsum=$(($2 + $1))\n\techo $sum\n}\n"); !strings.HasPrefix(got, "allow") {
		t.Fatalf("the edit in the second clone: %s, want allow", got)
	}

	for _, run := range mapped() {
		if run != "test_add" {
			t.Errorf("the second clone mapped %q, want only test_add", run)
		}
	}
}
