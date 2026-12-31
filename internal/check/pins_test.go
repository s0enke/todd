package check

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
)

// Result prints a green project's result as JSON on stdout (#654): the
// tests run in a shadow copy, with the project root as TODD_ROOT, which
// only the root has .git in (#287).
func TestResultGreen(t *testing.T) {
	t.Setenv("TODD_EXEC", `test -d "$TODD_ROOT/.git" &&`)
	root := fixture.Committed(t, map[string]string{
		"calc.toy":      "add() {\n\techo $(($1 + $2))\n}\n",
		"calc_test.toy": ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\n",
	})
	out, err := os.Create(filepath.Join(t.TempDir(), "stdout"))
	if err != nil {
		t.Fatal(err)
	}
	stdout := os.Stdout
	os.Stdout = out
	defer func() { os.Stdout = stdout }()

	if problem := Result(git.Adapter{}, toy.Toy{}, runner.LoadConfig(), root); problem != "" {
		t.Fatal(problem)
	}

	b, err := os.ReadFile(out.Name())
	var got map[string]string
	if err != nil || json.Unmarshal(b, &got) != nil || len(got) != 2 || got["result"] != "green" || got["cause"] != "" {
		t.Errorf("stdout %q (%v), want {\"result\":\"green\",\"cause\":\"\"}", b, err)
	}
}

// A test edit that only adds a test goes on to the check of what the new
// test detects (#654): test_sub detects sub's mutants, which no test did.
// One the refactor check denies stays denied, though it only adds a test:
// the run of the tests before the edit fails (the exec prefix fails every
// plain test run of a tree without test_sub).
func TestTestEditAddingATest(t *testing.T) {
	t.Setenv("TODD_TEST_TIMEOUT", "60s")
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	run := filepath.Join(t.TempDir(), "run.sh")
	fixture.WriteFile(t, run, toy.Toy{}.TestCommand(0)[2])
	prefix := filepath.Join(t.TempDir(), "prefix.sh")
	fixture.WriteFile(t, prefix, "#!/bin/sh\nif [ \"$3\" = \"$(cat "+run+")\" ]; then grep -q test_sub calc_test.toy || exit 3; fi\nexec \"$@\"\n")
	if err := os.Chmod(prefix, 0o755); err != nil {
		t.Fatal(err)
	}
	sub := "test_sub() {\n\t[ \"$(sub 3 2)\" = 1 ]\n}\n"
	old := ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\n"
	for _, c := range []struct {
		name, prefix, verdict, cause string
	}{
		{"its tests ran before", "", "allow", "test-added"},
		{"its tests failed to run before", prefix, "deny", "todd-error"},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Setenv("TODD_EXEC", c.prefix)
			root := fixture.Committed(t, map[string]string{
				"calc.toy":      "add() {\n\techo $(($1 + $2))\n}\nsub() {\n\techo $(($1 - $2))\n}\n",
				"calc_test.toy": old,
			})
			// Not committed: the tree is not clean, so no map of HEAD is
			// saved first (#259), which the prefix would fail as well.
			fixture.WriteFile(t, filepath.Join(root, "other_test.toy"), "")

			got := Check(runwire.Broker, runwire.Kept, git.Adapter{}, toy.Toy{}, runner.LoadConfig(), root, "calc_test.toy", old+sub)

			if got.Verdict != c.verdict || got.Cause != c.cause {
				t.Errorf("got %+v, want %s %s", got, c.verdict, c.cause)
			}
		})
	}
}
