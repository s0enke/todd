package contract

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/golang"
	"github.com/s0enke/todd/internal/runner"
)

// The whole tests a real units helper writes are the ones ParseUnits reads
// (#2060): a table that passes is one, a table with a data set behind a
// panic is not. GOFLAGS is cleared, as for the contract rows (#166).
func TestUnitsHelperWholeTestsAreParsed(t *testing.T) {
	dir := t.TempDir()
	files := map[string]string{
		"go.mod": "module example.com/m\n\ngo 1.24\n",
		"a/a_test.go": "package a\n\nimport \"testing\"\n\n" +
			"func TestEnds(t *testing.T) {\n\tt.Run(\"one\", func(t *testing.T) {})\n\tt.Run(\"two\", func(t *testing.T) {})\n}\n\n" +
			"func TestPanics(t *testing.T) {\n\tt.Run(\"one\", func(t *testing.T) { panic(\"no\") })\n\tt.Run(\"two\", func(t *testing.T) {})\n}\n",
	}
	a := golang.Go{}.Units(time.Minute, nil)
	for name, content := range a.Files {
		files[name] = string(content)
	}
	for name, content := range files {
		write(t, filepath.Join(dir, name), content)
	}
	e := runner.Exec{ExecPrefix: os.Getenv("TODD_EXEC"), Env: []string{"GOFLAGS="}}

	out, exit, _, err := e.Run(dir, 5*time.Minute, a.Argv)
	if err != nil || exit != 0 {
		t.Fatalf("units helper: exit %d (%v)\n%s", exit, err, out)
	}
	m, err := golang.Go{}.ParseUnits(out)
	if err != nil {
		t.Fatal(err)
	}

	if want := []lang.UnitID{{"example.com/m/a", "TestEnds"}}; !slices.Equal(m.Whole, want) {
		t.Errorf("whole tests %v, want %v", m.Whole, want)
	}
	var tests []string
	for _, u := range m.Units {
		tests = append(tests, u.Test)
	}
	slices.Sort(tests)
	if want := []string{"TestEnds/one", "TestEnds/two", "TestPanics/one"}; !slices.Equal(tests, want) {
		t.Errorf("units %q, want %q", tests, want)
	}
}
