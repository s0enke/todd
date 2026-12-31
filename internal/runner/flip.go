package runner

import (
	"errors"
	"fmt"
	"os"

	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/vcs"
)

// Flip is l's interface-flip analysis (#1054) for the edited package at dir
// and the method names the edit adds to each old type, run in a shadow copy
// of root with files set; nil if l has none. It returns the types proved to
// gain no interface; a type left out is treated as a flip (unknown, the
// fail-safe). A command that exits non-zero or times out is no answer,
// whatever it printed (Q148).
func Flip(vcs vcs.VCS, l lang.Language, c Config, root string, files map[string]string) func(dir string, methods map[string][]string) (map[string]bool, error) {
	f, ok := l.(lang.Flipper)
	if !ok {
		return nil
	}
	return func(dir string, methods map[string][]string) (map[string]bool, error) {
		shadow, problem := ShadowWith(vcs, root, files, VendorOf(l)...)
		if problem != "" {
			return nil, errors.New(problem)
		}
		defer func() { _ = os.RemoveAll(shadow) }()
		a := f.FlipCommand(dir, methods)
		if err := WriteFiles(shadow, a.Files); err != nil {
			return nil, err
		}
		stdout, exit, timedOut, err := runAnalysis(c, a, shadow)
		if err != nil {
			return nil, err
		}
		if exit != 0 || timedOut {
			return nil, fmt.Errorf("the interface-flip helper gave no answer (exit %d, timed out: %t)", exit, timedOut)
		}
		return f.ParseFlips(stdout)
	}
}
