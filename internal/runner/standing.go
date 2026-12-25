package runner

import (
	"errors"
	"os"

	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/vcs"
)

// Standing is l's standing answer for covcache.CoveringTests (#852,
// #857), run in a shadow copy of root with files set; nil if l has none.
func Standing(vcs vcs.VCS, l lang.Language, c Config, root string, files map[string]string) func([]lang.Line) (map[lang.Line]lang.Stand, error) {
	s, ok := l.(lang.Standing)
	if !ok {
		return nil
	}
	return func(lines []lang.Line) (map[lang.Line]lang.Stand, error) {
		shadow, problem := ShadowWith(vcs, root, files, VendorOf(l)...)
		if problem != "" {
			return nil, errors.New(problem)
		}
		defer func() { _ = os.RemoveAll(shadow) }()
		a := s.StandingCommand(lines)
		if err := WriteFiles(shadow, a.Files); err != nil {
			return nil, err
		}
		stdout, _, _, err := c.Run(shadow, c.TestTimeout, a.Argv)
		if err != nil {
			return nil, err
		}
		return s.ParseStanding(stdout)
	}
}
