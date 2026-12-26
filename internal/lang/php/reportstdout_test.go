package php

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// infectionRun runs the mutation command argv in a new root with a fake php
// first on PATH. As Infection, the fake prints noise and writes log, with the
// root for its %s, to Infection's log file, or no file if log is "". The PHAR
// is in the cache.
func infectionRun(t *testing.T, argv []string, log string) (stdout string, err error) {
	t.Helper()
	bin, root, cache := t.TempDir(), t.TempDir(), t.TempDir()
	fake := `#!/bin/sh
[ "$1" = -r ] && exit 0
echo noise
[ -z "$FAKE_LOG" ] || printf "$FAKE_LOG" "$(pwd -P)" > .todd-infection.log
`
	if err := os.WriteFile(filepath.Join(bin, "php"), []byte(fake), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(cache, "todd"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(cache, "todd", "infection-0.35.8.phar"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Setenv("XDG_CACHE_HOME", cache)
	t.Setenv("FAKE_LOG", log)
	cmd := exec.Command(argv[0], argv[1:]...)
	cmd.Dir = root
	out, err := cmd.Output()
	return string(out), err
}

// The mutation run prints its report and names no file (#1810, Q149): stdout
// holds the report alone, without what Infection prints. A run that left no
// Infection log fails, as its report would be broken.
func TestMutationReportOnStdout(t *testing.T) {
	argv, report := PHP{}.Mutation("src", nil)

	out, err := infectionRun(t, argv, `{"escaped": [{"mutator": {"mutatorName": "Plus", "originalFilePath": "%s/src/Calc.php", "originalStartLine": 3}}]}`)

	got, bad := PHP{}.ParseSurvivors([]byte(out))
	if err != nil || report != "" || bad != nil || len(got) != 1 || got[0].File != "src/Calc.php" || got[0].Mutator != "Plus" || got[0].Line != 3 {
		t.Errorf("stdout %q (%v), file %q; read as %+v (%v), want the report on stdout and no file", out, err, report, got, bad)
	}
	if out, err := infectionRun(t, argv, ""); err == nil {
		t.Errorf("no Infection log: exit 0 with stdout %q, want a failed run", out)
	}
}
