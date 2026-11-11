//go:build php

package php

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

// A mutation run of some tests mutates only the lines they ran (#477):
// todd's coverage of them goes to Infection, which skips its initial run
// of all tests. A failing test they do not name does not stop it. Real
// Codeception and Infection, in the php compose service (make corpus-php).
func TestTestsMutationMutatesOnlyTheirLines(t *testing.T) {
	dir := t.TempDir()
	if err := os.CopyFS(dir, os.DirFS("testdata/coverage")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("/opt/todd-php/vendor", dir+"/vendor"); err != nil {
		t.Fatal(err)
	}
	argv, report := PHP{}.TestsMutation("src", nil, []string{"testAdds"}, 30*time.Second)
	cmd := exec.Command(argv[0], argv[1:]...)
	cmd.Dir = dir
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("%v: %s", err, out)
	}

	var config struct{ Timeout int }
	b, err := os.ReadFile(filepath.Join(dir, ".todd-infection.json5"))
	if err == nil {
		err = json.Unmarshal(b, &config)
	}
	if err != nil || config.Timeout != 30 {
		t.Errorf("Infection's timeout %d (%v), want 30 s, the limit per mutant", config.Timeout, err)
	}
	b, err = os.ReadFile(filepath.Join(dir, report))
	if err != nil {
		t.Fatal(err)
	}
	var r struct{ Log map[string]json.RawMessage }
	if err := json.Unmarshal(b, &r); err != nil {
		t.Fatal(err)
	}
	var lines []int
	for _, raw := range r.Log {
		var entries []logEntry
		_ = json.Unmarshal(raw, &entries) // stats: no mutants
		for _, e := range entries {
			lines = append(lines, e.Mutator.OriginalStartLine)
		}
	}
	add := func(l int) bool { return l >= 6 && l <= 9 } // Calc::add
	if len(lines) == 0 {
		t.Fatal("no mutants, want add's")
	}
	for _, l := range lines {
		if !add(l) {
			t.Errorf("mutants on lines %v, want only add's (6-9)", lines)
			break
		}
	}
}
