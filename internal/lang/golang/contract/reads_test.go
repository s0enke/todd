package contract

import (
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/golang"
	"github.com/s0enke/todd/internal/runner"
)

// The coverage map says which files of the module each unit read (#1528),
// from the test process's own log (#2054): opened, listed or asked for, by the
// path from the module root, also of another package and after a chdir. It
// names the packages that embed files too. GOFLAGS is cleared, as for the
// contract rows (#166).
func TestUnitsSayWhatTheyRead(t *testing.T) {
	dir := t.TempDir()
	files := map[string]string{
		"go.mod":         "module example.com/calc\n\ngo 1.24\n",
		"root.txt":       "1\n",
		"data/in.txt":    "1\n",
		"a/testdata/one": "1\n",
		"a/a_test.go": `package a

import (
	"os"
	"testing"
)

func TestReads(t *testing.T) {
	if _, err := os.ReadFile("testdata/one"); err != nil {
		t.Fatal(err)
	}
	if _, err := os.ReadDir("../data"); err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(".."); err != nil { // t.Chdir reads dirs of its own
		t.Fatal(err)
	}
	if _, err := os.ReadFile("root.txt"); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat("gone.txt"); err == nil {
		t.Fatal("gone.txt is there")
	}
}

func TestReadsNothing(t *testing.T) {}
`,
		"e/in.txt":    "1\n",
		"e/e.go":      "package e\n\nimport _ \"embed\"\n\n//go:embed in.txt\nvar In string\n",
		"e/e_test.go": "package e\n\nimport \"testing\"\n\nfunc TestIn(t *testing.T) {\n\tif In == \"\" {\n\t\tt.Fatal(\"empty\")\n\t}\n}\n",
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
	got := map[string]lang.Reads{}
	for _, u := range m.Units {
		if u.Read == nil {
			t.Fatalf("%s %s does not say what it read", u.Package, u.Test)
		}
		got[u.Test] = *u.Read
	}
	want := map[string]lang.Reads{
		"TestReads":        {Files: []string{"a/testdata/one", "root.txt"}, Dirs: []string{"data"}, Stats: []string{".", "gone.txt"}}, // the chdir asks for its dir
		"TestReadsNothing": {},
		"TestIn":           {}, // the build read the embedded file: Unseen has it
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("read %+v, want %+v", got, want)
	}
	if want := []string{"e/in.txt"}; !slices.Equal(m.Unseen, want) {
		t.Errorf("unseen %q, want %q", m.Unseen, want)
	}
	if want := []string{"example.com/calc/e"}; !slices.Equal(m.Embedding, want) {
		t.Errorf("embedding packages %q, want %q", m.Embedding, want)
	}
}
