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
	"github.com/s0enke/todd/internal/lang/golang"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
)

// calcOf is a calc.go with the import line imports, where Do has the answer
// do and Other has the answer other.
func calcOf(imports, do, other string) string {
	return "package calc\n\n" + imports + "\n\nfunc Do() int { return " + do + " }\n\nfunc Other() int { return " + other + " }\n"
}

// importing is the project of swapped with this calc.go. Two packages have
// each kind of declaration with the answer 1 or 2, and so have the versions 2
// and 3 of the package lib. The package calc links all of them, and strings,
// before each edit and after it.
func importing(calc string) map[string]string {
	answers := func(pkg, n string) string {
		return "package " + pkg + "\n\nconst C = " + n + "\n\nvar V = " + n + "\n\ntype T = [" + n + "]int\n\nfunc F() int { return " + n + " }\n"
	}
	files := swapped("good")
	files["calc/calc.go"] = calc
	files["calc/links.go"] = "package calc\n\nimport (\n\t_ \"example.com/m/bad\"\n\t_ \"example.com/m/good\"\n\t_ \"example.com/m/lib/v2\"\n\t_ \"example.com/m/lib/v3\"\n\t_ \"strings\"\n)\n"
	files["good/good.go"], files["bad/bad.go"] = answers("good", "1"), answers("bad", "2")
	files["lib/v2/lib.go"], files["lib/v3/lib.go"] = answers("lib", "1"), answers("lib", "2")
	return files
}

// chosenUnits are the numbers of tests that the choices in the metrics file
// log found affected since the last green, in order.
func chosenUnits(t *testing.T, log string) []int {
	t.Helper()
	b, err := os.ReadFile(log)
	if err != nil {
		t.Fatal(err)
	}
	var units []int
	for text := range strings.Lines(string(b)) {
		var row struct{ Msg string }
		if err := json.Unmarshal([]byte(text), &row); err != nil {
			t.Fatal(err)
		}
		if row.Msg != "affected choice" {
			continue
		}
		var choice struct {
			LastGreen int `json:"last_green"`
		}
		if err := json.Unmarshal([]byte(text), &choice); err != nil {
			t.Fatal(err)
		}
		units = append(units, choice.LastGreen)
	}
	return units
}

// An edit that changes only the package that an import names is denied if it
// breaks a test, and the reason names that test. The check runs the tests of
// the one function that uses the import: also if the edit keeps the package
// and is allowed, and also for an import that is new (#2232).
func TestEditOfAnImport(t *testing.T) {
	t.Parallel()
	const good, bad = "import x \"example.com/m/good\"", "import x \"example.com/m/bad\""
	for name, tc := range map[string]struct{ was, is, cause string }{
		"a function":            {calcOf(good, "x.F()", "7"), calcOf(bad, "x.F()", "7"), "refactor-breaks-tests"},
		"a package variable":    {calcOf(good, "x.V", "7"), calcOf(bad, "x.V", "7"), "refactor-breaks-tests"},
		"a constant":            {calcOf(good, "x.C", "7"), calcOf(bad, "x.C", "7"), "refactor-breaks-tests"},
		"a type alias":          {calcOf(good, "len(x.T{})", "7"), calcOf(bad, "len(x.T{})", "7"), "refactor-breaks-tests"},
		"another version":       {calcOf("import \"example.com/m/lib/v2\"", "lib.F()", "7"), calcOf("import \"example.com/m/lib/v3\"", "lib.F()", "7"), "refactor-breaks-tests"},
		"a dot import":          {calcOf("import . \"example.com/m/good\"", "F()", "7"), calcOf("import . \"example.com/m/bad\"", "F()", "7"), "refactor-breaks-tests"},
		"a new name":            {calcOf(good, "x.F()", "7"), calcOf("import y \"example.com/m/good\"", "y.F()", "7"), "refactor"},
		"an import that is new": {calcOf(good, "x.F()", "7"), calcOf(good+"\nimport \"strings\"", "x.F()", "len(strings.Repeat(\"x\", 7))"), "refactor"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			root := committed.Committed(t, importing(tc.was))
			t.Cleanup(func() { cachedir.Drop(root) }) // the record is in the user's cache: a parallel test cannot set HOME
			log := filepath.Join(t.TempDir(), "metrics")
			c := runner.ConfigFrom([]string{"TODD_TEST_TIMEOUT=60s", "TODD_EXEC=" + os.Getenv("TODD_EXEC"), "TODD_CACHE=" + t.TempDir(), "TODD_METRICS=" + log, "GOFLAGS="})

			got := check.Check(runwire.Broker, runwire.Kept, gitAdapter, golang.Go{}, c, root, "calc/calc.go", tc.is)

			if got.Cause != tc.cause {
				t.Errorf("got %s %q (%s), want %q", got.Verdict, got.Cause, got.Reason, tc.cause)
			}
			if got.Verdict == "deny" && (!strings.Contains(got.Reason, "TestDo") || strings.Contains(got.Reason, "TestOther")) {
				t.Errorf("the reason %q, want it to name TestDo alone", got.Reason)
			}
			if units := chosenUnits(t, log); !slices.Equal(units, []int{1}) {
				t.Errorf("the choices found %v tests affected, want one choice with 1", units)
			}
		})
	}
}
