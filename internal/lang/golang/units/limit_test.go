package main

import (
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// A listed unit with a limit of its own is cut at it and counts as failed;
// one without keeps the test timeout (#1458).
func TestRunCutsAUnitAtItsOwnLimit(t *testing.T) {
	dir := t.TempDir()
	for name, content := range map[string]string{
		"go.mod":                "module example.com/calc\n\ngo 1.24\n",
		"calc.go":               "package calc\n",
		"calc_test.go":          "package calc\n\nimport (\n\t\"testing\"\n\t\"time\"\n)\n\nfunc TestHangs(t *testing.T) { time.Sleep(20 * time.Second) }\n\nfunc TestNew(t *testing.T) { time.Sleep(1500 * time.Millisecond) }\n",
		".todd-units/only.json": `[{"Package":"example.com/calc","Test":"TestHangs","Limit":"1s"},{"Package":"example.com/calc","Test":"TestNew"}]`,
	} {
		path := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	t.Chdir(dir)
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	stdout := os.Stdout
	os.Stdout = w
	out := make(chan []byte)
	go func() { b, _ := io.ReadAll(r); out <- b }()

	err = run("1m")

	os.Stdout = stdout
	_ = w.Close()
	var got struct {
		Units []struct {
			Test    string
			Failed  bool
			Elapsed time.Duration
		}
	}
	if err != nil || json.Unmarshal(<-out, &got) != nil {
		t.Fatalf("run: %v", err)
	}
	failed := map[string]bool{}
	for _, u := range got.Units {
		failed[u.Test] = u.Failed
		if u.Elapsed >= 15*time.Second {
			t.Errorf("%s ran %v, want it cut at its limit of 1s", u.Test, u.Elapsed)
		}
	}
	if len(failed) != 2 || !failed["TestHangs"] || failed["TestNew"] {
		t.Errorf("failed %v, want TestHangs cut and TestNew passed", failed)
	}
}
