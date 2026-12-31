package main

import (
	"encoding/json"
	"io"
	"os"
	"reflect"
	"testing"
)

// lostInTable is a module with a table test whose data set a takes the folder
// of its log away, so the next read can't be written down and b never starts.
var lostInTable = map[string]string{
	"go.mod":   "module example.com/m\n\ngo 1.24\n",
	"l/in.txt": "x\n",
	"l/l_test.go": `package l

import (
	"os"
	"path/filepath"
	"testing"
)

func TestTable(t *testing.T) {
	t.Run("a", func(t *testing.T) {
		if log := os.Getenv("TODD_READS"); log != "" {
			if err := os.RemoveAll(filepath.Dir(log)); err != nil {
				t.Fatal(err)
			}
		}
		_, _ = os.ReadFile("in.txt")
	})
	t.Run("b", func(t *testing.T) {})
}
`,
}

// A table test whose process todd ended in a data set, as it couldn't write
// down a read, stays one failed unit (#2054). As the data sets that started,
// it would leave out the others without a word.
func TestRunKeepsATableWhoseLogIsLostWhole(t *testing.T) {
	t.Setenv("TODD_READS", "") // puts it back after the test
	if err := os.Unsetenv("TODD_READS"); err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	writeFiles(t, dir, lostInTable)
	t.Chdir(dir)
	stdin(t, "null")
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
			Test   string
			Failed bool
		}
	}
	if b := <-out; err != nil || json.Unmarshal(b, &got) != nil {
		t.Fatalf("run: %v, output %q", err, b)
	}
	failed := map[string]bool{}
	for _, u := range got.Units {
		failed[u.Test] = u.Failed
	}
	if want := map[string]bool{"TestTable": true}; !reflect.DeepEqual(failed, want) {
		t.Errorf("units, with whether each failed: %v; want %v", failed, want)
	}
}
