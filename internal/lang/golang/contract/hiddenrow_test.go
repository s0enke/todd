package contract

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/golang"
	"github.com/s0enke/todd/internal/result"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
)

// A real Go table that hides a row and then shows it broken is red (#2060,
// Q140): the first edit's proven map has no unit for row b, but notes it as
// missing, so the second check runs the whole table against that map. The
// rows come from a file outside the tree, and the second edit changes B
// alone, which no unit of that map ran: only the note asks for the table.
func TestAHiddenRowThatComesBackBrokenIsRed(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir()) // macOS: os.UserCacheDir does not read XDG_CACHE_HOME
	rows := filepath.Join(t.TempDir(), "rows")
	show := func(names string) {
		t.Helper()
		if err := os.WriteFile(rows, []byte(names), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	calc := func(a, b, wide string) string {
		return "package calc\n\nfunc A() int {\n\treturn " + a + "\n}\n\nfunc B() int {\n\treturn " + b + "\n}\n\nfunc Wide() int {\n\treturn " + wide + "\n}\n"
	}
	root := fixture.Committed(t, map[string]string{
		"go.mod":       "module example.com/calc\n\ngo 1.24\n",
		"calc.go":      calc("1", "2", "3"),
		"calc_test.go": fmt.Sprintf("package calc\n\nimport (\n\t\"os\"\n\t\"strings\"\n\t\"testing\"\n)\n\nfunc TestTab(t *testing.T) {\n\trows, err := os.ReadFile(%q)\n\tif err != nil {\n\t\tt.Fatal(err)\n\t}\n\tfor _, name := range strings.Fields(string(rows)) {\n\t\tt.Run(name, func(t *testing.T) {\n\t\t\tif name == \"a\" && A() != 1 || name == \"b\" && B() != 2 {\n\t\t\t\tt.Fatal(\"wrong\")\n\t\t\t}\n\t\t})\n\t}\n}\n\nfunc TestOne(t *testing.T) {\n\tif Wide() != 3 {\n\t\tt.Fatal(\"want 3\")\n\t}\n}\n\nfunc TestTwo(t *testing.T) {\n\tif Wide() < 3 {\n\t\tt.Fatal(\"want 3\")\n\t}\n}\n", rows),
	})
	metrics := filepath.Join(t.TempDir(), "metrics.jsonl")
	c := runner.ConfigFrom([]string{"TODD_TEST_TIMEOUT=60s", "TODD_METRICS=" + metrics, "GOFLAGS="})
	show("a b")
	if _, problem := result.BeforeOf(runwire.Kept, git.Adapter{}, golang.Go{}, c, root, nil); problem != "" { // HEAD's map
		t.Fatal(problem)
	}

	show("a")
	hidden, problem := result.AfterGreen(runwire.Kept, git.Adapter{}, golang.Go{}, c, root, map[string]string{"calc.go": calc("0 + 1", "0 + 2", "0 + 3")})
	if problem != "" || hidden.Result != lang.Green {
		t.Fatalf("the row hidden: %v %q, want green", hidden.Result, problem)
	}
	show("a b")
	back, problem := result.AfterGreen(runwire.Kept, git.Adapter{}, golang.Go{}, c, root, map[string]string{"calc.go": calc("0 + 1", "7", "0 + 3")})

	passed, ran := back.Units[lang.UnitID{"example.com/calc", "TestTab/b"}]
	if problem != "" || back.Result != lang.Red || !ran || passed {
		t.Errorf("the row back and broken: %v %q, units %v; want red by TestTab/b", back.Result, problem, back.Units)
	}
	b, err := os.ReadFile(metrics)
	if err != nil {
		t.Fatal(err)
	}
	var picked []string
	var missing []int
	for line := range strings.Lines(string(b)) {
		var row struct {
			Msg, Picked string
			Missing     int
		}
		if err := json.Unmarshal([]byte(line), &row); err != nil {
			t.Fatal(err)
		}
		switch row.Msg {
		case "affected choice":
			picked = append(picked, row.Picked)
		case "proven map":
			missing = append(missing, row.Missing)
		}
	}
	if !slices.Equal(picked, []string{"last-green", "proven"}) || !slices.Equal(missing, []int{1, 0}) {
		t.Errorf("maps picked %q with %v data sets missing after each run, want the last green then the proven map, 1 then 0", picked, missing)
	}
}
