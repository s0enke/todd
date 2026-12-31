package main

import (
	"os"
	"path/filepath"
	"testing"
)

// realRunner sends each verdict to stdout as run hands it over (#1811), with
// the test that caught the mutant (#2134): todd keeps the lines that arrived
// when it cuts the run.
func TestRealRunnerSendsVerdicts(t *testing.T) {
	root := failing(t, runA+failA, "exit 1")
	out, err := os.Create(filepath.Join(t.TempDir(), "stdout"))
	if err != nil {
		t.Fatal(err)
	}
	stdout := os.Stdout
	os.Stdout = out
	t.Cleanup(func() { os.Stdout = stdout; _ = out.Close() })
	rr := realRunner(root)

	v := rr.switched(mutant{N: 1, ID: "a", LimitMs: 60000, Runs: []string{"^(TestA)$"}}, "calc")
	rr.verdict(v, raw(`{"ID":"a"}`))
	first, _ := os.ReadFile(out.Name())
	rr.verdict("removed", raw(`{"ID":"b"}`))
	both, _ := os.ReadFile(out.Name())

	a := `{"verdict":{"verdict":"killed","entry":{"ID":"a"},"test":"TestA"}}` + "\n"
	if string(first) != a || string(both) != a+`{"verdict":{"verdict":"removed","entry":{"ID":"b"}}}`+"\n" {
		t.Errorf("after a %q, after b %q; want one whole line per verdict", first, both)
	}
}
