package contract

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/base"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/golang"
	"github.com/s0enke/todd/internal/mutation"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/toddignore"
)

// A removal's missed mutant is confirmed in a Go copy of the last green
// (#1028, #1035), built as lastGreen builds it: the removal is set back,
// and a test file new since is left out (#1033), so the package builds.
// TestFeeFree calls Rate without checking it, so Rate's mutant survives
// there.
func TestRemovalConfirmsInTheLastGreensTree(t *testing.T) {
	const fee = "package fee\n\nfunc Fee(n int) int {\n\tf := n / 10\n\tif n > 100 {\n\t\tf = 0\n\t}\n\treturn f\n}\n\nfunc Rate() int {\n\treturn 7\n}\n"
	files := map[string]string{
		"go.mod":      "module example.com/fee\n\ngo 1.24\n",
		"fee.go":      fee,
		"fee_test.go": "package fee\n\nimport \"testing\"\n\nfunc TestFee(t *testing.T) {\n\tif Fee(50) != 5 {\n\t\tt.Fatal(\"want 5\")\n\t}\n}\n\nfunc TestFeeFree(t *testing.T) {\n\tif Fee(200) != 0 {\n\t\tt.Fatal(\"want 0\")\n\t}\n\t_ = Rate()\n}\n",
	}
	root := fixture.Committed(t, files)
	green, _ := base.Next(golang.Go{}, base.Record{}, files, base.Step{Allowed: true, Green: true, Judged: true})
	if err := base.Save(root, green); err != nil {
		t.Fatal(err)
	}
	write(t, filepath.Join(root, "fee.go"), strings.Replace(fee, "\tif n > 100 {\n\t\tf = 0\n\t}\n", "", 1))
	write(t, filepath.Join(root, "fee100_test.go"), "package fee\n\nimport \"testing\"\n\nfunc TestFeeTen(t *testing.T) {\n\tif Fee(100) != 10 {\n\t\tt.Fatal(\"want 10\")\n\t}\n}\n")
	tree, problem := base.Tree(toddignore.VCS, root, base.Since(root, ""))
	if problem != "" {
		t.Fatal(problem)
	}
	defer func() { _ = os.RemoveAll(tree) }()
	rate := lang.Mutant{File: "fee.go", Line: 12, Mutator: "numbers/incrementer", Diff: "@@ -12 +12 @@\n-\treturn 7\n+\treturn 8\n"}
	c := runner.ConfigFrom([]string{"TODD_TEST_TIMEOUT=60s", "TODD_CACHE=" + t.TempDir(), "GOFLAGS="})

	caught, problem := mutation.Confirming(toddignore.VCS, golang.Go{}, c, tree, nil)([]lang.Mutant{rate}, func(lang.Mutant) []lang.Unit {
		return []lang.Unit{{Package: "example.com/fee", Test: "TestFeeFree"}}
	})

	if problem != "" || len(caught) != 1 || caught[0] {
		t.Errorf("caught %v (%q), want Rate's mutant to survive TestFeeFree at the last green", caught, problem)
	}
}
