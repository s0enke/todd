package runner

import (
	"errors"
	"os"

	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/toddignore"
)

// Flip is l's interface-flip analysis (#1054) for the edited package at dir
// and the method names the edit adds to each old type, run in a shadow copy
// of root with files set; nil if l has none. It returns the types proved to
// gain no interface; a type left out is treated as a flip (unknown, the
// fail-safe).
func Flip(l lang.Language, c Config, root string, files map[string]string) func(dir string, methods map[string][]string) (map[string]bool, error) {
	f, ok := l.(lang.Flipper)
	if !ok {
		return nil
	}
	return func(dir string, methods map[string][]string) (map[string]bool, error) {
		shadow, problem := ShadowWith(toddignore.VCS, root, files, VendorOf(l)...)
		if problem != "" {
			return nil, errors.New(problem)
		}
		defer func() { _ = os.RemoveAll(shadow) }()
		a := f.FlipCommand(dir, methods)
		werr := WriteFiles(shadow, a.Files)
		stdout, _, _, err := c.Run(shadow, c.TestTimeout, a.Argv)
		if err := errors.Join(werr, err); err != nil {
			return nil, err
		}
		return f.ParseFlips(stdout)
	}
}
