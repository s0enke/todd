package cycle

import (
	"testing"

	"github.com/s0enke/todd/internal/lang/golang"
)

// A new test file that holds code which runs on its own, or extends an old
// type, holds other tests changed too: Go's TestFileEdit names no such add
// in Added, so the file's code next to its tests is read as the edit that
// deletes it (roborev 1579 F1, F2; #1538).
func TestOthersChangedInANewFileWithCodeThatRuns(t *testing.T) {
	const (
		head = "package sub\n\nimport \"testing\"\n\n"
		sub  = "func TestSub(t *testing.T) {\n\tif Sub() != 2 {\n\t\tt.Fatal()\n\t}\n}\n"
	)
	for name, code := range map[string]string{
		"a method on an old type": "func (Calc) String() string { return \"\" }\n",
		"a var":                   "var _ = Sub\n",
		"an Example":              "func ExampleSub() {}\n",
		"a Fuzz":                  "func FuzzSub(f *testing.F) {}\n",
	} {
		if !OthersChanged(golang.Go{}, nil, []byte(head+sub+code), []string{"TestSub"}) {
			t.Errorf("%s: got unchanged, want changed", name)
		}
	}
}
