// Package parsing answers a language adapter's parse methods through the
// exec prefix, when the adapter is a lang.Parser (#305).
package parsing

import (
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"time"

	"github.com/s0enke/todd/internal/lang"
)

// Run runs argv from the project root with stdin, as todd runs every tool.
type Run func(stdin []byte, argv []string) ([]byte, error)

// Wrap is l, its parse methods answered by run when l is a lang.Parser.
func Wrap(l lang.Language, root string, run Run) lang.Language {
	if p, ok := l.(lang.Parser); ok {
		w := &parsing{Language: l, parser: p, root: root, run: run}
		if _, ok := l.(lang.Vendored); ok {
			if _, ok := l.(lang.TestsMutator); ok {
				return selecting{vendored{w}}
			}
			return vendored{w}
		}
		return w
	}
	return l
}

// vendored is a parsing that keeps l's lang.Vendored (#287).
type vendored struct{ *parsing }

func (v vendored) Vendor() (dir, lock string) { return v.Language.(lang.Vendored).Vendor() }

// selecting is a vendored parsing that keeps l's lang.TestsMutator and
// lang.CrossTester (#477). shortcut: it takes a vendored TestsMutator to be
// a CrossTester too, as PHP is; split it when an adapter is only one.
type selecting struct{ vendored }

func (s selecting) TestsMutation(dir string, funcs, tests []string, limit time.Duration) ([]string, string) {
	return s.Language.(lang.TestsMutator).TestsMutation(dir, funcs, tests, limit)
}

func (s selecting) MutationRuns(dir, path string) bool {
	return s.Language.(lang.CrossTester).MutationRuns(dir, path)
}

// parsing answers the parse methods of a lang.Parser: the first parse runs
// over every production and test file of root too, as the coverage cache
// reads them all; a source from elsewhere runs alone.
type parsing struct {
	lang.Language
	parser lang.Parser
	root   string
	run    Run
	parses map[string]lang.Parsed // by key; nil before the first parse
}

func (p *parsing) Shape(src []byte) (lang.Shape, error) {
	parse, err := p.parse(src)
	return parse.Shape, err
}

func (p *parsing) Tests(src []byte) (map[string]string, error) {
	parse, err := p.parse(src)
	return parse.Tests, err
}

func (p *parsing) NonTests(src []byte) (string, error) {
	parse, err := p.parse(src)
	return parse.NonTests, err
}

func (p *parsing) StatementLines(src []byte) (map[int]int, error) {
	parse, err := p.parse(src)
	return parse.Stmts, err
}

// ChangedFuncs: the functions of the parse's shape whose lines hold a change.
func (p *parsing) ChangedFuncs(src []byte, changed map[int]bool) ([]string, error) {
	parse, err := p.parse(src)
	names := map[string]bool{}
	for line := range changed {
		name := ""
		for n, f := range parse.Shape.Funcs {
			if f.From <= line && line <= f.To {
				name = n
			}
		}
		if name == "" {
			return nil, err
		}
		names[name] = true
	}
	return slices.Sorted(maps.Keys(names)), err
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
	stdin, _ := json.Marshal(sources)
	stdout, err2 := p.run(stdin, p.parser.ParseCommand())
	parses, err3 := p.parser.ParseSources(stdout)
	maps.Copy(p.parses, parses)
	parse, ok := p.parses[key(src)]
	if !ok {
		err3 = errors.Join(err3, errors.New("the parser could not parse the source"))
	}
	return parse, errors.Join(err, err2, err3)
}

// rootSources adds the production and test files under root to sources.
func (p *parsing) rootSources(sources map[string]string) error {
	return fs.WalkDir(os.DirFS(p.root), ".", func(path string, d fs.DirEntry, err error) error {
		if k := p.Classify(path); err == nil && d.Type().IsRegular() && (k == lang.Production || k == lang.Test) {
			b, err := os.ReadFile(filepath.Join(p.root, path))
			sources[key(b)] = string(b)
			return err
		}
		return err
	})
}

// key is a source's key in a parse run: its hash.
func key(src []byte) string { return fmt.Sprintf("%x", sha256.Sum256(src)) }
