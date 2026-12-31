package main

import (
	"encoding/json"
	"io"
	"os"
	"reflect"
	"testing"
)

// Each unit says which files of the module it read (#1528): a data set its
// own, a test of a package whose tests embed a file that file too (no log
// shows it), and a unit that failed every file, as its log may be cut.
func TestRunTellsReads(t *testing.T) {
	dir := t.TempDir()
	writeFiles(t, dir, map[string]string{
		"go.mod":      "module example.com/m\n\ngo 1.24\n",
		"data/a.yaml": "a\n",
		"data/b.yaml": "b\n",
		"p/p_test.go": `package p

import (
	"os"
	"testing"
)

func TestFails(t *testing.T) { t.Fatal("no") }

func TestNone(t *testing.T) {}

func TestSets(t *testing.T) {
	for _, name := range []string{"a", "b"} {
		t.Run(name, func(t *testing.T) {
			if _, err := os.ReadFile("../data/" + name + ".yaml"); err != nil {
				t.Fatal(err)
			}
		})
	}
}
`,
		"in/in.txt":     "in\n",
		"in/in_test.go": "package in\n\nimport (\n\t_ \"embed\"\n\t\"testing\"\n)\n\n//go:embed in.txt\nvar in string\n\nfunc TestIn(t *testing.T) {\n\tif in == \"\" {\n\t\tt.Fatal(\"empty\")\n\t}\n}\n",
		"x/x.txt":       "x\n",
		"x/x_test.go":   "package x_test\n\nimport (\n\t_ \"embed\"\n\t\"testing\"\n)\n\n//go:embed x.txt\nvar x string\n\nfunc TestX(t *testing.T) {\n\tif x == \"\" {\n\t\tt.Fatal(\"empty\")\n\t}\n}\n",
	})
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
	type read struct {
		All                bool
		Files, Dirs, Stats []string
	}
	var got struct {
		Units []struct {
			Test string
			Read *read
		}
	}
	if b := <-out; err != nil || json.Unmarshal(b, &got) != nil {
		t.Fatalf("run: %v, output %q", err, b)
	}
	have := map[string]*read{}
	for _, u := range got.Units {
		have[u.Test] = u.Read
	}
	want := map[string]*read{
		"TestFails":  {All: true},
		"TestNone":   {},
		"TestSets/a": {Files: []string{"data/a.yaml"}},
		"TestSets/b": {Files: []string{"data/b.yaml"}},
		"TestIn":     {Files: []string{"in/in.txt"}},
		"TestX":      {Files: []string{"x/x.txt"}},
	}
	for test, r := range want {
		if !reflect.DeepEqual(have[test], r) {
			t.Errorf("%s read %+v, want %+v", test, have[test], r)
		}
	}
}
