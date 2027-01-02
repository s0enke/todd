package todd_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/cachedir"
	"github.com/s0enke/todd/internal/check"
	committed "github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/golang"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
	"github.com/s0enke/todd/internal/start"
)

// swapped is a module where only Do uses the import of calc.go: the package
// good, or the package bad with another answer.
func swapped(from string) map[string]string {
	return map[string]string{
		"go.mod":            "module example.com/m\n\ngo 1.24\n",
		"good/good.go":      "package good\n\nfunc F() int { return 1 }\n",
		"bad/bad.go":        "package bad\n\nfunc F() int { return 2 }\n",
		"calc/calc.go":      "package calc\n\nimport x \"example.com/m/" + from + "\"\n\nfunc Do() int { return x.F() }\n\nfunc Other() int { return 7 }\n",
		"calc/calc_test.go": "package calc\n\nimport \"testing\"\n\nfunc TestDo(t *testing.T) {\n\tif Do() != 1 {\n\t\tt.Fatal(\"want 1\")\n\t}\n}\n\nfunc TestOther(t *testing.T) {\n\tif Other() != 7 {\n\t\tt.Fatal(\"want 7\")\n\t}\n}\n",
	}
}

// startedUnits are the numbers of tests that the starts in the metrics file
// log ran, in order.
func startedUnits(t *testing.T, log string) []int {
	t.Helper()
	b, err := os.ReadFile(log)
	if err != nil {
		t.Fatal(err)
	}
	var units []int
	for text := range strings.Lines(string(b)) {
		var msg struct{ Msg string }
		if err := json.Unmarshal([]byte(text), &msg); err != nil {
			t.Fatal(err)
		}
		if msg.Msg != "start" {
			continue
		}
		var line struct{ Units int }
		if err := json.Unmarshal([]byte(text), &line); err != nil {
			t.Fatal(err)
		}
		units = append(units, line.Units)
	}
	return units
}

// A move of the tree swaps an import, and no line of a function changes. The
// test of the one function that uses the import fails, so the next start says
// red. If the package links the same packages as before, the start runs only
// that test, and not the test of the other function of the file (#2231). If it
// links another package, all its tests run (#2229).
func TestStartAfterAnImportSwap(t *testing.T) {
	t.Parallel()
	for name, tc := range map[string]struct {
		links string // calc/links.go
		units []int  // the tests that each start ran
	}{
		"the package links another package": {"package calc\n", []int{2, 2}},
		"the package links the same packages": {
			"package calc\n\nimport (\n\t_ \"example.com/m/bad\"\n\t_ \"example.com/m/good\"\n)\n", []int{2, 1},
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			files := swapped("good")
			files["calc/links.go"] = tc.links
			root := committed.Committed(t, files)
			t.Cleanup(func() { cachedir.Drop(root) }) // the record is in the user's cache: a parallel test cannot set HOME
			log := filepath.Join(t.TempDir(), "metrics")
			c := runner.ConfigFrom([]string{"TODD_TEST_TIMEOUT=60s", "TODD_EXEC=" + os.Getenv("TODD_EXEC"), "TODD_CACHE=" + t.TempDir(), "TODD_METRICS=" + log, "GOFLAGS="})
			if s, started, problem := start.Before(runwire.Broker, runwire.Kept, gitAdapter, golang.Go{}, c, root); !started || problem != "" || s.Result != lang.Green {
				t.Fatalf("before the swap: got %v %q, started %v, problem %q; want a start, green", s.Result, s.Cause, started, problem)
			}
			committed.WriteFile(t, filepath.Join(root, "calc/calc.go"), swapped("bad")["calc/calc.go"])

			s, started, problem := start.Before(runwire.Broker, runwire.Kept, gitAdapter, golang.Go{}, c, root)

			if !started || problem != "" || s.Result != lang.Red {
				t.Errorf("got %v %q, started %v, problem %q; want a start, red", s.Result, s.Cause, started, problem)
			}
			if units := startedUnits(t, log); !slices.Equal(units, tc.units) {
				t.Errorf("the starts ran %v tests, want %v", units, tc.units)
			}
		})
	}
}

// Without a package list todd cannot tell the bindings: an edit of a Go file
// ends with todd-error. The edit that repairs go.mod stays allowed, and the Go
// file is judged again after it (#2231).
func TestEditBesideABrokenGoMod(t *testing.T) {
	t.Parallel()
	files := swapped("good")
	repaired := files["go.mod"]
	files["go.mod"] += "\nrequire (\n"
	root := committed.Committed(t, files)
	t.Cleanup(func() { cachedir.Drop(root) }) // as above
	c := runner.ConfigFrom([]string{"TODD_TEST_TIMEOUT=60s", "TODD_EXEC=" + os.Getenv("TODD_EXEC"), "TODD_CACHE=" + t.TempDir(), "GOFLAGS="})
	calc := files["calc/calc.go"] + "\n// A comment.\n"
	for _, step := range []struct{ name, file, content, verdict, cause string }{
		{"a Go file beside the broken go.mod", "calc/calc.go", calc, "deny", "todd-error"},
		{"the repair", "go.mod", repaired, "allow", "other"},
		{"the Go file after the repair", "calc/calc.go", calc, "allow", "code-unchanged"},
	} {
		got := check.Check(runwire.Broker, runwire.Kept, gitAdapter, golang.Go{}, c, root, step.file, step.content)

		if got.Verdict != step.verdict || got.Cause != step.cause {
			t.Errorf("%s: got %s %q (%s), want %s %q", step.name, got.Verdict, got.Cause, got.Reason, step.verdict, step.cause)
		}
		if got.Verdict == "allow" {
			committed.WriteFile(t, filepath.Join(root, step.file), step.content)
		}
	}
}
