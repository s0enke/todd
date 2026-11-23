package golang

import (
	_ "embed"
	"encoding/json"

	"github.com/s0enke/todd/internal/lang"
)

//go:embed standing/main.go
var standingSrc []byte

// StandingCommand runs the embedded standing helper (#852, Q102) on
// lines: what stands for each line of a declaration, its uses. The asked
// lines go in .todd-standing/lines.json.
func (Go) StandingCommand(lines []lang.Line) *lang.Analysis {
	asked, _ := json.Marshal(lines) // strings and ints: cannot fail
	return &lang.Analysis{
		Files: map[string][]byte{".todd-standing/main.go": standingSrc, ".todd-standing/lines.json": asked},
		Argv:  trimpath("go", "run", "./.todd-standing/main.go"),
	}
}

// ParseStanding reads the helper's answers: each asked line of a
// declaration with the lines standing for it, none if nothing uses it.
func (Go) ParseStanding(stdout []byte) (map[lang.Line]lang.Stand, error) {
	var answers []struct {
		lang.Line
		Lines []lang.Line
	}
	if err := json.Unmarshal(stdout, &answers); err != nil {
		return nil, err
	}
	out := map[lang.Line]lang.Stand{}
	for _, a := range answers {
		out[a.Line] = lang.Stand{Lines: a.Lines}
	}
	return out, nil
}
