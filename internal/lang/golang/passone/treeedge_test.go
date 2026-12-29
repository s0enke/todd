package main

import (
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
)

// The copy has no socket, pipe or device (#1740): a read of one fails or
// waits for a writer.
func TestCopyTreeSocket(t *testing.T) {
	root := fixture.Committed(t, map[string]string{"calc.go": "package calc\n"})
	t.Chdir(root) // a socket's path is short
	l, err := net.Listen("unix", "s")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = l.Close() }()
	dst := treeOf(root)

	copyTree(root, dst)

	if _, err := os.Lstat(filepath.Join(dst, "s")); !os.IsNotExist(err) {
		t.Errorf("the copy's socket: %v; want none", err)
	}
	if _, err := os.Stat(filepath.Join(dst, "calc.go")); err != nil {
		t.Error(err)
	}
}

// A package folder that is a link out of the copy makes the copy of no use
// (#1740): the switched source would replace a file of the user's.
func TestChildTreeOutside(t *testing.T) {
	outside := fixture.Committed(t, map[string]string{"calc.go": "package calc\n"})
	root := fixture.Committed(t, map[string]string{
		".todd-passone/sw_calc_calc.go": "package calc\n\nvar On = toddMutant == 1\n",
		".todd-passone/sw_overlay.json": `{"Replace":{"calc/calc.go":".todd-passone/sw_calc_calc.go"}}`,
	})
	if err := os.Symlink(outside, filepath.Join(root, "calc")); err != nil {
		t.Fatal(err)
	}

	problem, _ := childTree(readLog{}, root, treeOf(root), filepath.Join(root, "bin"), "calc", nil)

	if !strings.Contains(problem, "calc/calc.go lies outside the copy of the tree") {
		t.Errorf("problem %q; want calc/calc.go outside the copy", problem)
	}
	if b, _ := os.ReadFile(filepath.Join(outside, "calc.go")); string(b) != "package calc\n" {
		t.Errorf("the file outside reads %q; want it unchanged", b)
	}
}

// Mutants with different child tests each add their limit to the copy's run
// (#1740): it takes all these tests one after the other.
func TestTreeRunAddsLimits(t *testing.T) {
	_, limit := treeRun([]mutant{
		{LimitMs: 1000, ChildRuns: []string{"^(TestA)$"}},
		{LimitMs: 1000, ChildRuns: []string{"^(TestB)$"}},
		{LimitMs: 1000, ChildRuns: []string{"^(TestB)$"}},
		{LimitMs: 1000, ChildRuns: []string{"^(TestC)$"}},
	})
	if limit != 12*time.Second {
		t.Errorf("limit %v, want 12s", limit)
	}
}
