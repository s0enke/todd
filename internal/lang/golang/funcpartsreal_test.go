package golang

import (
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
)

// Some functions' parts hold against the pinned tool too (#1042): a
// listing of Add and Clamp (--match) splits into parts that, run with
// --match and each part's .todd-skip, run every listed mutant exactly
// once. A diff mode run of those parts runs each mutant of the changed
// line exactly once as well: its checksums are the listing's, so no part
// runs another part's mutant. A real run of the pinned tool.
func TestFunctionPartsRealRun(t *testing.T) {
	t.Setenv("GOFLAGS", "") // not the flags of the run around this test
	t.Setenv("GOCOVERDIR", "")
	clamp := "func Clamp(x int) int {\n\tif x > 9 {\n\t\treturn 9\n\t}\n\tif x < 0 {\n\t\treturn 0\n\t}\n\treturn x\n}\n"
	root := fixture.Committed(t, map[string]string{
		"go.mod":       "module example.com/calc\n\ngo 1.24\n",
		"calc.go":      "package calc\n\nfunc Add(a, b int) int {\n\treturn a + b\n}\n\n" + clamp,
		"calc_test.go": "package calc\n\nimport \"testing\"\n\nfunc TestCalc(t *testing.T) {\n\tif Add(1, 2) != 3 || Clamp(10) != 9 || Clamp(-1) != 0 || Clamp(5) != 5 {\n\t\tt.Fatal(\"wrong\")\n\t}\n}\n",
	})
	fixture.WriteFile(t, filepath.Join(root, "calc.go"), "package calc\n\nfunc Add(a, b int) int {\n\treturn a + b\n}\n\n"+strings.Replace(clamp, "x < 0", "x <= -1", 1))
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
	funcs := []string{"Add", "Clamp"}
	list, _ := Go{}.MutantList(".", funcs)
	all := checksumsOf(t, run(list))
	parts, err := Go{}.Parts(run(list), 3)
	if err != nil {
		t.Fatal(err)
	}
	full, _ := Go{}.Mutation(".", funcs)
	diff, _ := Go{}.DiffMutationOf(".", funcs)

	for name, argv := range map[string][]string{"full": full, "diff": diff} {
		union, runs := map[string]string{}, map[string]int{}
		for _, part := range parts {
			fixture.WriteFile(t, filepath.Join(root, ".todd-skip"), part[".todd-skip"])
			for s, m := range checksumsOf(t, run(Go{}.Part(argv))) {
				union[s] = m
				runs[s]++
			}
		}
		for s, n := range runs {
			if n != 1 || all[s] == "" {
				t.Errorf("%s: %s (%s) ran in %d parts, listed %q; want once, listed", name, s, union[s], n, all[s])
			}
		}
		if name == "full" && !maps.Equal(union, all) {
			t.Errorf("full: parts ran %v, want the listing's %v", union, all)
		}
		if name == "diff" && (len(union) == 0 || len(union) >= len(all)) {
			t.Errorf("diff: parts ran %v; want some of the listing's %v, the changed line's", union, all)
		}
	}
}
