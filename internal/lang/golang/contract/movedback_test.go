package contract

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/golang"
	"github.com/s0enke/todd/internal/mutation"
	"github.com/s0enke/todd/internal/runner"
)

// Real mutago mutants of a file that a removal deleted lines from move back
// to the file at the last green (#1028, #1035): through Go's Kept and
// MovedBack, each applies there and builds. The one on line 4 has the
// deleted lines inside its diff's context; Rate's moves down from 9 to 12.
func TestRemovalMutantsMoveBack(t *testing.T) {
	const old = "package fee\n\nfunc Fee(n int) int {\n\tf := n / 10\n\tif n > 100 {\n\t\tf = 0\n\t}\n\treturn f\n}\n\nfunc Rate() int {\n\treturn 7\n}\n"
	now := strings.Replace(old, "\tif n > 100 {\n\t\tf = 0\n\t}\n", "", 1)
	dir := t.TempDir()
	write(t, filepath.Join(dir, "go.mod"), "module example.com/fee\n\ngo 1.24\n")
	write(t, filepath.Join(dir, "fee.go"), now)
	e := runner.Exec{ExecPrefix: os.Getenv("TODD_EXEC"), Env: []string{"GOFLAGS="}}
	argv, report := golang.Go{}.MutantList(".", nil)
	if out, exit, _, err := e.Run(dir, 5*time.Minute, argv); err != nil || exit != 0 {
		t.Fatalf("mutant list: exit %d (%v)\n%s", exit, err, out)
	}
	data, err := os.ReadFile(filepath.Join(dir, report))
	if err != nil {
		t.Fatal(err)
	}
	mutants, err := golang.Go{}.ParseMutation(data)
	if err != nil {
		t.Fatal(err)
	}
	kept, ok := golang.Go{}.Kept([]byte(old), []byte(now))
	if !ok {
		t.Fatal("the removal is no deletion")
	}
	if !slices.ContainsFunc(mutants, func(m lang.Mutant) bool { return m.Line == 4 }) || !slices.ContainsFunc(mutants, func(m lang.Mutant) bool { return m.Line == 9 }) {
		t.Fatalf("mutants %v, want some on lines 4 and 9", mutants)
	}

	for _, m := range mutants {
		back, ok := mutation.MovedBack(m, old, kept)
		mutated, err := judge.ApplyDiff(old, back.Diff)

		if !ok || err != nil || mutated == old || back.Line != map[int]int{4: 4, 9: 12}[m.Line] {
			t.Errorf("%d %s moved back to %d (%v), applied: %v; want it at %d, applied", m.Line, m.Mutator, back.Line, ok, err, map[int]int{4: 4, 9: 12}[m.Line])
			continue
		}
		write(t, filepath.Join(dir, "fee.go"), mutated)
		if out, exit, _, err := e.Run(dir, time.Minute, []string{"go", "build", "./..."}); err != nil || exit != 0 {
			t.Errorf("%d %s moved back does not build: exit %d (%v)\n%s", m.Line, m.Mutator, exit, err, out)
		}
	}
}
