package golang

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/lang"
)

// A mutant that makes the tests hang is stopped at the limit and counts as
// detected (#12): without i++ Mul loops forever. Its first run told
// nothing, so it is unconfirmed; it times out again in its rerun alone,
// which detects it (#754, Q77). A real run of the pinned tool.
func TestTestsMutationHangingMutantDetected(t *testing.T) {
	t.Setenv("GOFLAGS", "") // not the flags of the run around this test
	t.Setenv("GOCOVERDIR", "")
	root := t.TempDir()
	for name, src := range map[string]string{
		"go.mod":       "module example.com/calc\n\ngo 1.24\n",
		"calc.go":      "package calc\n\nfunc Mul(a, n int) int {\n\ts := 0\n\ti := 0\n\tfor i < n {\n\t\ts += a\n\t\ti++\n\t}\n\treturn s\n}\n",
		"calc_test.go": "package calc\n\nimport \"testing\"\n\nfunc TestMul(t *testing.T) {\n\tif Mul(2, 3) != 6 {\n\t\tt.Fatal(\"want 6\")\n\t}\n}\n",
	} {
		if err := os.WriteFile(filepath.Join(root, name), []byte(src), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	argv, report := Go{}.TestsMutation(".", []string{"Mul"}, []string{"TestMul"}, 2*time.Second)
	run := func(argv []string) []byte {
		t.Helper()
		cmd := exec.Command(argv[0], argv[1:]...)
		cmd.Dir = root
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("mutation run: %v\n%s", err, out)
		}
		data, err := os.ReadFile(filepath.Join(root, report))
		if err != nil {
			t.Fatal(err)
		}
		return data
	}
	data := run(argv)
	unconfirmed, err := Go{}.ParseUnconfirmed(data)
	if err != nil {
		t.Fatal(err)
	}
	reruns := map[string][]byte{}
	for _, m := range unconfirmed {
		reruns[m.ID] = run(Go{}.Rerun(argv, m.ID))
	}
	resolved, err := Go{}.Resolve(data, reruns)
	if err != nil {
		t.Fatal(err)
	}

	killed, err := Go{}.ParseMutation(resolved)

	if err != nil || !slices.ContainsFunc(killed, func(m lang.Mutant) bool { return m.Line == 8 && m.Mutator == "statement/remove" }) {
		t.Errorf("killed %v (%v), want i++'s removal on line 8", killed, err)
	}
}
