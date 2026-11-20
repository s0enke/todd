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
	if s, ok := l.(lang.Stands); ok {
		return answered(l, c, root, files, s.StandingCommand, s.ParseStands)
	}
	return covcache.LinesOnly(Standing(l, c, root, files))
}

// Standing is l's standing answer for covcache.CoveringTests (#852), run
// in a shadow copy of root with files set; nil if l has none.
func Standing(l lang.Language, c Config, root string, files map[string]string) func([]lang.Line) (map[lang.Line][]lang.Line, error) {
	s, ok := l.(lang.Standing)
	if !ok {
		return nil
	}
	return answered(l, c, root, files, s.StandingCommand, s.ParseStanding)
}

// answered runs the standing command of l in a shadow copy of root with
// files set, its command's files written, and parses its stdout.
func answered[T any](l lang.Language, c Config, root string, files map[string]string, command func([]lang.Line) *lang.Analysis, parse func([]byte) (T, error)) func([]lang.Line) (T, error) {
	return func(lines []lang.Line) (T, error) {
		var none T
		shadow, problem := ShadowWith(root, files, VendorOf(l)...)
		if problem != "" {
			return none, errors.New(problem)
		}
		defer func() { _ = os.RemoveAll(shadow) }()
		a := command(lines)
		werr := WriteFiles(shadow, a.Files)
		stdout, _, _, err := c.Run(shadow, c.TestTimeout, a.Argv)
		if err := errors.Join(werr, err); err != nil {
			return none, err
		}
		return parse(stdout)
	}
}
