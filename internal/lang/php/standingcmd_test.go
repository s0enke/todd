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
// open tag as -r takes it; the asked lines go in .todd-standing.json.
func TestStandingCommand(t *testing.T) {
	uses, err := os.ReadFile("uses.php")
	if err != nil {
		t.Fatal(err)
	}

	a := PHP{Suites: "unit"}.StandingCommand([]lang.Line{{File: "src/Calc.php", Line: 18}})

	want := []string{"sh", "-c", coverageDriver + `php -r "$3" -- "$2" && php $covopts -r "$1" -- answer "$2"`, "sh",
		strings.TrimPrefix(providersScript, "<?php\n"), "unit", strings.TrimPrefix(string(uses), "<?php\n")}
	if asked := string(a.Files[".todd-standing.json"]); !reflect.DeepEqual(a.Argv, want) || asked != `[{"File":"src/Calc.php","Line":18}]` || len(a.Files) != 1 {
		t.Errorf("argv %q, files %q", a.Argv, a.Files)
	}
}
