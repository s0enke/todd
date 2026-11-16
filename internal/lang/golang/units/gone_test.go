package main

import (
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

// A listed data set that no test has any more gives no unit (Q91, #548):
// its pattern matches no test, so its binary exits 0 without running one,
// and that is no pass. The data set that is still there runs.
func TestRunLeavesOutGoneDataSet(t *testing.T) {
	dir := t.TempDir()
	for name, content := range map[string]string{
		"go.mod":                "module example.com/calc\n\ngo 1.24\n",
		"calc.go":               "package calc\n",
		"calc_test.go":          "package calc\n\nimport \"testing\"\n\nfunc TestA(t *testing.T) {\n\tt.Run(\"x\", func(t *testing.T) {})\n}\n",
		".todd-units/only.json": `[{"Package":"example.com/calc","Test":"TestA/x"},{"Package":"example.com/calc","Test":"TestA/gone"}]`,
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
	var got struct{ Units []struct{ Test string } }
	if err != nil || json.Unmarshal(<-out, &got) != nil {
		t.Fatalf("run: %v", err)
	}
	var tests []string
	for _, u := range got.Units {
		tests = append(tests, u.Test)
	}
	if !slices.Equal(tests, []string{"TestA/x"}) {
		t.Errorf("units %q, want only TestA/x", tests)
	}
}
