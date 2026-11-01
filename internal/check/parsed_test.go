package check

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/golang"
)

// catParser parses through the exec prefix: its command adds a byte to the
// file runs and echoes the sources, and each parse names its source.
type catParser struct {
	golang.Go
	runs string
}

func (p catParser) ParseCommand() []string {
	return []string{"sh", "-c", `printf x >> "$1"; cat`, "sh", p.runs}
}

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

	shape, err := parsed(catParser{runs: filepath.Join(t.TempDir(), "runs")}, LoadConfig(), root).Shape([]byte("package calc\n"))

	if err != nil || shape.Skeleton != "parsed:package calc\n" {
		t.Errorf("got %+v, %v", shape, err)
	}
}

// One parse run serves every production and test file of the root; a
// source from elsewhere (e.g. HEAD) takes one more.
func TestParsedOnceForRoot(t *testing.T) {
	root := committed(t, map[string]string{"go.mod": "module example.com/calc\n\ngo 1.24\n", "calc.go": "package calc\n", "calc_test.go": "package calc\n\n// tests\n"})
	runs := filepath.Join(t.TempDir(), "runs")
	l := parsed(catParser{runs: runs}, LoadConfig(), root)

	for _, src := range []string{"package calc\n", "package calc\n\n// tests\n", "package calc // HEAD\n"} {
		if shape, err := l.Shape([]byte(src)); err != nil || shape.Skeleton != "parsed:"+src {
			t.Errorf("got %+v, %v", shape, err)
		}
	}

	if b, _ := os.ReadFile(runs); len(b) != 2 {
		t.Errorf("%d runs, want 2", len(b))
	}
}
