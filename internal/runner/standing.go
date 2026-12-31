package runner

import (
	"errors"
	"fmt"
	"os"

	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/vcs"
)

// Standing is l's standing answer for covermap.CoveringTests (#852,
// #857), run in a shadow copy of root with files set; nil if l has none. A
// command that exits non-zero or times out is no answer, whatever it
// printed (#1810).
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
		stdout, exit, timedOut, err := runAnalysis(c, a, shadow)
		if err != nil {
			return nil, err
		}
		if exit != 0 || timedOut {
			return nil, fmt.Errorf("the standing helper gave no answer (exit %d, timed out: %t)", exit, timedOut)
		}
		return s.ParseStanding(stdout)
	}
}

// runAnalysis runs a's command in shadow, with a's Stdin on its stdin (Q148).
func runAnalysis(c Config, a *lang.Analysis, shadow string) ([]byte, int, bool, error) {
	e := c.Exec
	e.Stdin = a.Stdin
	stdout, exit, timedOut, err := e.Run(shadow, c.TestTimeout, a.Argv)
	return stdout, exit, timedOut, err
}
