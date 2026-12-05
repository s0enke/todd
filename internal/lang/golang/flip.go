package golang

import (
	_ "embed"
	"encoding/json"

	"github.com/s0enke/todd/internal/lang"
)

//go:embed flip/main.go
var flipSrc []byte

// FlipCommand runs the embedded interface-flip analyzer (#1054) on the edited
// package at dir, for the method names the edit adds to each old type. The
// program source and the asked input go in .todd-flip/.
func (Go) FlipCommand(dir string, methods map[string][]string) *lang.Analysis {
	in, _ := json.Marshal(struct {
		Dir     string
		Methods map[string][]string
	}{dir, methods}) // strings and slices of strings: cannot fail
	return &lang.Analysis{
		Files: map[string][]byte{".todd-flip/main.go": flipSrc, ".todd-flip/input.json": in},
		Argv:  trimpath("go", "run", "./.todd-flip/main.go"),
	}
}

// ParseFlips reads the interface-flip analysis's JSON (type name -> verdict)
// and returns the types it proved gain no interface (#1054). A type marked
// flip or unknown is left out, so the caller treats it as a flip; broken
// output is an error, and the caller then treats every type as a flip
// (unknown counts as a flip, the fail-safe).
func (Go) ParseFlips(stdout []byte) (map[string]bool, error) {
	var verdicts map[string]string
	if err := json.Unmarshal(stdout, &verdicts); err != nil {
		return nil, err
	}
	noFlip := map[string]bool{}
	for name, verdict := range verdicts {
		if verdict == "noflip" {
			noFlip[name] = true
		}
	}
	return noFlip, nil
}
