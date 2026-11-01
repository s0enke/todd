package check

import (
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path/filepath"

	"github.com/s0enke/todd/internal/lang"
)

// parsed is l, its parse methods answered through the exec prefix when l is
// a lang.Parser (#305).
func parsed(l lang.Language, c Config, root string) lang.Language {
	p, _ := l.(lang.Parser)
	return &parsing{Language: l, parser: p, c: c, root: root}
}

// parsing answers the parse methods of a lang.Parser: the first parse runs
// over every production and test file of root too, as the coverage cache
// reads them all; a source from elsewhere runs alone.
type parsing struct {
	lang.Language
	parser lang.Parser
	c      Config
	root   string
	parses map[string]lang.Parsed // by key; nil before the first parse
}

func (p *parsing) Shape(src []byte) (lang.Shape, error) {
	parse, err := p.parse(src)
	return parse.Shape, err
}

func (p *parsing) parse(src []byte) (lang.Parsed, error) {
	sources := map[string]string{key(src): string(src)}
	var err error
	if p.parses == nil {
		p.parses = map[string]lang.Parsed{}
		err = p.rootSources(sources)
	}
	if parse, ok := p.parses[key(src)]; ok {
		return parse, nil
	}
	p.c.stdin, _ = json.Marshal(sources)
	stdout, _, _, err2 := run(p.c, p.root, p.c.testTimeout, p.parser.ParseCommand())
	parses, err3 := p.parser.ParseSources(stdout)
	maps.Copy(p.parses, parses)
	return p.parses[key(src)], errors.Join(err, err2, err3)
}

// rootSources adds the production and test files under root to sources.
func (p *parsing) rootSources(sources map[string]string) error {
	return fs.WalkDir(os.DirFS(p.root), ".", func(path string, d fs.DirEntry, err error) error {
		if k := p.Classify(path); err != nil || !d.Type().IsRegular() || k != lang.Production && k != lang.Test {
			return err
		}
		b, err := os.ReadFile(filepath.Join(p.root, path))
		sources[key(b)] = string(b)
		return err
	})
}

// key is a source's key in a parse run: its hash.
func key(src []byte) string { return fmt.Sprintf("%x", sha256.Sum256(src)) }
