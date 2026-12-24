package main

import (
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// A data set is cut at the limit of the test it is of, and one listed itself
// at its own. A test cut itself stays one failed unit, not the data sets that
// started: those behind them have no result (#1458).
func TestRunCutsADataSetAtItsLimit(t *testing.T) {
	dir := t.TempDir()
	for name, content := range map[string]string{
		"go.mod":  "module example.com/calc\n\ngo 1.24\n",
		"calc.go": "package calc\n",
		"calc_test.go": "package calc\n\nimport (\n\t\"flag\"\n\t\"strings\"\n\t\"testing\"\n\t\"time\"\n)\n\n" +
			"func TestTable(t *testing.T) {\n\tt.Run(\"hangs\", func(t *testing.T) { time.Sleep(20 * time.Second) })\n\tt.Run(\"behind\", func(t *testing.T) { t.Fail() })\n}\n\n" +
			"func TestOther(t *testing.T) {\n\tt.Run(\"hangs\", func(t *testing.T) { time.Sleep(20 * time.Second) })\n}\n\n" +
			"func TestAlone(t *testing.T) {\n\tt.Run(\"hangs\", func(t *testing.T) {\n\t\tif strings.Contains(flag.Lookup(\"test.run\").Value.String(), \"/\") {\n\t\t\ttime.Sleep(20 * time.Second)\n\t\t}\n\t})\n}\n",
		".todd-units/only.json": `[{"Package":"example.com/calc","Test":"TestTable","Limit":"1s"},{"Package":"example.com/calc","Test":"TestOther/hangs","Limit":"1s"},{"Package":"example.com/calc","Test":"TestAlone","Limit":"3s"}]`,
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
	cut := map[string]bool{}
	for _, u := range got.Units {
		cut[u.Test] = u.Failed && u.Elapsed < 15*time.Second
	}
	if len(cut) != 3 || !cut["TestTable"] || !cut["TestOther/hangs"] || !cut["TestAlone/hangs"] {
		t.Errorf("cut %v, want TestTable, TestOther/hangs and TestAlone/hangs", cut)
	}
}
