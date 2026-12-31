package main

import (
	"encoding/json"
	"io"
	"os"
	"reflect"
	"testing"
)

// lostLog is a module where no test of package l starts: its TestMain takes
// the folder of its log away, so the next read can't be written down.
var lostLog = map[string]string{
	"go.mod":   "module example.com/m\n\ngo 1.24\n",
	"l/in.txt": "x\n",
	"l/l_test.go": `package l

import (
	"os"
	"path/filepath"
	"testing"
)

func TestMain(m *testing.M) {
	if log := os.Getenv("TODD_READS"); log != "" {
		if err := os.RemoveAll(filepath.Dir(log)); err != nil {
			panic(err)
		}
	}
	_, _ = os.ReadFile("in.txt")
	os.Exit(m.Run())
}

func TestLost(t *testing.T) {}
`,
	"p/p_test.go": "package p\n\nimport \"testing\"\n\nfunc TestPasses(t *testing.T) {}\n",
}

// A unit whose process todd ended before its test, as it couldn't write down
// a read, is a failed unit (#2054). Left out, as a data set that is gone, its
// test would be missing without a word.
func TestRunKeepsAUnitWhoseLogIsLost(t *testing.T) {
	// In todd's own map it is a unit too: lostLog would remove that unit's log.
	t.Setenv("TODD_READS", "") // puts it back after the test
	if err := os.Unsetenv("TODD_READS"); err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	writeFiles(t, dir, lostLog)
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
	if want := map[string]bool{"TestLost": true, "TestPasses": false}; !reflect.DeepEqual(failed, want) {
		t.Errorf("units, with whether each failed: %v; want %v", failed, want)
	}
}
