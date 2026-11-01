package check

import (
	"encoding/json"
	"testing"

	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/golang"
)

// catParser parses through the exec prefix: its command echoes the sources,
// and each parse names its source.
type catParser struct{ golang.Go }

func (catParser) ParseCommand() []string { return []string{"cat"} }

func (catParser) ParseSources(stdout []byte) (map[string]lang.Parsed, error) {
	var sources map[string]string
	err := json.Unmarshal(stdout, &sources)
	parses := map[string]lang.Parsed{}
	for key, src := range sources {
		parses[key] = lang.Parsed{Shape: lang.Shape{Skeleton: "parsed:" + src}}
	}
	return parses, err
}

// An adapter that parses through the exec prefix answers the parse methods
// from its command, not in todd's process (#305).
func TestParsedThroughExec(t *testing.T) {
	root := committed(t, map[string]string{"go.mod": "module example.com/calc\n\ngo 1.24\n", "calc.go": "package calc\n"})

	shape, err := parsed(catParser{}, LoadConfig(), root).Shape([]byte("package calc\n"))

	if err != nil || shape.Skeleton != "parsed:package calc\n" {
		t.Errorf("got %+v, %v", shape, err)
	}
}
