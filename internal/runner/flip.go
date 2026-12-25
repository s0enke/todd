package runner

import (
	"errors"
	"os"

	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/vcs"
)

// Flip is l's interface-flip analysis (#1054) for the edited package at dir
// and the method names the edit adds to each old type, run in a shadow copy
// of root with files set; nil if l has none. It returns the types proved to
// gain no interface; a type left out is treated as a flip (unknown, the
// fail-safe).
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
		stdout, _, _, err := c.Run(shadow, c.TestTimeout, a.Argv)
		if err != nil {
			return nil, err
		}
		return f.ParseFlips(stdout)
	}
}
