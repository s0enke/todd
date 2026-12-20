package php

import (
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
)

func TestClassify(t *testing.T) {
	for path, want := range map[string]lang.Kind{
		"tests/Unit/CalcTest.php":   lang.Test,
		"src/Calc.php":              lang.Production,
		"composer.json":             lang.Other,
		"tests/Support/Data/a.json": lang.Test,
	} {
		if got := (PHP{}).Classify(path); got != want {
			t.Errorf("%s: got %v, want %v", path, got, want)
		}
	}
}

// Composer's vendor/ is mounted by the exec prefix, pinned by composer.lock
// (#287).
func TestVendor(t *testing.T) {
	v, ok := lang.Language(PHP{}).(lang.Vendored)
	if !ok {
		t.Fatal("PHP is not lang.Vendored")
	}
	if dir, lock := v.Vendor(); dir != "vendor" || lock != "composer.lock" {
		t.Errorf("got %q, %q, want vendor, composer.lock", dir, lock)
	}
}

// PHP has no package graph to list: classes load at run time. No deps means
// every unit is affected (#285).
func TestNoPackageDeps(t *testing.T) {
	stdout, _ := exec.Command((PHP{}).DepsCommand()[0], (PHP{}).DepsCommand()[1:]...).Output()

	if deps, err := (PHP{}).ParseDeps(stdout); err == nil {
		t.Errorf("got deps %v, want an error", deps)
	}
}

// Files git ignores and does not track (vendor/, caches) are no code of the
// project: git is the oracle. Tracked files keep the path rules.
func TestClassifyIgnored(t *testing.T) {
	dir := t.TempDir()
	files := map[string]string{
		".gitignore":        "vendor/\nvar/cache/\n*.local.php\n",
		"vendor/a/B.php":    "<?php\n",
		"var/cache/C.php":   "<?php\n",
		"app/D.php":         "<?php\n",
		"app/E.local.php":   "<?php\n",
		"tests/FTest.php":   "<?php\n",
		"tests/data/g.json": "{}\n",
	}
	for name, content := range files {
		if err := os.MkdirAll(filepath.Dir(filepath.Join(dir, name)), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if out, err := exec.Command("git", "-C", dir, "init", "-q").CombinedOutput(); err != nil {
		t.Fatalf("git init: %v %s", err, out)
	}
	l := func() PHP {
		out := git.Ignored(dir)
		return NewOf(out)
	}()
	for path, want := range map[string]lang.Kind{
		"vendor/a/B.php":    lang.Other,
		"var/cache/C.php":   lang.Other,
		"app/E.local.php":   lang.Other,
		"app/D.php":         lang.Production,
		"tests/FTest.php":   lang.Test,
		"tests/data/g.json": lang.Test,
	} {
		if got := l.Classify(path); got != want {
			t.Errorf("%s: got %v, want %v", path, got, want)
		}
	}
}

// A unit is a test method by its class: the pair Xdebug's coverage names
// too. A failure or an error fails it; a failing data set fails its method,
// whichever set runs last. No report has no units.
func TestUnitResults(t *testing.T) {
	for sample, want := range map[string]map[lang.UnitID]bool{
		"failure":   {{`Tests\Unit\CalcTest`, "testAdds"}: false, {`Tests\Unit\CalcTest`, "testZero"}: true},
		"error":     {{`Tests\Unit\CalcTest`, "testAdds"}: false, {`Tests\Unit\CalcTest`, "testZero"}: true},
		"data-set":  {{`Tests\Unit\CalcTest`, "testAdds"}: false, {`Tests\Unit\CalcTest`, "testZero"}: true},
		"no-report": {},
	} {
		xml := []byte(junitSamples[sample])
		if got := (PHP{}).UnitResults(xml); got == nil || !maps.Equal(got, want) {
			t.Errorf("%s: got %v, want %v", sample, got, want)
		}
	}
}

// The JUnit samples are real Codeception 5.3.7 output (PHP 8.4,
// `codecept run --xml`) of one small unit suite.
func TestParse(t *testing.T) {
	for _, c := range []struct {
		sample string
		result lang.Result
		cause  string
	}{
		{"failure", lang.Red, ""},
		{"green", lang.Green, ""},
		// An exception the test did not expect: PHP's panic.
		{"error", lang.Amber, "panic"},
		{"warning", lang.Amber, "panic"},
		// Codeception writes an <error> for a useless test, but its suite
		// counts no error and the run passes.
		{"useless", lang.Green, ""},
		// A parse error stops Codeception before it writes the report.
		{"no-report", lang.Amber, "compile-error"}, // one cause for every build or load failure (ADR 0009)
	} {
		t.Run(c.sample, func(t *testing.T) {
			xml := []byte(junitSamples[c.sample])
			r, cause := parse(xml)
			if r != c.result || cause != c.cause {
				t.Errorf("got %v %q, want %v %q", r, cause, c.result, c.cause)
			}
		})
	}
}

// junitSamples are Codeception's JUnit reports by name; no-report is the
// empty one of a run that stopped before writing it.
var junitSamples = map[string]string{
	"data-set": `<?xml version="1.0" encoding="UTF-8"?>
<testsuites>
  <testsuite name="Tests.Unit" tests="3" assertions="2" errors="0" failures="1" skipped="0" useless="0" time="0.009239">
    <testcase name="testAdds with data set &quot;wrong&quot;" class="Tests\Unit\CalcTest" file="/s/tests/Unit/CalcTest.php" time="0.008465" assertions="0">
      <failure type="PHPUnit\Framework\ExpectationFailedException">CalcTest::testAdds | "wrong"
Failed asserting that 3 is identical to 4.

/s/tests/Unit/CalcTest.php:9
/opt/todd-php/vendor/bin/codecept:119</failure>
    </testcase>
    <testcase name="testAdds with data set &quot;right&quot;" class="Tests\Unit\CalcTest" file="/s/tests/Unit/CalcTest.php" time="0.000262" assertions="1"/>
    <testcase name="testZero" class="Tests\Unit\CalcTest" file="/s/tests/Unit/CalcTest.php" time="0.000512" assertions="1"/>
  </testsuite>
</testsuites>
`,
	"error": `<?xml version="1.0" encoding="UTF-8"?>
<testsuites>
  <testsuite name="Tests.Unit" tests="2" assertions="1" errors="1" failures="0" skipped="0" useless="0" time="0.004616">
    <testcase name="testAdds" class="Tests\Unit\CalcTest" file="/w/tests/Unit/CalcTest.php" time="0.004240" assertions="0">
      <error type="RuntimeException">CalcTest::testAdds
RuntimeException: boom

/w/tests/Unit/CalcTest.php:6
/opt/todd-php/vendor/bin/codecept:119</error>
    </testcase>
    <testcase name="testZero" class="Tests\Unit\CalcTest" file="/w/tests/Unit/CalcTest.php" time="0.000376" assertions="1"/>
  </testsuite>
</testsuites>
`,
	"failure": `<?xml version="1.0" encoding="UTF-8"?>
<testsuites>
  <testsuite name="Tests.Unit" tests="2" assertions="1" errors="0" failures="1" skipped="0" useless="0" time="0.007108">
    <testcase name="testAdds" class="Tests\Unit\CalcTest" file="/w/tests/Unit/CalcTest.php" time="0.006779" assertions="0">
      <failure type="PHPUnit\Framework\ExpectationFailedException">CalcTest::testAdds
Failed asserting that 3 is identical to 4.

/w/tests/Unit/CalcTest.php:6
/opt/todd-php/vendor/bin/codecept:119</failure>
    </testcase>
    <testcase name="testZero" class="Tests\Unit\CalcTest" file="/w/tests/Unit/CalcTest.php" time="0.000329" assertions="1"/>
  </testsuite>
</testsuites>
`,
	"green": `<?xml version="1.0" encoding="UTF-8"?>
<testsuites>
  <testsuite name="Tests.Unit" tests="2" assertions="2" errors="0" failures="0" skipped="0" useless="0" time="0.003141">
    <testcase name="testAdds" class="Tests\Unit\CalcTest" file="/w/tests/Unit/CalcTest.php" time="0.003056" assertions="1"/>
    <testcase name="testZero" class="Tests\Unit\CalcTest" file="/w/tests/Unit/CalcTest.php" time="0.000085" assertions="1"/>
  </testsuite>
</testsuites>
`,
	"no-report": "",
	"useless": `<?xml version="1.0" encoding="UTF-8"?>
<testsuites>
  <testsuite name="Tests.Unit" tests="2" assertions="1" errors="0" failures="0" skipped="0" useless="1" time="0.003172">
    <testcase name="testAdds" class="Tests\Unit\CalcTest" file="/w/tests/Unit/CalcTest.php" time="0.002919" assertions="0">
      <error>Useless Test</error>
    </testcase>
    <testcase name="testZero" class="Tests\Unit\CalcTest" file="/w/tests/Unit/CalcTest.php" time="0.000254" assertions="1"/>
  </testsuite>
</testsuites>
`,
	"warning": `<?xml version="1.0" encoding="UTF-8"?>
<testsuites>
  <testsuite name="Tests.Unit" tests="2" assertions="1" errors="1" failures="0" skipped="0" useless="0" time="0.004871">
    <testcase name="testAdds" class="Tests\Unit\CalcTest" file="/w/tests/Unit/CalcTest.php" time="0.004433" assertions="0">
      <error type="Codeception\Exception\Warning">CalcTest::testAdds
Codeception\Exception\Warning: careful at /w/tests/Unit/CalcTest.php:6

/w/tests/Unit/CalcTest.php:6
/opt/todd-php/vendor/bin/codecept:119</error>
    </testcase>
    <testcase name="testZero" class="Tests\Unit\CalcTest" file="/w/tests/Unit/CalcTest.php" time="0.000437" assertions="1"/>
  </testsuite>
</testsuites>
`,
}
