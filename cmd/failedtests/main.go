// Command failedtests prints, of a go test -json stream on stdin, the
// output of each failed test and of each package that failed outside any
// test (#937): CI keeps the stream, its log shows only what failed. It is
// display only: go test's exit code is the verdict.
package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"

	"github.com/s0enke/todd/internal/lang"
)

func main() {
	failed(os.Stdin, os.Stdout)
}

// event is what failed reads of a test2json event.
type event struct {
	Action, Package, Test, Output string
}

// failed prints to w the output of each test (or package, with no test)
// of stream r whose Action is fail; a line that does not decode ends it.
func failed(r io.Reader, w io.Writer) {
	outputs := map[lang.UnitID][]string{}
	d := json.NewDecoder(r)
	var e event
	for d.Decode(&e) == nil {
		k := lang.UnitID{e.Package, e.Test}
		switch e.Action {
		case "output":
			outputs[k] = append(outputs[k], e.Output)
		case "fail":
			for _, line := range outputs[k] {
				_, _ = fmt.Fprint(w, line) // display only
			}
		}
		e = event{}
	}
}
