package contract

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/golang"
	"github.com/s0enke/todd/internal/runner"
)

// A unit's reads start with its process (#2054): what the package reads in
// TestMain, in init or in a package variable counts for each of its tests,
// also a file of another package, one that a linked package reads, and one
// named relative to a folder that TestMain changed to.
func TestUnitsSayWhatTheyReadBeforeTheirTests(t *testing.T) {
	dir := t.TempDir()
	files := map[string]string{
		"go.mod":            "module example.com/calc\n\ngo 1.24\n",
		"q/testdata/q.txt":  "1\n",
		"l/lib.txt":         "1\n",
		"l/l.go":            "package l\n\nimport \"os\"\n\nvar Lib, _ = os.ReadFile(\"../l/lib.txt\")\n",
		"p/in.txt":          "1\n",
		"p/var.txt":         "1\n",
		"p/testdata/of.txt": "1\n",
		"p/p_test.go": `package p

import (
	"os"
	"testing"

	"example.com/calc/l"
)

var inVar, _ = os.ReadFile("var.txt")

var inInit []byte

func init() { inInit, _ = os.ReadFile("in.txt") }

func TestMain(m *testing.M) {
	if _, err := os.ReadFile("../q/testdata/q.txt"); err != nil {
		panic(err)
	}
	if err := os.Chdir("testdata"); err != nil {
		panic(err)
	}
	m.Run()
}

func TestReads(t *testing.T) {
	if _, err := os.ReadFile("of.txt"); err != nil {
		t.Fatal(err)
	}
}

func TestUses(t *testing.T) {
	if len(inVar) == 0 || len(inInit) == 0 || len(l.Lib) == 0 {
		t.Fatal("a file was not read")
	}
}
`,
	}
	a := golang.Go{}.Units(time.Minute, nil)
	for name, content := range a.Files {
		files[name] = string(content)
	}
	for name, content := range files {
		write(t, filepath.Join(dir, name), content)
	}
	e := runner.Exec{ExecPrefix: os.Getenv("TODD_EXEC"), Env: []string{"GOFLAGS="}, Stdin: a.Stdin}

	out, exit, _, err := e.Run(dir, 5*time.Minute, a.Argv)
	if err != nil || exit != 0 {
		t.Fatalf("units helper: exit %d (%v)\n%s", exit, err, out)
	}
	m, err := golang.Go{}.ParseUnits(out)
	if err != nil {
		t.Fatal(err)
	}

	got := map[string]*lang.Reads{}
	for _, u := range m.Units {
		got[u.Test] = u.Read
	}
	want := map[string]*lang.Reads{
		"TestReads": {Files: []string{"l/lib.txt", "p/in.txt", "p/testdata/of.txt", "p/var.txt", "q/testdata/q.txt"}, Stats: []string{"p/testdata"}},
		"TestUses":  {Files: []string{"l/lib.txt", "p/in.txt", "p/var.txt", "q/testdata/q.txt"}, Stats: []string{"p/testdata"}},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("read %+v and %+v, want %+v and %+v", got["TestReads"], got["TestUses"], want["TestReads"], want["TestUses"])
	}
}
