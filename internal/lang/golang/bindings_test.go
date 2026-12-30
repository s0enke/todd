package golang

import (
	"os"
	"reflect"
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/lang"
)

var _ lang.Binder = Go{}

// The command writes the bindings helper as its own module, with the go.mod
// and the go.sum of the conversion helper, into the shadow copy, and runs it
// there with go run -C (#2228).
func TestBindingsCommand(t *testing.T) {
	want := map[string]string{}
	for from, to := range map[string]string{"bindings/main.go": ".todd-bindings/main.go", "convert/go.mod.txt": ".todd-bindings/go.mod", "convert/go.sum.txt": ".todd-bindings/go.sum"} {
		src, err := os.ReadFile(from)
		if err != nil {
			t.Fatal(err)
		}
		want[to] = string(src)
	}

	a := Go{}.BindingsCommand()

	got := map[string]string{}
	for name, b := range a.Files {
		got[name] = string(b)
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("files %q, want %q", got, want)
	}
	if a.Fresh != ".todd-bindings" {
		t.Errorf("fresh %q, want .todd-bindings", a.Fresh)
	}
	if argv := trimpath("go", "run", "-C", ".todd-bindings", "."); !slices.Equal(a.Argv, argv) {
		t.Errorf("argv %q, want %q", a.Argv, argv)
	}
}

// ParseBindings reads the answer of the helper: by file and declaration, the
// names and the packages that they come from. No output is an error.
func TestParseBindings(t *testing.T) {
	want := lang.Bindings{"a.go": {"Do": {{Name: "x.F", Path: "m/good"}, {Name: "x.K", Path: "m/good"}}}, "good/good.go": {}}

	got, err := Go{}.ParseBindings([]byte(`{"a.go":{"Do":[{"Name":"x.F","Path":"m/good"},{"Name":"x.K","Path":"m/good"}]},"good/good.go":{}}` + "\n"))

	if err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("got %v (%v), want %v", got, err, want)
	}
	if got, err := (Go{}).ParseBindings(nil); err == nil {
		t.Errorf("no output: got %v, want an error", got)
	}
}
