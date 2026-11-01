package check

import (
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/s0enke/todd/internal/lang"
)

// parsed is l, its parse methods answered through the exec prefix when l is
// a lang.Parser (#305).
func parsed(l lang.Language, c Config, root string) lang.Language {
	return parsing{l, l.(lang.Parser), c, root}
}

// parsing answers the parse methods of a lang.Parser.
type parsing struct {
	lang.Language
	parser lang.Parser
	c      Config
	root   string
}

func (p parsing) Shape(src []byte) (lang.Shape, error) {
	parse, err := p.parse(src)
	return parse.Shape, err
}

// parse runs the parse command on src, keyed by its hash.
func (p parsing) parse(src []byte) (lang.Parsed, error) {
	key := fmt.Sprintf("%x", sha256.Sum256(src))
	p.c.stdin, _ = json.Marshal(map[string]string{key: string(src)})
	stdout, _, _, err := run(p.c, p.root, p.c.testTimeout, p.parser.ParseCommand())
	parses, err2 := p.parser.ParseSources(stdout)
	return parses[key], errors.Join(err, err2)
}
