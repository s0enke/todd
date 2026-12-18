package cycle

import (
	"testing"

	"github.com/s0enke/todd/internal/lang/golang"
)

// A new test file with a type or const besides the named test holds other
// tests changed: the edit that deletes the file reports it in Decls alone
// (#1538).
func TestOthersChangedInANewFileWithADecl(t *testing.T) {
	const file = "package sub\n\nimport \"testing\"\n\nconst want = 2\n\nfunc TestSub(t *testing.T) {\n\tif Sub() != want {\n\t\tt.Fatal()\n\t}\n}\n"
	if !OthersChanged(golang.Go{}, nil, []byte(file), []string{"TestSub"}) {
		t.Error("got unchanged, want changed")
	}
}
