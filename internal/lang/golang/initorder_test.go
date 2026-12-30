package golang

import (
	"os"
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/lang"
)

var _ lang.InitOrderer = Go{}

// The command writes the initorder helper into the shadow copy and runs it
// there for one test package (#2230). The path of the package is no source file
// of go run, also if it ends in .go.
func TestInitOrderCommand(t *testing.T) {
	src, err := os.ReadFile("initorder/main.go")
	if err != nil {
		t.Fatal(err)
	}

	a := Go{}.InitOrderCommand("m/ord/p.go")

	if len(a.Files) != 1 || string(a.Files[".todd-initorder/main.go"]) != string(src) {
		t.Errorf("files %q, want the helper as .todd-initorder/main.go alone", a.Files)
	}
	if argv := trimpath("go", "run", "./.todd-initorder/main.go", "--", "m/ord/p.go"); !slices.Equal(a.Argv, argv) {
		t.Errorf("argv %q, want %q", a.Argv, argv)
	}
}

// ParseInitOrder reads the list of the helper. No output, null and an empty
// list are errors: they are no order.
func TestParseInitOrder(t *testing.T) {
	got, err := Go{}.ParseInitOrder([]byte(`["runtime","m/ord/a"]` + "\n"))

	if want := []string{"runtime", "m/ord/a"}; err != nil || !slices.Equal(got, want) {
		t.Errorf("got %q (%v), want %q", got, err, want)
	}
	for _, out := range []string{"", "null\n", "[]\n"} {
		if got, err := (Go{}).ParseInitOrder([]byte(out)); err == nil {
			t.Errorf("%q: got %q, want an error", out, got)
		}
	}
}
