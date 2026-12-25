package golang

import (
	_ "embed"
	"encoding/json"

	"github.com/s0enke/todd/internal/lang"
)

var (
	//go:embed convert/main.go
	convertSrc []byte
	//go:embed convert/go.mod.txt
	convertMod []byte
	//go:embed convert/go.sum.txt
	convertSum []byte
)

// ConversionsCommand runs the embedded conversion helper (#1443) on lines
// as its own module in .todd-convert, so the project's go.mod needs no
// golang.org/x/tools; the asked lines go in .todd-convert/lines.json. The
// dir is fresh: go would build the project's .go files there too, and read
// its vendor dir or go.work (#1481). A go.work above it still counts
// (#1951).
func (Go) ConversionsCommand(lines []lang.Line) *lang.Analysis {
	asked, _ := json.Marshal(lines) // strings and ints: cannot fail
	return &lang.Analysis{
		Fresh: ".todd-convert",
		Files: map[string][]byte{
			".todd-convert/main.go":    convertSrc,
			".todd-convert/go.mod":     convertMod,
			".todd-convert/go.sum":     convertSum,
			".todd-convert/lines.json": asked,
		},
		Argv: trimpath("go", "run", "-C", ".todd-convert", "."),
	}
}

// ParseConversions reads the helper's answer: the conversion lines. The
// helper prints nothing when it has none, which is an error here.
func (Go) ParseConversions(stdout []byte) ([]lang.Line, error) {
	var lines []lang.Line
	err := json.Unmarshal(stdout, &lines)
	return lines, err
}
