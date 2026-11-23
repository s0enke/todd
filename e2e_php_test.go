//go:build php

package todd_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// todd check-tree, a PHP project's hook (per-edit PHP is out of scope,
// #276), picks PHP for a PHP project (composer.json), with the suites
// TODD_PHP_SUITES names (#286): a change only horst's test catches is
// allowed when only dieter runs, and denied red when every suite does.
func TestCheckTreePicksPHP(t *testing.T) {
	t.Parallel()
	var base struct{ Files map[string]string }
	readYAML(t, filepath.Join(corpusDir, "php", "base", "calc.yaml"), &base)
	files := base.Files
	files["tests/dieter.suite.yml"], files["tests/dieter/CalcTest.php"] = files["tests/Unit.suite.yml"], files["tests/Unit/CalcTest.php"]
	files["tests/horst.suite.yml"] = files["tests/Unit.suite.yml"]
	files["tests/horst/CalcTest.php"] = strings.NewReplacer(`Tests\Unit`, `Tests\horst`, "assertSame(5, Calc::add(2, 3))", "assertSame(4, Calc::add(2, 2))").Replace(files["tests/Unit/CalcTest.php"])
	delete(files, "tests/Unit.suite.yml")
	delete(files, "tests/Unit/CalcTest.php")
	for _, c := range []struct {
		name, suites, verdict, cause string
		code                         int
	}{
		{"dieter only", "TODD_PHP_SUITES=dieter", "allow", "", 0},
		{"every suite", "TODD_PHP_SUITES=", "deny", "red", 1},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			dir := gitRepo(t, files)
			if err := os.Symlink("/opt/todd-php/vendor/", filepath.Join(dir, "vendor")); err != nil {
				t.Fatal(err)
			}
			write(t, filepath.Join(dir, ".git", "info", "exclude"), "vendor\n")
			write(t, filepath.Join(dir, "src", "Calc.php"), strings.Replace(files["src/Calc.php"], "return $a + $b;", "return 5;", 1))

			stdout, code := toddExec(t, dir, "", []string{"TODD_EXEC=[ -e vendor ] || ln -s /opt/todd-php/vendor vendor;", "TODD_TEST_TIMEOUT=2m", c.suites}, "check-tree", "HEAD")

			var got struct{ Verdict, Cause string }
			if err := json.Unmarshal([]byte(stdout), &got); err != nil || code != c.code || got.Verdict != c.verdict || c.cause != "" && got.Cause != c.cause {
				t.Errorf("exit %d, stdout %q (%v); want %s %s, exit %d", code, stdout, err, c.verdict, c.cause, c.code)
			}
		})
	}
}
