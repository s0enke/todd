package php

import (
	"os"
	"reflect"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/lang"
)

// The standing command runs uses.php's answer for the suites (#856), then
// providers.php's under the coverage driver (#857), each script without its
// open tag as -r takes it; the asked lines go to both on stdin, which the
// command reads one time (#1810).
func TestStandingCommand(t *testing.T) {
	uses, err := os.ReadFile("uses.php")
	if err != nil {
		t.Fatal(err)
	}

	a := PHP{Suites: "unit"}.StandingCommand([]lang.Line{{File: "src/Calc.php", Line: 18}})

	want := []string{"sh", "-c", "asked=$(cat)\n" + coverageDriver + `printf '%s' "$asked" | php -r "$3" -- "$2" && printf '%s' "$asked" | php $covopts -r "$1" -- answer "$2"`, "sh",
		strings.TrimPrefix(providersScript, "<?php\n"), "unit", strings.TrimPrefix(string(uses), "<?php\n")}
	if !reflect.DeepEqual(a.Argv, want) || string(a.Stdin) != `[{"File":"src/Calc.php","Line":18}]` || len(a.Files) != 0 {
		t.Errorf("argv %q, stdin %q, files %q", a.Argv, a.Stdin, a.Files)
	}
}
