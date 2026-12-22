package base

import (
	"fmt"
	"strings"

	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
)

// TestPackagesIn are the test packages t's listing of the tree in dir
// gives; a problem if the listing fails, times out or does not parse.
func TestPackagesIn(l lang.Language, t lang.TestPackager, c runner.Config, dir string) ([]string, string) {
	argv := l.DepsCommand()
	stdout, exit, timedOut, err := c.Run(dir, c.TestTimeout, argv)
	if err == nil && exit == 0 && !timedOut {
		var dirs []string
		if dirs, err = t.ParseTestPackages(stdout); err == nil {
			return dirs, ""
		}
	}
	return nil, fmt.Sprintf("the dependency listing %q failed (exit %d, timed out %v, %v), so a testing helper's kind is unknown (Q104): fix what makes it fail, or go back to the last commit with git restore", strings.Join(argv, " "), exit, timedOut, err)
}
