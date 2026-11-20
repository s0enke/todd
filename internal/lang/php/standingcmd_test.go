package php

import (
	"reflect"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/lang"
)

// The standing command runs providers.php's answer for the suites under
// the coverage driver, the script without its open tag as -r takes it; the
// asked lines go in .todd-standing.json (#857).
func TestStandingCommand(t *testing.T) {
	a := PHP{Suites: "unit"}.StandingCommand([]lang.Line{{File: "src/Calc.php", Line: 18}})

	want := []string{"sh", "-c", coverageDriver + `php $covopts -r "$1" -- answer "$2"`, "sh", strings.TrimPrefix(providersScript, "<?php\n"), "unit"}
	if asked := string(a.Files[".todd-standing.json"]); !reflect.DeepEqual(a.Argv, want) || asked != `[{"File":"src/Calc.php","Line":18}]` || len(a.Files) != 1 {
		t.Errorf("argv %q, files %q", a.Argv, a.Files)
	}
}
