package parsing

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
)

// catParser parses through the exec prefix: its command adds a byte to the
// file runs, its input to the file inputs (if set) and echoes the sources,
// and each parse names its source.
type catParser struct {
	toy.Toy
	runs, inputs string
}

func (p catParser) ParseCommand() []string {
	return []string{"sh", "-c", `printf x >> "$1"; tee -a "${2:-/dev/null}"`, "sh", p.runs, p.inputs}
}

func (catParser) ParseSources(stdout []byte) (map[string]lang.Parsed, error) {
	var sources map[string]string
	err := json.Unmarshal(stdout, &sources)
	parses := map[string]lang.Parsed{}
	for key, src := range sources {
		if strings.Contains(src, "broken") {
			continue
		}
		parses[key] = lang.Parsed{
			Shape:    lang.Shape{Skeleton: "parsed:" + src, Funcs: map[string]lang.Func{"Add": {From: 3, To: 5}, "Sub": {From: 7, To: 9}}},
			Tests:    map[string]string{"Test": src},
			NonTests: "non:" + src,
			Stmts:    map[int]int{1: len(src)},
		}
	}
	return parses, err
}

// project writes files into a new root, and runs commands there as todd
// does, with no exec prefix.
func project(t *testing.T, files map[string]string) (string, Run) {
	root := t.TempDir()
	for name, content := range files {
		if err := os.WriteFile(filepath.Join(root, name), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return root, func(stdin []byte, argv []string) ([]byte, error) {
		cmd := exec.Command(argv[0], argv[1:]...)
		cmd.Dir, cmd.Stdin = root, bytes.NewReader(stdin)
		return cmd.Output()
	}
}

// An adapter that parses through the exec prefix answers the parse methods
// from its command, not in todd's process (#305).
func TestThroughExec(t *testing.T) {
	root, run := project(t, map[string]string{"calc.toy": "package calc\n"})

	shape, err := Wrap(catParser{runs: filepath.Join(t.TempDir(), "runs")}, root, run).Shape([]byte("package calc\n"))

	if err != nil || shape.Skeleton != "parsed:package calc\n" {
		t.Errorf("got %+v, %v", shape, err)
	}
}

// One parse run serves every production and test file of the root, and
// nothing else there; a source from elsewhere (e.g. HEAD) takes one more.
func TestOnceForRoot(t *testing.T) {
	root, run := project(t, map[string]string{"calc.toy": "package calc\n", "calc_test.toy": "package calc\n\n// tests\n", "NOTES": "notes\n"})
	dir := t.TempDir()
	runs, inputs := filepath.Join(dir, "runs"), filepath.Join(dir, "inputs")
	if err := os.Mkdir(filepath.Join(root, "dir.toy"), 0o755); err != nil { // classified, but no file
		t.Fatal(err)
	}
	l := Wrap(catParser{runs: runs, inputs: inputs}, root, run)

	for _, src := range []string{"package calc // HEAD\n", "package calc\n", "package calc\n\n// tests\n", "package calc // other\n"} {
		if shape, err := l.Shape([]byte(src)); err != nil || shape.Skeleton != "parsed:"+src {
			t.Errorf("got %+v, %v", shape, err)
		}
	}

	if b, _ := os.ReadFile(runs); len(b) != 2 {
		t.Errorf("%d runs, want 2", len(b))
	}
	if b, _ := os.ReadFile(inputs); bytes.Contains(b, []byte("notes")) {
		t.Errorf("NOTES parsed: %s", b)
	}
}

// The other parse methods come from the same parse.
func TestParseMethods(t *testing.T) {
	root, run := project(t, nil)
	l := Wrap(catParser{runs: filepath.Join(t.TempDir(), "runs")}, root, run)
	src := []byte("package calc\n")

	tests, err1 := l.Tests(src)
	nonTests, err2 := l.NonTests(src)
	stmts, err3 := l.StatementLines(src)

	if err := errors.Join(err1, err2, err3); err != nil || tests["Test"] != string(src) || nonTests != "non:"+string(src) || stmts[1] != len(src) {
		t.Errorf("got %v, %q, %v, %v", tests, nonTests, stmts, err)
	}
}

// ChangedFuncs names the functions whose lines hold a change, from the
// parse; a change outside every function means the whole package (nil).
func TestChangedFuncs(t *testing.T) {
	root, run := project(t, nil)
	l := Wrap(catParser{runs: filepath.Join(t.TempDir(), "runs")}, root, run)
	for _, c := range []struct {
		changed map[int]bool
		want    []string
	}{
		{map[int]bool{3: true}, []string{"Add"}},
		{map[int]bool{5: true, 9: true}, []string{"Add", "Sub"}},
		{map[int]bool{5: true, 6: true}, nil},
		{nil, nil},
	} {
		got, err := l.ChangedFuncs([]byte("package calc\n"), c.changed)
		if err != nil || !slices.Equal(got, c.want) || (got == nil) != (c.want == nil) {
			t.Errorf("%v: got %#v, %v, want %#v", c.changed, got, err, c.want)
		}
	}
}

// A source the parser cannot parse is an error, as in toy.
func TestUnparsable(t *testing.T) {
	root, run := project(t, nil)

	_, err := Wrap(catParser{runs: filepath.Join(t.TempDir(), "runs")}, root, run).Shape([]byte("package calc broken\n"))

	if err == nil {
		t.Error("got no error")
	}
}

// A root todd cannot read is an error, not a panic.
func TestMissingRoot(t *testing.T) {
	root := filepath.Join(t.TempDir(), "gone")
	run := func([]byte, []string) ([]byte, error) { return nil, nil }

	_, err := Wrap(catParser{}, root, run).Shape([]byte("package calc\n"))

	if err == nil {
		t.Error("got no error")
	}
}

// Toy is no lang.Parser: Wrap returns it unchanged, and it parses in todd's
// process.
func TestNonParserInProcess(t *testing.T) {
	if l := Wrap(toy.Toy{}, t.TempDir(), nil); l != (toy.Toy{}) {
		t.Errorf("got %#v", l)
	}
}
