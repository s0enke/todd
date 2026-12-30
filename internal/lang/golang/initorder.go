package golang

import (
	"cmp"
	_ "embed"
	"encoding/json"
	"errors"

	"github.com/s0enke/todd/internal/lang"
)

//go:embed initorder/main.go
var initOrderSrc []byte

// InitOrderCommand runs the embedded initorder helper (#2230) from the module
// root. It needs only the standard library, so it has no go.mod of its own.
func (Go) InitOrderCommand(pkg string) *lang.Analysis {
	const file = ".todd-initorder/main.go"
	return &lang.Analysis{
		Files: map[string][]byte{file: initOrderSrc},
		Argv:  trimpath("go", "run", "./"+file, "--", pkg),
	}
}

// ParseInitOrder reads the list of the helper. The helper prints nothing when
// it has no order. A null or an empty list is no order either.
func (Go) ParseInitOrder(stdout []byte) ([]string, error) {
	var paths []string
	err := json.Unmarshal(stdout, &paths)
	if len(paths) == 0 {
		err = cmp.Or(err, errors.New("the order of initialization is empty"))
	}
	return paths, err
}
