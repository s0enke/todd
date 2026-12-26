//go:build php

package contract

import (
	"errors"
	"os/exec"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/php"
)

// The standing helper fails and says why on stderr if its stdin does not
// hold the asked lines (#1810, Q148): uses.php as the command runs it, and
// providers.php with no code in place of uses.php before it.
func TestStandingWithoutInputFails(t *testing.T) {
	dir := vendored(t, providers)
	a := php.PHP{}.StandingCommand([]lang.Line{{File: "src/Calc.php", Line: 18}})
	alone := append(append([]string{}, a.Argv[:len(a.Argv)-1]...), "")
	for name, argv := range map[string][]string{"uses.php": a.Argv, "providers.php": alone} {
		for _, stdin := range []string{"", `[{"File"`} {
			cmd := exec.Command(argv[0], argv[1:]...)
			cmd.Dir = dir
			cmd.Stdin = strings.NewReader(stdin)

			stdout, err := cmd.Output()

			var failed *exec.ExitError
			if !errors.As(err, &failed) || len(failed.Stderr) == 0 || len(stdout) != 0 {
				t.Errorf("%s with stdin %q: %v, stdout %q; want a failed run that says why on stderr", name, stdin, err, stdout)
			}
		}
	}
}
