package golang

import (
	"reflect"
	"testing"

	"github.com/s0enke/todd/internal/lang"
)

// A new test file of tests and an import changes nothing but its tests
// (#1196): no helper, decl or added name, the package clause and the
// import included.
func TestTestFileEditFromAnEmptyFileChangesOnlyTests(t *testing.T) {
	const new = "package calc\n\nimport \"testing\"\n\nfunc TestA(t *testing.T) {}\n"
	e, err := Go{}.TestFileEdit(nil, []byte(new))
	if want := (lang.TestFileEdit{Helpers: map[int]bool{}, Methoded: map[string][]string{}}); err != nil || !reflect.DeepEqual(e, want) {
		t.Errorf("got %+v, %v; want %+v", e, err, want)
	}
}
