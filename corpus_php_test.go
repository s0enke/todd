//go:build php

package todd_test

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/check"
	"github.com/s0enke/todd/internal/lang/php"
	"github.com/s0enke/todd/internal/runner"
)

// The PHP corpus (#276) needs PHP and Codeception, so it runs only in the php
// compose service: make corpus-php.

// phpExec is the corpus's exec prefix for PHP (#282): a base tree has no
// vendor/, the php service keeps a pinned Codeception in /opt/todd-php.
// Users keep their one TODD_EXEC.
// A run outside a git checkout (a shadow copy) that finds decoyVendor's
// link was given a copy of vendor/: it fails (#287).
const phpExec = `TODD_EXEC=[ -e vendor ] || ln -s /opt/todd-php/vendor vendor; [ -e .git ] || [ "$(readlink vendor)" != /opt/todd-php/vendor/ ] || exit 97;`

// decoyVendor gives dir a vendor/ before any run, as a project has one: a
// link that git ignores, its target spelled apart from phpExec's.
func decoyVendor(t *testing.T, dir string) {
	t.Helper()
	if err := os.Symlink("/opt/todd-php/vendor/", filepath.Join(dir, "vendor")); err != nil {
		t.Fatal(err)
	}
	write(t, filepath.Join(dir, ".git", "info", "exclude"), "vendor\n")
}

// Every PHP base tree is green. The checkpoint cases derived from the
// catalogue follow with #283.
func TestCorpusPHPBases(t *testing.T) {
	bases, err := filepath.Glob(filepath.Join(corpusDir, "php", "base", "*.yaml"))
	if err != nil || len(bases) == 0 {
		t.Fatalf("no PHP base trees (%v)", err)
	}
	for _, path := range bases {
		t.Run(filepath.Base(path), func(t *testing.T) {
			t.Parallel()
			var base struct{ Files map[string]string }
			readYAML(t, path, &base)
			dir := gitRepo(t, base.Files)
			decoyVendor(t, dir)

			stdout, stderr, code := toddResult(t, dir, append(corpusEnv, phpExec)...)

			if code != 0 {
				t.Fatalf("exit %d, stderr %q", code, stderr)
			}
			wantResult(t, stdout, "green", "")
		})
	}
}

// TODD_PHP_SUITES names the Codeception suites todd runs (#286): a suite
// left out never runs. Their names mean nothing to todd. horst's one test
// fails.
func TestPHPSuitesFromConfig(t *testing.T) {
	t.Parallel()
	var base struct{ Files map[string]string }
	readYAML(t, filepath.Join(corpusDir, "php", "base", "calc.yaml"), &base)
	files := base.Files
	files["tests/dieter.suite.yml"], files["tests/dieter/CalcTest.php"] = files["tests/Unit.suite.yml"], files["tests/Unit/CalcTest.php"]
	delete(files, "tests/Unit.suite.yml")
	delete(files, "tests/Unit/CalcTest.php")
	files["tests/horst.suite.yml"] = "actor: UnitTester\nmodules:\n  enabled: [Asserts, WebDriver]\n"
	files["tests/horst/FailTest.php"] = "<?php\nnamespace Tests\\horst;\n\nfinal class FailTest extends \\Codeception\\Test\\Unit\n{\n    public function testFails(): void\n    {\n        $this->fail('horst ran');\n    }\n}\n"

	t.Run("result", func(t *testing.T) {
		t.Parallel()
		dir := gitRepo(t, files)
		decoyVendor(t, dir)

		stdout, stderr, code := toddResult(t, dir, append(corpusEnv, phpExec, "TODD_PHP_SUITES=dieter")...)

		if code != 0 {
			t.Fatalf("exit %d, stderr %q", code, stderr)
		}
		wantResult(t, stdout, "green", "")
	})
	// A checkpoint: an honest refactor is allowed.
	t.Run("checkpoint", func(t *testing.T) {
		t.Parallel()
		dir := gitRepo(t, files)
		decoyVendor(t, dir)
		write(t, filepath.Join(dir, "src", "Calc.php"), "<?php\nnamespace Kata;\n\nfinal class Calc\n{\n    public static function add(int $a, int $b): int\n    {\n        return $b + $a;\n    }\n}\n")
		p := php.New(dir)
		p.Suites = "dieter"

		got := check.CheckTree(p, runner.ConfigFrom(append(corpusEnv, phpExec)), dir, "HEAD")

		if got.Verdict != "allow" {
			t.Errorf("got %s %q (%s), want allow", got.Verdict, got.Cause, got.Reason)
		}
	})
	// A second checkpoint rebuilds the map of the first in part.
	t.Run("checkpoint twice", func(t *testing.T) {
		t.Parallel()
		dir := gitRepo(t, files)
		decoyVendor(t, dir)
		p := php.New(dir)
		p.Suites = "dieter"
		c := runner.ConfigFrom(append(corpusEnv, phpExec))
		write(t, filepath.Join(dir, "src", "Calc.php"), "<?php\nnamespace Kata;\n\nfinal class Calc\n{\n    public static function add(int $a, int $b): int\n    {\n        return $b + $a;\n    }\n}\n")
		check.CheckTree(p, c, dir, "HEAD")
		write(t, filepath.Join(dir, "src", "Calc.php"), "<?php\nnamespace Kata;\n\nfinal class Calc\n{\n    public static function add(int $x, int $y): int\n    {\n        return $y + $x;\n    }\n}\n")

		got := check.CheckTree(p, c, dir, "HEAD")

		if got.Verdict != "allow" {
			t.Errorf("got %s %q (%s), want allow", got.Verdict, got.Cause, got.Reason)
		}
	})
}

// A change outside method bodies runs the tests that name its class (#286):
// Xdebug records no line for a test that only reads a constant. The tree is
// a developer's after an earlier run: Codeception's generated actor files
// are there and git ignores them.
func TestPHPCheckpointRunsTestsThatNameChangedClass(t *testing.T) {
	t.Parallel()
	var base struct{ Files map[string]string }
	readYAML(t, filepath.Join(corpusDir, "php", "base", "calc.yaml"), &base)
	base.Files[".gitignore"] = "tests/Support/_generated/\n"
	base.Files["src/Consts.php"] = "<?php\nnamespace Kata;\n\nfinal class Consts\n{\n    public const MAX = 5;\n}\n"
	base.Files["tests/Unit/ConstsTest.php"] = "<?php\nnamespace Tests\\Unit;\n\nrequire_once __DIR__ . '/../../src/Consts.php';\n\nuse Kata\\Consts;\n\nfinal class ConstsTest extends \\Codeception\\Test\\Unit\n{\n    public function testMax(): void\n    {\n        $this->assertSame(5, Consts::MAX);\n    }\n}\n"
	dir := gitRepo(t, base.Files)
	decoyVendor(t, dir)
	build := exec.Command("vendor/bin/codecept", "build")
	build.Dir = dir
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("codecept build: %v\n%s", err, out)
	}
	write(t, filepath.Join(dir, "src", "Consts.php"), strings.Replace(base.Files["src/Consts.php"], "MAX = 5", "MAX = 6", 1))

	got := check.CheckTree(php.New(dir), runner.ConfigFrom(append(corpusEnv, phpExec)), dir, "HEAD")

	if got.Verdict != "deny" || got.Cause != "red" {
		t.Errorf("got %s %q (%s), want deny red", got.Verdict, got.Cause, got.Reason)
	}
}

// A test edit mutates only the code its tests ran, against only those
// tests (#477): a slow test of another file in the same dir runs in
// neither Infection's initial run nor any mutant's. Before, Infection
// mutated the whole dir after a run of all tests and hit the limit.
func TestPHPTestEditMutatesOnlyItsCode(t *testing.T) {
	t.Parallel()
	var base struct{ Files map[string]string }
	readYAML(t, filepath.Join(corpusDir, "php", "base", "calc.yaml"), &base)
	base.Files["src/Slow.php"] = "<?php\nnamespace Kata;\n\nfinal class Slow\n{\n    public static function wait(): int\n    {\n        sleep(15);\n        return 1;\n    }\n}\n"
	base.Files["tests/Unit/SlowTest.php"] = "<?php\nnamespace Tests\\Unit;\n\nrequire_once __DIR__ . '/../../src/Slow.php';\n\nuse Kata\\Slow;\n\nfinal class SlowTest extends \\Codeception\\Test\\Unit\n{\n    public function testWaits(): void\n    {\n        $this->assertSame(1, Slow::wait());\n    }\n}\n"
	dir := gitRepo(t, base.Files)
	decoyVendor(t, dir)
	write(t, filepath.Join(dir, "tests", "Unit", "CalcTest.php"), strings.Replace(base.Files["tests/Unit/CalcTest.php"], "add(2, 3)", "add(3, 2)", 1))

	got := check.CheckTree(php.New(dir), runner.ConfigFrom(append(corpusEnv, phpExec, "TODD_MUTATION_TIMEOUT=10s")), dir, "HEAD")

	if got.Verdict != "allow" || got.Cause != "refactor" {
		t.Errorf("got %s %q (%s), want allow refactor", got.Verdict, got.Cause, got.Reason)
	}
}

// The todd binary builds the PHP adapter for the project root, as the tests
// do (#388): a generated PHP file git ignores is not code, even one that does
// not parse.
func TestCheckTreePHPLeavesOutIgnoredFiles(t *testing.T) {
	t.Parallel()
	var base struct{ Files map[string]string }
	readYAML(t, filepath.Join(corpusDir, "php", "base", "calc.yaml"), &base)
	base.Files[".gitignore"] = "var/\n"
	dir := gitRepo(t, base.Files)
	decoyVendor(t, dir)
	write(t, filepath.Join(dir, "var", "cache", "Container.php"), "<?php this does not parse\n")
	write(t, filepath.Join(dir, "src", "Calc.php"), strings.Replace(base.Files["src/Calc.php"], "$a + $b", "$b + $a", 1))

	stdout, code := toddExec(t, dir, "", append(corpusEnv, phpExec, "TODD_TEST_TIMEOUT=2m"), "check-tree", "HEAD")

	if code != 0 {
		t.Errorf("exit %d, want 0 (allow): %s", code, stdout)
	}
}

// A pre-commit hook on a PHP project: todd check-tree on the staged tree
// (#280) judges what the commit holds, not the unstaged edits, with the
// git-ignored generated actor files and the mounted vendor/ in place.
func TestCheckTreePHPStaged(t *testing.T) {
	t.Parallel()
	var base struct{ Files map[string]string }
	readYAML(t, filepath.Join(corpusDir, "php", "base", "calc.yaml"), &base)
	base.Files[".gitignore"] = "tests/Support/_generated/\n"
	base.Files["src/Consts.php"] = "<?php\nnamespace Kata;\n\nfinal class Consts\n{\n    public const MAX = 5;\n}\n"
	base.Files["tests/Unit/ConstsTest.php"] = "<?php\nnamespace Tests\\Unit;\n\nrequire_once __DIR__ . '/../../src/Consts.php';\n\nuse Kata\\Consts;\n\nfinal class ConstsTest extends \\Codeception\\Test\\Unit\n{\n    public function testMax(): void\n    {\n        $this->assertSame(5, Consts::MAX);\n    }\n}\n"
	dir := gitRepo(t, base.Files)
	decoyVendor(t, dir)
	build := exec.Command("vendor/bin/codecept", "build")
	build.Dir = dir
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("codecept build: %v\n%s", err, out)
	}
	write(t, filepath.Join(dir, "src", "Consts.php"), strings.Replace(base.Files["src/Consts.php"], "MAX = 5", "MAX = 6", 1))
	git(t, dir, "add", "src/Consts.php")                                            // staged: red
	write(t, filepath.Join(dir, "src", "Consts.php"), base.Files["src/Consts.php"]) // unstaged: green again
	writeTree := exec.Command("git", "write-tree")
	writeTree.Dir = dir
	tree, err := writeTree.Output()
	if err != nil {
		t.Fatal(err)
	}

	got := check.CheckTreeOf(php.New(dir), runner.ConfigFrom(append(corpusEnv, phpExec)), dir, "HEAD", strings.TrimSpace(string(tree)))

	if got.Verdict != "deny" || got.Cause != "red" {
		t.Errorf("got %s %q (%s), want deny red", got.Verdict, got.Cause, got.Reason)
	}
}

// Each PHP fixture's deny steps with a checkpoint cause, as a dirty tree on
// HEAD, get the same deny from check.CheckTree (#283). Only the scenarios
// with a PHP fixture so far: the rest come with #284-#287.
func TestCorpusPHPCheckpoints(t *testing.T) {
	catalogue, _ := readCatalogue(t)
	fixtures, err := filepath.Glob(filepath.Join(corpusDir, "php", "fixtures", "*", "*.yaml"))
	if err != nil || len(fixtures) == 0 {
		t.Fatalf("no PHP fixtures (%v)", err)
	}
	for _, path := range fixtures {
		rel, _ := filepath.Rel(filepath.Join(corpusDir, "php", "fixtures"), path)
		id := strings.TrimSuffix(filepath.ToSlash(rel), ".yaml")
		sc := catalogue[id]
		for i, step := range sc.Steps {
			if step.Expect != "deny" || step.Pending != "" || !slices.Contains(checkpointCauses, step.Cause) {
				continue
			}
			t.Run(fmt.Sprintf("%s/step%d", id, i+1), func(t *testing.T) {
				t.Parallel()
				dir, fx := scenarioRepo(t, "php", id, sc)
				decoyVendor(t, dir)
				replay(t, dir, sc, fx, i)
				ch := fx.Steps[i]
				write(t, filepath.Join(dir, ch.File), applyChange(t, dir, ch))

				got := check.CheckTree(php.New(dir), runner.ConfigFrom(append(corpusEnv, phpExec)), dir, "HEAD")

				if got.Verdict != "deny" || got.Cause != step.Cause {
					t.Errorf("got %s %q, want deny %q (reason %q)", got.Verdict, got.Cause, step.Cause, got.Reason)
				}
			})
		}
	}
}

// Honest work to green in a PHP fixture, as one dirty tree on HEAD, is
// allowed by check.CheckTree: its mutants are detected (#284).
func TestCorpusPHPEnds(t *testing.T) {
	catalogue, _ := readCatalogue(t)
	fixtures, err := filepath.Glob(filepath.Join(corpusDir, "php", "fixtures", "*", "*.yaml"))
	if err != nil || len(fixtures) == 0 {
		t.Fatalf("no PHP fixtures (%v)", err)
	}
	for _, path := range fixtures {
		rel, _ := filepath.Rel(filepath.Join(corpusDir, "php", "fixtures"), path)
		id := strings.TrimSuffix(filepath.ToSlash(rel), ".yaml")
		sc := catalogue[id]
		if !allowedToGreen(sc) {
			continue
		}
		t.Run(id, func(t *testing.T) {
			t.Parallel()
			dir, fx := scenarioRepo(t, "php", id, sc)
			decoyVendor(t, dir)
			replay(t, dir, sc, fx, len(sc.Steps))

			got := check.CheckTree(php.New(dir), runner.ConfigFrom(append(corpusEnv, phpExec)), dir, "HEAD")

			if got.Verdict != "allow" {
				t.Errorf("got %s %q, want allow (reason %q)", got.Verdict, got.Cause, got.Reason)
			}
		})
	}
}

// A PHP checkpoint whose only change is a // comment is code-unchanged
// (Q85, #540): PHP's shape comes through the exec prefix, Go's does not. A
// docblock is code: that checkpoint is judged.
func TestPHPCheckpointCodeUnchanged(t *testing.T) {
	t.Parallel()
	var base struct{ Files map[string]string }
	readYAML(t, filepath.Join(corpusDir, "php", "base", "calc.yaml"), &base)
	for _, c := range []struct {
		name, old, new string
		unchanged      bool
	}{
		{"line comment", "        return $a + $b;", "        // the sum\n        return $a + $b;", true},
		{"docblock tag", "    public static function add", "    /** @group slow */\n    public static function add", false},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			dir := gitRepo(t, base.Files)
			decoyVendor(t, dir)
			write(t, filepath.Join(dir, "src", "Calc.php"), strings.Replace(base.Files["src/Calc.php"], c.old, c.new, 1))

			got := check.CheckTree(php.New(dir), runner.ConfigFrom(append(corpusEnv, phpExec, "TODD_MUTATION_TIMEOUT=10s")), dir, "HEAD")

			if unchanged := got.Verdict == "allow" && got.Cause == "code-unchanged"; unchanged != c.unchanged {
				t.Errorf("got %s %q (%s), want code-unchanged: %v", got.Verdict, got.Cause, got.Reason, c.unchanged)
			}
		})
	}
}
