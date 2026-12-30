package todd_test

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// End-to-end tests on the toy adapter (#789): the hook, the CLI and `todd
// result` through the real todd binary, on a temp git repo with a toy
// project (toy.mod). The helpers are e2e_test.go's.

const toyAdd = "add() {\n\techo $(($1 + $2))\n}\n"

// toyAddTest is a toy test of add whose assertion is cond.
func toyAddTest(cond string) string {
	return ". ./calc.toy\ntest_add() {\n\t" + cond + "\n}\n"
}

// The hook judges a toy project through the binary (#770), as a Go one: a
// production edit on a green tree that breaks its test is denied.
func TestProdEditDeniedWhileAllTestsPass(t *testing.T) {
	t.Parallel()
	dir := toyFixture(t, map[string]string{
		"toy.mod":       "",
		"calc.toy":      "add() {\n\techo $(($1 + $2))\n}\n",
		"calc_test.toy": ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\n",
	})

	stdout, code := hookPre(t, dir, testEditPayload(dir, "calc.toy", "$1 + $2", "$1 - $2"))

	if code != 0 {
		t.Fatalf("exit code = %d, want 0", code)
	}
	wantCause(t, stdout, "refactor-breaks-tests")
}

// A production edit on red that adds code no test demands is denied through
// the hook (#139). The scenarios are in the corpus (over-implemented/*).
func TestOverImplementedEditDeniedThroughHook(t *testing.T) {
	t.Parallel()
	dir := toyFixture(t, map[string]string{
		"toy.mod":       "",
		"calc.toy":      "sub() {\n\techo 7\n}\n",
		"calc_test.toy": ". ./calc.toy\ntest_sub() {\n\t[ \"$(sub 5 3)\" = 2 ]\n}\n",
	})

	stdout, code := hookPre(t, dir, testEditPayload(dir, "calc.toy",
		"\techo 7",
		"\t[ \"$1\" -lt 0 ] && echo 0 && return\n\techo $(($1 - $2))"),
		"TODD_TEST_TIMEOUT=60s")

	if code != 0 {
		t.Fatalf("exit code = %d, want 0", code)
	}
	wantCause(t, stdout, "over-implemented")
}

// seeTree makes the toy tree in dir one that todd has seen: the hook judges an
// edit that changes nothing, with env, so a start is made here and none at the
// next edit (#1700).
func seeTree(t *testing.T, dir string, env ...string) {
	t.Helper()
	stdout, code := hookPre(t, dir, testEditPayload(dir, "calc.toy", "add() {\n", "add() {\n"), env...)
	if code != 0 || strings.Contains(stdout, `"deny"`) {
		t.Fatalf("exit code = %d, stdout %q, want an allow", code, stdout)
	}
}

// Amber: tests fail, but not on an assertion. A test file that does not
// build lets a production edit pass through (#76). The other amber cases
// are unit tests: judge TestTransition, toy TestParse (#139).
func TestProdEditAllowedWhileAmber(t *testing.T) {
	t.Parallel()
	dir := toyFixture(t, map[string]string{
		"toy.mod":       "",
		"calc.toy":      toyAdd,
		"calc_test.toy": ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n",
	})
	seeTree(t, dir)

	stdout, code := hookPre(t, dir, testEditPayload(dir, "calc.toy", "$1 + $2", "$1 - $2"))

	if code != 0 {
		t.Fatalf("exit code = %d, want 0", code)
	}
	wantAllow(t, stdout, "todd allow · tests now: AMBER (the code does not build)"+
		"\nnext: if a new test waits for this code, add only a stub that builds, so that the test fails on an assertion. Then write the real code."+
		"\nIf this is a refactor and no test file changed, finish the change: a stub would break passing tests."+
		"\nA production edit from amber straight to green is denied, unless the test files are those of the last green.")
}

// A test edit is checked in a shadow copy: it must lead to red.
func TestTestEditThroughHook(t *testing.T) {
	t.Parallel()
	green := toyAddTest(`[ "$(add 2 3)" = 5 ]`)
	cases := []struct {
		name, old, new, want string // want "todd allow · ..." = allow hint, else deny cause
	}{
		{"ends green, no mutant lost", `= 5 ]`, `-eq 5 ]`, "todd allow · tests now: GREEN (no detection was lost)"},
		{"ends green, a mutant lost", "\t[ \"$(add 2 3)\" = 5 ]", "\treturn 0\n\t[ \"$(add 2 3)\" = 5 ]", "test-weakened"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			dir := toyFixture(t, map[string]string{"toy.mod": "", "calc.toy": toyAdd, "calc_test.toy": green})
			seeTree(t, dir)

			stdout, code := hookPre(t, dir, testEditPayload(dir, "calc_test.toy", c.old, c.new))

			if strings.HasPrefix(c.want, "todd allow · ") {
				if code != 0 {
					t.Fatalf("exit code = %d, want 0", code)
				}
				wantAllow(t, stdout, c.want)
			} else {
				wantCause(t, stdout, c.want)
			}
			if b, _ := os.ReadFile(filepath.Join(dir, "calc_test.toy")); string(b) != green {
				t.Errorf("the check changed the working tree:\n%s", b)
			}
		})
	}
}

// TODD_EXEC is put in front of the test command (e.g. docker compose run).
func TestExecPrefixWrapsTheTestCommand(t *testing.T) {
	t.Parallel()
	// Fails on an assertion only when the prefix set the env var.
	dir := toyFixture(t, map[string]string{
		"toy.mod":       "",
		"calc.toy":      toyAdd,
		"calc_test.toy": toyAddTest(`[ "$VIA_PREFIX" != 1 ] || [ "$(add 2 3)" = 6 ]`),
	})
	seeTree(t, dir, "TODD_EXEC=env VIA_PREFIX=1")

	t.Run("prefix is used", func(t *testing.T) {
		stdout, code := hookPre(t, dir, testEditPayload(dir, "calc.toy", "$1 + $2", "$1 - $2"), "TODD_EXEC=env VIA_PREFIX=1")
		if code != 0 {
			t.Fatalf("exit code = %d, want 0", code)
		}
		wantAllow(t, stdout, "todd allow · tests now: RED (red phase: a test still fails; make it pass next)") // the prefix made the test red
	})
}

// todd result prints the test result of a project, classified as the hooks
// do, without touching the project. The classes are toy's TestParse's.
func TestResultPrintsTheClassifiedResult(t *testing.T) {
	t.Parallel()
	for _, c := range []struct{ name, testFile, result, cause string }{
		{"green", toyAddTest(`[ "$(add 2 3)" = 5 ]`), "green", ""},
	} {
		t.Run(c.name, func(t *testing.T) {
			dir := toyFixture(t, map[string]string{"toy.mod": "", "calc.toy": toyAdd, "calc_test.toy": c.testFile})

			stdout, stderr, code := toddResult(t, dir)

			if code != 0 {
				t.Fatalf("exit %d, stderr %q", code, stderr)
			}
			wantResult(t, stdout, c.result, c.cause)
			status := exec.Command("git", "status", "--porcelain", "--ignored")
			status.Dir = dir
			if out, err := status.Output(); err != nil || len(out) != 0 {
				t.Errorf("project changed (%v):\n%s", err, out)
			}
		})
	}
}

// todd check judges one proposed file change, harness-free: the new content
// comes on stdin, the verdict goes to stdout as JSON. todd has no record of
// the tree, so it makes a start and names its result (#1700).
func TestCheckJudgesOneFileChange(t *testing.T) {
	t.Parallel()
	green, red := toyAddTest(`[ "$(add 2 3)" = 5 ]`), toyAddTest(`[ "$(add 2 3)" = 6 ]`)
	for _, c := range []struct {
		name, testFile, file, content, verdict, cause, after, start string // after: the tests' result after an allow (#173)
	}{
		{"test ends green from red", red, "calc_test.toy", green, "allow", "refactor", "green", "red"},
		{"code breaks a passing test", green, "calc.toy", "add() {\n\techo 0\n}\n", "deny", "refactor-breaks-tests", "", "green"},
	} {
		t.Run(c.name, func(t *testing.T) {
			dir := toyFixture(t, map[string]string{"toy.mod": "", "calc.toy": toyAdd, "calc_test.toy": c.testFile})

			stdout, code := toddExec(t, dir, c.content, nil, "check", dir, c.file)

			if code != 0 {
				t.Fatalf("exit %d, stdout %q", code, stdout)
			}
			var got struct{ Verdict, Cause, Reason, After, Start string }
			dec := json.NewDecoder(strings.NewReader(stdout))
			dec.DisallowUnknownFields()
			if err := dec.Decode(&got); err != nil || dec.More() {
				t.Fatalf("stdout is not one verdict object (%v): %q", err, stdout)
			}
			if got.Verdict != c.verdict || got.Cause != c.cause || got.After != c.after || got.Start != c.start {
				t.Errorf("got %s %q after %q with start %q, want %s %q after %q with start %q", got.Verdict, got.Cause, got.After, got.Start, c.verdict, c.cause, c.after, c.start)
			}
			if got.Verdict == "deny" && got.Reason == "" {
				t.Error("deny without reason")
			}
			status := exec.Command("git", "status", "--porcelain", "--ignored")
			status.Dir = dir
			if out, err := status.Output(); err != nil || len(out) != 0 {
				t.Errorf("project changed (%v):\n%s", err, out)
			}
		})
	}
}

// todd check-tree judges a checkpoint (#276): the working tree against a
// base tree-ish. The verdict goes to stdout as JSON, the exit code says
// allow (0), deny (1) or todd's own error (2).
func TestCheckTreeJudgesTheWorkingTree(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		name, testFile, base, verdict, cause string
		code                                 int
		env                                  []string
	}{
		{"tree red", toyAddTest(`[ "$(add 2 3)" = 6 ]`), "HEAD", "deny", "red", 1, nil},
	} {
		t.Run(c.name, func(t *testing.T) {
			dir := toyFixture(t, map[string]string{"toy.mod": "", "calc.toy": toyAdd, "calc_test.toy": toyAddTest(`[ "$(add 2 3)" = 5 ]`)})
			write(t, filepath.Join(dir, "calc_test.toy"), c.testFile) // red in the working tree: a committed failure is pre-existing (#561)

			stdout, code := toddExec(t, dir, "", c.env, "check-tree", c.base)

			var got struct{ Verdict, Cause, Reason, After string }
			dec := json.NewDecoder(strings.NewReader(stdout))
			dec.DisallowUnknownFields()
			if err := dec.Decode(&got); err != nil || dec.More() {
				t.Fatalf("exit %d, stdout is not one verdict object (%v): %q", code, err, stdout)
			}
			if code != c.code || got.Verdict != c.verdict || got.Cause != c.cause {
				t.Errorf("got exit %d %s %q, want exit %d %s %q", code, got.Verdict, got.Cause, c.code, c.verdict, c.cause)
			}
		})
	}
}

// todd check-tree <base> <tree-ish> judges that tree, e.g. the staged one for
// a pre-commit hook (#280): not the unstaged edits. The exec prefix still
// sees the project root, and the project stays as it was.
func TestCheckTreeJudgesTheStagedTree(t *testing.T) {
	t.Parallel()
	test := toyAddTest(`[ "$(add 2 3)" = 5 ]`)
	dir := toyFixture(t, map[string]string{"toy.mod": "", "calc.toy": toyAdd, "calc_test.toy": test})
	write(t, filepath.Join(dir, "calc_test.toy"), strings.Replace(test, "= 5", "= 6", 1))
	git(t, dir, "add", "calc_test.toy")                 // staged: red
	write(t, filepath.Join(dir, "calc_test.toy"), test) // unstaged: green again
	writeTree := exec.Command("git", "write-tree")
	writeTree.Dir = dir
	tree, err := writeTree.Output()
	if err != nil {
		t.Fatal(err)
	}

	stdout, code := toddExec(t, dir, "", []string{`TODD_EXEC=test -d "$TODD_ROOT/.git" &&`}, "check-tree", "HEAD", strings.TrimSpace(string(tree)))

	var got struct{ Verdict, Cause, Reason string }
	if err := json.Unmarshal([]byte(stdout), &got); err != nil || code != 1 || got.Verdict != "deny" || got.Cause != "red" {
		t.Errorf("got exit %d %s %q (%s, %v), want exit 1 deny red", code, got.Verdict, got.Cause, got.Reason, err)
	}
	status := exec.Command("git", "status", "--porcelain")
	status.Dir = dir
	if out, err := status.Output(); err != nil || string(out) != "MM calc_test.toy\n" {
		t.Errorf("project changed (%v):\n%s", err, out)
	}
}
