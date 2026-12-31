package golang

import (
	"os"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/lang"
)

var _ lang.Converting = Go{}

// The conversions command writes the helper as its own module, pinned by
// its go.mod and go.sum, into the shadow copy, and runs it there with go run
// -C, the asked lines on stdin (#1443).
func TestConversionsCommand(t *testing.T) {
	want := map[string]string{"stdin": `[{"File":"calc/calc.go","Line":3},{"File":"shapes/shapes.go","Line":5}]`}
	for from, to := range map[string]string{"convert/main.go": ".todd-convert/main.go", "convert/go.mod.txt": ".todd-convert/go.mod", "convert/go.sum.txt": ".todd-convert/go.sum"} {
		src, err := os.ReadFile(from)
		if err != nil {
			t.Fatal(err)
		}
		want[to] = string(src)
	}

	a := Go{}.ConversionsCommand([]lang.Line{{File: "calc/calc.go", Line: 3}, {File: "shapes/shapes.go", Line: 5}})

	got := map[string]string{"stdin": string(a.Stdin)}
	for name, b := range a.Files {
		got[name] = string(b)
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("files and stdin %q, want %q", got, want)
	}
	if argv := trimpath("go", "run", "-C", ".todd-convert", "."); !slices.Equal(a.Argv, argv) {
		t.Errorf("argv %q, want %q", a.Argv, argv)
	}
}

// ParseConversions reads the helper's answer: the conversion lines, none
// for null. No output, as when the helper had no answer, is an error.
func TestParseConversions(t *testing.T) {
	for _, c := range []struct {
		name    string
		stdout  string
		want    []lang.Line
		wantErr bool
	}{
		{"an answer", `[{"File":"calc/calc.go","Line":5}]` + "\n", []lang.Line{{File: "calc/calc.go", Line: 5}}, false},
		{"none", "null\n", nil, false},
		{"no output", "", nil, true},
	} {
		t.Run(c.name, func(t *testing.T) {
			got, err := Go{}.ParseConversions([]byte(c.stdout))

			if (err != nil) != c.wantErr || !slices.Equal(got, c.want) {
				t.Errorf("got %v (%v), want %v (error %v)", got, err, c.want, c.wantErr)
			}
		})
	}
}

// The helper's go.mod requires x/tools, and each module at the version
// todd's go.mod does. Its go.sum holds both lines of each, and only lines
// todd's go.sum holds: the helper builds against what todd's own tests
// compile it with.
func TestConversionsHelperPins(t *testing.T) {
	read := func(name string) string {
		b, err := os.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	required := func(gomod string) map[string]string {
		out := map[string]string{}
		for l := range strings.Lines(gomod) {
			if f := strings.Fields(strings.TrimPrefix(l, "require ")); len(f) >= 2 && strings.HasPrefix(f[0], "golang.org/x/") {
				out[f[0]] = f[1]
			}
		}
		return out
	}
	todd, helper := required(read("../../../go.mod")), required(read("convert/go.mod.txt"))
	if helper["golang.org/x/tools"] == "" {
		t.Error("the helper's go.mod does not require golang.org/x/tools")
	}
	helperSum := read("convert/go.sum.txt")
	for path, version := range helper {
		if todd[path] != version {
			t.Errorf("the helper requires %s %s, todd %q", path, version, todd[path])
		}
		for _, of := range []string{version, version + "/go.mod"} {
			if !strings.Contains(helperSum, path+" "+of+" h1:") {
				t.Errorf("the helper's go.sum lacks %s %s", path, of)
			}
		}
	}
	sum := read("../../../go.sum")
	for l := range strings.Lines(helperSum) {
		if !strings.Contains(sum, l) {
			t.Errorf("todd's go.sum lacks %q", l)
		}
	}
}
