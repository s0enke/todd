package golang

import (
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"testing"
)

// Covered maps each profile block that ran to the function around it, by
// the package's sources (#379): a block that did not run (count 0) names
// nothing, a block on a one-line function names it.
func TestCovered(t *testing.T) {
	root := t.TempDir()
	for name, src := range map[string]string{
		"calc.go":  "package calc\n\nfunc Add(a, b int) int {\n\treturn a + b\n}\n\nfunc Sub(a, b int) int {\n\treturn a - b\n}\n\nfunc Mul(a, b int) int {\n\treturn a * b\n}\n\nconst two = 2\n",
		"other.go": "package calc\n\nfunc Neg(n int) int { return -n }\n",
	} {
		if err := os.MkdirAll(filepath.Join(root, "calc"), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(root, "calc", name), []byte(src), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	profile := "mode: set\n" +
		"example.com/calc/calc.go:3.24,5.2 1 1\n" +
		"example.com/calc/calc.go:7.24,9.2 1 0\n" +
		"\n" +
		"example.com/calc/calc.go:11.24,13.2 1 1\n" +
		"example.com/calc/other.go:3.21,3.33 1 1\n"

	got, err := Go{}.Covered(root, "calc", []byte(profile))

	if want := []string{"Add", "Mul", "Neg"}; err != nil || !slices.Equal(got, want) {
		t.Errorf("Covered = %q, %v; want %q", got, err, want)
	}
	for _, bad := range []string{
		"3.24,5.2 1 1", // no file before the position
		"example.com/calc/calc.go:3.24,5.2 1",
		"example.com/calc/calc.go:x.24,5.2 1 1",
		"example.com/calc/gone.go:3.24,5.2 1 1",
	} {
		if got, err := (Go{}).Covered(root, "calc", []byte("mode: set\n"+bad+"\n")); err == nil {
			t.Errorf("profile line %q: got %q, want an error", bad, got)
		}
	}
}

// Covered names the functions in sorted order, not in map order: eight
// functions in reverse order come out sorted by chance once in 40320.
func TestCoveredSorted(t *testing.T) {
	root := t.TempDir()
	names := []string{"H", "G", "F", "E", "D", "C", "B", "A"}
	src, profile := "package calc\n", "mode: set\n"
	for i, name := range names {
		src += "\nfunc " + name + "() {}\n"
		profile += "example.com/calc/calc.go:" + strconv.Itoa(3+2*i) + ".10," + strconv.Itoa(3+2*i) + ".12 1 1\n"
	}
	if err := os.MkdirAll(filepath.Join(root, "calc"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "calc", "calc.go"), []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}

	got, err := Go{}.Covered(root, "calc", []byte(profile))

	if want := slices.Sorted(slices.Values(names)); err != nil || !slices.Equal(got, want) {
		t.Errorf("Covered = %q, %v; want %q", got, err, want)
	}
}
