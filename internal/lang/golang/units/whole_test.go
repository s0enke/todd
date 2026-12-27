package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

// The output names the tests that ran whole to their end, passing: their
// data sets in it are all they have (#2060). One that fails or panics may
// have more, and a data set that does not run again by its name has no
// result, so its test is not named. A benchmark runs no test.
func TestRunNamesTheTestsThatRanWhole(t *testing.T) {
	dir := t.TempDir()
	writeFiles(t, dir, map[string]string{
		"go.mod": "module example.com/m\n\ngo 1.24\n",
		"a/a_test.go": `package a

import (
	"os"
	"strconv"
	"testing"
)

func TestPlain(t *testing.T) {}

func TestTable(t *testing.T) {
	t.Run("one", func(t *testing.T) {})
	t.Run("two", func(t *testing.T) {})
}

func TestFails(t *testing.T) {
	t.Run("one", func(t *testing.T) { t.Fatal("no") })
}

func TestPanics(t *testing.T) {
	t.Run("one", func(t *testing.T) { panic("no") })
	t.Run("two", func(t *testing.T) {})
}

func TestNewNameEachRun(t *testing.T) {
	t.Run(strconv.Itoa(os.Getpid()), func(t *testing.T) {})
}

func BenchmarkA(b *testing.B) {}
`,
	})
	t.Chdir(dir)
	out, err := os.Create(filepath.Join(t.TempDir(), "out.json"))
	if err != nil {
		t.Fatal(err)
	}
	stdout := os.Stdout
	os.Stdout = out

	err = run("1m")

	os.Stdout = stdout
	_ = out.Close()
	b, _ := os.ReadFile(out.Name())
	var got struct{ Whole [][2]string }
	if err != nil || json.Unmarshal(b, &got) != nil {
		t.Fatalf("run: %v, output %q", err, b)
	}
	if want := [][2]string{{"example.com/m/a", "TestPlain"}, {"example.com/m/a", "TestTable"}}; !slices.Equal(got.Whole, want) {
		t.Errorf("whole tests %v, want %v", got.Whole, want)
	}
}
