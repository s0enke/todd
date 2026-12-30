package golang

import (
	"cmp"
	_ "embed"
	"encoding/json"
	"errors"

	"github.com/s0enke/todd/internal/lang"
)

//go:embed bindings/main.go
var bindingsSrc []byte

// BindingsCommand runs the embedded bindings helper (#2228) as its own module
// in .todd-bindings, for the reasons of ConversionsCommand. The two helpers
// need the same modules, so they share a go.mod and a go.sum.
func (Go) BindingsCommand() *lang.Analysis {
	return &lang.Analysis{
		Fresh: ".todd-bindings",
		Files: map[string][]byte{
			".todd-bindings/main.go": bindingsSrc,
			".todd-bindings/go.mod":  convertMod,
			".todd-bindings/go.sum":  convertSum,
		},
		Argv: trimpath("go", "run", "-C", ".todd-bindings", "."),
	}
}

// ParseBindings reads the answer of the helper. The helper prints nothing
// when it has none, which is an error here, as null is.
func (Go) ParseBindings(stdout []byte) (lang.Bindings, error) {
	var found lang.Bindings
	err := json.Unmarshal(stdout, &found)
	if found == nil {
		err = cmp.Or(err, errors.New("the bindings are null"))
	}
	return found, err
}
