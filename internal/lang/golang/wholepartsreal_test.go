package golang

import (
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// reported is a mutant in a mutago report.
type reported struct {
	Checksum string
	Mutator  struct {
		MutatorName       string
		OriginalStartLine int
	}
}

// checksumsOf is every mutant in a mutago report, from each of its mutant
// lists (models.Report; mutatorStats rows are no mutants), by checksum: its
// mutator and line.
func checksumsOf(t *testing.T, data []byte) map[string]string {
	t.Helper()
	var r struct{ Killed, Escaped, Errored, NotCovered, Skipped []reported }
	if err := json.Unmarshal(data, &r); err != nil {
		t.Fatal(err)
	}
	got := map[string]string{}
	for _, list := range [][]reported{r.Killed, r.Escaped, r.Errored, r.NotCovered, r.Skipped} {
		for _, e := range list {
			got[e.Checksum] = fmt.Sprintf("%s:%d", e.Mutator.MutatorName, e.Mutator.OriginalStartLine)
		}
	}
	return got
}

// A whole package's parts hold against the pinned tool (#980): the listing
// has the package-level const's mutants (line 3, #940) and the function's;
// each part's .todd-skip lists only listed mutants (mutatorStats rows are
// none); with at least as many mutants as parts, each part runs some; and
// together they run every listed mutant exactly once. A real run of the
// pinned tool.
func TestWholePartsRealRun(t *testing.T) {
	t.Setenv("GOFLAGS", "") // not the flags of the run around this test
	t.Setenv("GOCOVERDIR", "")
	root := t.TempDir()
	write := func(files map[string]string) {
		t.Helper()
		for name, src := range files {
			if err := os.WriteFile(filepath.Join(root, name), []byte(src), 0o644); err != nil {
				t.Fatal(err)
			}
		}
	}
	write(map[string]string{
		"go.mod":       "module example.com/calc\n\ngo 1.24\n",
		"calc.go":      "package calc\n\nconst Limit = 3\n\nfunc Add(a, b int) int {\n\treturn a + b\n}\n",
		"calc_test.go": "package calc\n\nimport \"testing\"\n\nfunc TestAdd(t *testing.T) {\n\tif Add(1, Limit) != 4 {\n\t\tt.Fatal(\"want 4\")\n\t}\n}\n",
	})
	run := func(argv []string) []byte {
		t.Helper()
		cmd := exec.Command(argv[0], argv[1:]...)
		cmd.Dir = root
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("mutation run: %v\n%s", err, out)
		}
		data, err := os.ReadFile(filepath.Join(root, "report.json"))
		if err != nil {
			t.Fatal(err)
		}
		return data
	}
	list, _ := Go{}.MutantList(".", nil)
	listed := run(list)
	all := checksumsOf(t, listed)
	for _, m := range []string{"numbers/incrementer:3", "numbers/decrementer:3", "arithmetic/base:6"} {
		found := false
		for _, got := range all {
			found = found || got == m
		}
		if !found {
			t.Errorf("listing %v: no %s", all, m)
		}
	}
	parts, err := Go{}.Parts(listed, 2)
	if err != nil {
		t.Fatal(err)
	}
	whole, _ := Go{}.Mutation(".", nil)

	union, runs := map[string]string{}, map[string]int{}
	for k, part := range parts {
		for _, s := range strings.Split(strings.TrimSuffix(part[".todd-skip"], "\n"), "\n") {
			if _, ok := all[s]; !ok {
				t.Errorf("part %d skips %q, not a listed mutant", k, s)
			}
		}
		write(part)
		ran := checksumsOf(t, run(Go{}.Part(whole)))
		if len(ran) == 0 && len(all) >= len(parts) {
			t.Errorf("part %d ran no mutant of %d", k, len(all))
		}
		for s, m := range ran {
			union[s] = m
			runs[s]++
		}
	}

	if !maps.Equal(union, all) {
		t.Errorf("parts ran %v, want the listing's %v", union, all)
	}
	for s, n := range runs {
		if n != 1 {
			t.Errorf("%s (%s) ran in %d parts, want 1", s, union[s], n)
		}
	}
}
