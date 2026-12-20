package toy

import (
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// A line inside a function whose first non-blank character is "#" is a
// comment, no code (#1648), as outside one: it is not in the body, no
// statement, and no mutant removes it.
const commented = "add() {\n\t# the sum\n\techo $(($1 + $2))\n}\n"

func TestShapeLeavesACommentInAFunctionOut(t *testing.T) {
	got, err := Toy{}.Shape([]byte(commented))

	f := got.Funcs["add"]
	if err != nil || f.Body != "add() {\n\techo $(($1 + $2))\n}\n" || f.From != 1 || f.To != 4 {
		t.Errorf("got %+v (%v)", got, err)
	}
}

func TestStatementLinesLeaveACommentInAFunctionOut(t *testing.T) {
	got, err := Toy{}.StatementLines([]byte(commented))

	if want := map[int]int{3: 3}; err != nil || !maps.Equal(got, want) {
		t.Errorf("got %v (%v), want %v", got, err, want)
	}
}

func TestMutantListLeavesACommentInAFunctionOut(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "calc.toy"), []byte(commented), 0o644); err != nil {
		t.Fatal(err)
	}
	argv, report := Toy{}.MutantList(".", nil)
	cmd := exec.Command(argv[0], argv[1:]...)
	cmd.Dir = dir

	out, err := cmd.CombinedOutput()

	got, rerr := os.ReadFile(filepath.Join(dir, report))
	if want := "killed calc.toy 3 \techo $(($1 + $2))\n"; err != nil || rerr != nil || string(got) != want {
		t.Errorf("run %q (%v), report %q (%v), want %q", out, err, got, rerr, want)
	}
}
