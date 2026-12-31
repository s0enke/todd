package main

import (
	"os"
	"path/filepath"
	"testing"
)

// realRunner sends each verdict to stdout as one whole line as run hands it
// over (#1732, #1811), and writes no .todd-passone/verdicts.jsonl: todd keeps
// the lines that arrived of a run cut off at TODD_MUTATION_TIMEOUT.
func TestRealRunnerVerdicts(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, ".todd-passone", "verdicts.jsonl")
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	out, err := os.Create(filepath.Join(t.TempDir(), "stdout"))
	if err != nil {
		t.Fatal(err)
	}
	stdout := os.Stdout
	os.Stdout = out
	t.Cleanup(func() { os.Stdout = stdout; _ = out.Close() })

	rr := realRunner(root)
	fresh, _ := os.ReadFile(out.Name())
	if rr.verdict == nil {
		t.Fatalf("no verdict writer; stdout %q", fresh)
	}
	rr.verdict("killed", raw(`{"ID":"a"}`))
	first, _ := os.ReadFile(out.Name())
	rr.verdict("removed", raw(`{"ID":"b"}`))
	both, _ := os.ReadFile(out.Name())

	a := `{"verdict":{"verdict":"killed","entry":{"ID":"a"}}}` + "\n"
	if string(fresh) != "" || string(first) != a || string(both) != a+`{"verdict":{"verdict":"removed","entry":{"ID":"b"}}}`+"\n" {
		t.Errorf("fresh %q, after a %q, after b %q; want nothing, then one whole line per verdict", fresh, first, both)
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Errorf("verdicts.jsonl: %v, want no such file", err)
	}
}
