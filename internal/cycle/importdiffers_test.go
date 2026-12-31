package cycle

import (
	"testing"

	"github.com/s0enke/todd/internal/lang/toy"
)

// Each of these readers compares the imports of a file and is strict: with
// another import no file is the same, whatever the code uses. So they need
// no bindings (#2232). One that ignores a changed import needs them.
func TestAnotherImportIsAnotherFile(t *testing.T) {
	const (
		file  = "calc_test.toy"
		good  = ". ./good.toy\n"
		bad   = ". ./bad.toy\n"
		a     = "test_a() {\nassert 1\n}\n"
		aMore = "test_a() {\nassert 1\nassert 2\n}\n"
		aLess = "test_a() {\nassert 2\n}\n"
	)
	root, git := inMemory(t, map[string]string{file: good + a}, map[string]string{file: bad + a})

	if CodeUnchangedSince(git, importing{}, root, git.HeadID) {
		t.Error("CodeUnchangedSince: the tree is unchanged")
	}
	if CodeUnchangedBy(importing{}, root, file, good+a) {
		t.Error("CodeUnchangedBy: the edit changes no code")
	}
	if got, ok := OwnTouched(toy.Toy{}, []byte(good+a), []byte(bad+aMore), []byte(good+aLess)); ok {
		t.Errorf("OwnTouched: the edit touches only %v", got)
	}
	if !OthersChanged(toy.Toy{}, []byte(good+a), []byte(bad+aMore), []string{"test_a"}) {
		t.Error("OthersChanged: nothing besides test_a changed")
	}
}
