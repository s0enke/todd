package golang

import (
	"os"
	"reflect"
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/lang"
)

var _ lang.Standing = Go{}

// The standing command writes the helper into the shadow copy, gives it the
// asked lines on stdin and runs it with go run (Q51's pattern, #852).
func TestStandingCommand(t *testing.T) {
	src, err := os.ReadFile("standing/main.go")
	if err != nil {
		t.Fatal(err)
	}

	a := Go{}.StandingCommand([]lang.Line{{File: "calc/calc.go", Line: 3}})

	want := map[string]string{
		".todd-standing/main.go": string(src),
		"stdin":                  `[{"File":"calc/calc.go","Line":3}]`,
	}
	got := map[string]string{
		".todd-standing/main.go": string(a.Files[".todd-standing/main.go"]),
		"stdin":                  string(a.Stdin),
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("files and stdin %q, want %q", got, want)
	}
	if argv := trimpath("go", "run", "./.todd-standing/main.go"); !slices.Equal(a.Argv, argv) {
		t.Errorf("argv %q, want %q", a.Argv, argv)
	}
}

// ParseStanding reads the helper's answers: each asked line it answers,
// with the lines standing for it, none if nothing uses it. Output that is
// not the helper's JSON is an error.
func TestParseStanding(t *testing.T) {
	got, err := Go{}.ParseStanding([]byte(`[{"File":"calc/calc.go","Line":3,"Lines":[{"File":"calc/calc.go","Line":5}]},{"File":"calc/calc.go","Line":7,"Lines":[]}]` + "\n"))

	want := map[lang.Line]lang.Stand{
		{File: "calc/calc.go", Line: 3}: {Lines: []lang.Line{{File: "calc/calc.go", Line: 5}}},
		{File: "calc/calc.go", Line: 7}: {Lines: []lang.Line{}},
	}
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("got %v (%v), want %v", got, err, want)
	}
	if _, err := (Go{}).ParseStanding([]byte("panic: oops")); err == nil {
		t.Error("not JSON: no error, want one")
	}
}
