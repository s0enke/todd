package toy

import (
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang"
)

var _ lang.MutantReader = Toy{}

// The report says of each mutant what its own run read (#2197): the files and
// the folders that all its tests named, each once. A run that does not end by
// its tests has no record: one with a panic, also beside a failure, and one
// whose package does not build. Neither has a run whose trace does not tell
// what it read, nor a listing, which runs no test.
func TestMutantReads(t *testing.T) {
	const (
		word   = "test_word() {\n\t[ -n \"$(word)\" ]\n}\n"
		again  = "test_again() {\n\t[ -n \"$(word)\" ]\n}\n"
		panics = "test_panics() {\n\t[ -n \"$(word)\" ] || exit 1\n}\n"
	)
	all := func() ([]string, string) { return Toy{}.Mutation("p", nil) }
	for _, c := range []struct {
		name    string
		body    string // of the function word, from line 2 of p/p.toy
		tests   string
		command func() ([]string, string)
		want    map[string]*lang.Reads
	}{
		{"each its own file", "\town=p/own.txt\n\tcat \"${own:-q/q.toy}\"\n", word, all, map[string]*lang.Reads{"p/p.toy:2": {Files: []string{"q/q.toy"}}, "p/p.toy:3": {Files: []string{"p/own.txt"}}}},
		{"a folder, and nothing", "\tx=1\n\tls q\n", word, all, map[string]*lang.Reads{"p/p.toy:2": {Dirs: []string{"q"}}, "p/p.toy:3": {}}},
		{"two tests read a file", "\town=\n\tcat q/q.toy\n", word + again, all, map[string]*lang.Reads{"p/p.toy:2": {Files: []string{"q/q.toy"}}, "p/p.toy:3": {}}},
		{"a panic", "\techo hi\n", panics, all, nil},
		{"a panic after a failure", "\techo hi\n", word + panics, all, nil},
		{"a command that is not there", "\tc=echo\n\t\"${c:-nosuch}\" hi\n", word, all, map[string]*lang.Reads{"p/p.toy:3": {}}},
		{"a trace that does not tell", "\tx=1\n\tcat < q/q.toy\n", word, all, map[string]*lang.Reads{"p/p.toy:3": {}}},
		{"a listing", "\techo hi\n", word, func() ([]string, string) { return Toy{}.MutantList("p", nil) }, nil},
	} {
		t.Run(c.name, func(t *testing.T) {
			dir := t.TempDir()
			for name, src := range map[string]string{
				"p/own.txt":    "mild\n",
				"p/p.toy":      "word() {\n" + c.body + "}\n",
				"p/p_test.toy": ". ./p/p.toy\n" + c.tests,
				"q/q.toy":      "limit() {\n\techo 5\n}\n",
			} {
				fixture.WriteFile(t, filepath.Join(dir, name), src)
			}
			argv, report := c.command()
			cmd := exec.Command(argv[0], argv[1:]...)
			cmd.Dir = dir

			out, err := cmd.CombinedOutput()

			b, rerr := os.ReadFile(filepath.Join(dir, report))
			got := Toy{}.MutantReads(b)
			if err != nil || rerr != nil || !maps.EqualFunc(got, c.want, func(a, b *lang.Reads) bool { return reflect.DeepEqual(a, b) }) {
				t.Errorf("run %q (%v), report %q (%v), want the reads %v", out, err, b, rerr, c.want)
			}
		})
	}
}

// A mutant run has no $toy_trace, the mark of the coverage run (#2197): a test
// that fails only with it catches no mutant.
func TestMutantRunIsNoCoverageRun(t *testing.T) {
	dir := t.TempDir()
	fixture.WriteFile(t, filepath.Join(dir, "calc.toy"), "add() {\n\techo $(($1 + $2))\n}\n")
	fixture.WriteFile(t, filepath.Join(dir, "calc_test.toy"), ". ./calc.toy\ntest_plain() {\n\t[ -z \"$toy_trace\" ]\n}\n")
	argv, report := Toy{}.Mutation(".", nil)
	cmd := exec.Command(argv[0], argv[1:]...)
	cmd.Dir = dir

	out, err := cmd.CombinedOutput()

	b, rerr := os.ReadFile(filepath.Join(dir, report))
	if want := "survived calc.toy 2 \techo $(($1 + $2))\n"; err != nil || rerr != nil || withoutReads(b) != want {
		t.Errorf("run %q (%v), report %q (%v), want %q", out, err, b, rerr, want)
	}
	if read := (Toy{}).MutantReads(b); read["calc.toy:2"] == nil {
		t.Errorf("report %q, want a record of what calc.toy:2 read", b)
	}
}
