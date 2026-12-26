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
// hold the asked lines (#1810, Q148): uses.php and providers.php each, with
// no code in place of the other one.
func TestStandingWithoutInputFails(t *testing.T) {
	dir := vendored(t, providers)
	argv := php.PHP{}.StandingCommand([]lang.Line{{File: "src/Calc.php", Line: 18}}).Argv
	usesAlone, providersAlone := append([]string{}, argv...), append([]string{}, argv...)
	usesAlone[4], providersAlone[6] = "", ""
	for name, argv := range map[string][]string{"uses.php": usesAlone, "providers.php": providersAlone} {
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
