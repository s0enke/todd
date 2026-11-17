package php

import (
	"reflect"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/lang"
)

// The parse runs parse.php through php with no memory limit, the script
// without its open tag, as -r takes it (#756: pinned here, not in core tests).
func TestParseCommand(t *testing.T) {
	argv := PHP{}.ParseCommand()

	if len(argv) != 5 || !reflect.DeepEqual(argv[:4], []string{"php", "-d", "memory_limit=-1", "-r"}) || argv[4] != strings.TrimPrefix(parseScript, "<?php\n") || strings.HasPrefix(argv[4], "<?php") {
		t.Errorf("argv %q", argv)
	}
}

// parse.php's JSON reads as the parses by path; what is no JSON is an error.
func TestParseSources(t *testing.T) {
	got, err := PHP{}.ParseSources([]byte(`{"src/Calc.php": {}}`))
	_, bad := PHP{}.ParseSources([]byte("not json"))

	if _, ok := got["src/Calc.php"]; err != nil || !ok || len(got) != 1 || bad == nil {
		t.Errorf("got %v, %v; not json: %v", got, err, bad)
	}
}

// Parse reads a Codeception report: one test and no failure is green.
func TestParseGreenReport(t *testing.T) {
	if r, cause := (PHP{}).Parse([]byte(`<testsuites><testsuite tests="1"/></testsuites>`)); r != lang.Green || cause != "" {
		t.Errorf("got %v %q, want green", r, cause)
	}
}
