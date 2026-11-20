package runner

import (
	"errors"
	"os"

	"github.com/s0enke/todd/internal/covcache"
	"github.com/s0enke/todd/internal/lang"
)

// StandingBy is l's standing answer as lang.Stand (#857); nil if l has
// none.
func StandingBy(l lang.Language, c Config, root string, files map[string]string) func([]lang.Line) (map[lang.Line]lang.Stand, error) {
	return covcache.LinesOnly(Standing(l, c, root, files))
}

// Standing is l's standing answer for covcache.CoveringTests (#852), run
// in a shadow copy of root with files set; nil if l has none.
func Standing(l lang.Language, c Config, root string, files map[string]string) func([]lang.Line) (map[lang.Line][]lang.Line, error) {
	s, ok := l.(lang.Standing)
	if !ok {
		return nil
	}
	return func(lines []lang.Line) (map[lang.Line][]lang.Line, error) {
		shadow, problem := ShadowWith(root, files, VendorOf(l)...)
		if problem != "" {
			return nil, errors.New(problem)
		}
		defer func() { _ = os.RemoveAll(shadow) }()
		a := s.StandingCommand(lines)
		werr := WriteFiles(shadow, a.Files)
		stdout, _, _, err := c.Run(shadow, c.TestTimeout, a.Argv)
		if err := errors.Join(werr, err); err != nil {
			return nil, err
		}
		return s.ParseStanding(stdout)
	}
}
