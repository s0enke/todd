package main

import (
	"os"
	"path/filepath"
	"testing"
)

// realRunner starts .todd-passone/verdicts.jsonl afresh, so a cut run's
// file holds no verdict of an earlier run, and writes each verdict to it as
// one whole line as run hands it over (#1732): todd reads the file after a
// run cut off at TODD_MUTATION_TIMEOUT.
func TestRealRunnerVerdicts(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, ".todd-passone", "verdicts.jsonl")
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(`{"verdict":"killed","entry":{"ID":"old"}}`+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	rr := realRunner(root)
	fresh, _ := os.ReadFile(path)
	if rr.verdict == nil {
		t.Fatalf("no verdict writer; file %q", fresh)
	}
	rr.verdict("killed", raw(`{"ID":"a"}`))
	first, _ := os.ReadFile(path)
	rr.verdict("removed", raw(`{"ID":"b"}`))
	both, _ := os.ReadFile(path)

	a := `{"verdict":"killed","entry":{"ID":"a"}}` + "\n"
	if string(fresh) != "" || string(first) != a || string(both) != a+`{"verdict":"removed","entry":{"ID":"b"}}`+"\n" {
		t.Errorf("fresh %q, after a %q, after b %q; want an empty file, then one whole line per verdict", fresh, first, both)
	}
}
