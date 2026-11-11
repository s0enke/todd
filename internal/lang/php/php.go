// Package php is the PHP language adapter, for Codeception 5 projects.
package php

import (
	"archive/tar"
	"bytes"
	"cmp"
	_ "embed"
	"encoding/json"
	"encoding/xml"
	"errors"
	"io"
	"maps"
	"os/exec"
	"path"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/s0enke/todd/internal/lang"
)

//go:embed parse.php
var parseScript string

// ParseCommand runs parse.php with nikic/php-parser from the project's
// vendor/. No memory limit: the first parse gets every source of the project.
func (PHP) ParseCommand() []string {
	return []string{"php", "-d", "memory_limit=-1", "-r", strings.TrimPrefix(parseScript, "<?php\n")}
}

// ParseSources: parse.php prints the parses as JSON, by lang.Parsed's field names.
func (PHP) ParseSources(stdout []byte) (map[string]lang.Parsed, error) {
	var parses map[string]lang.Parsed
	return parses, json.Unmarshal(stdout, &parses)
}

// PHP is the PHP language adapter. It is a checkpoint adapter only (#276):
// the methods it does not define yet come with #283-#287.
type PHP struct {
	lang.Language          // ponytail: nil, so calling a method not defined here panics; gone when all are defined
	ignored       []string // untracked paths git ignores, a directory with a trailing "/"
	Suites        string   // the Codeception suites to run, as "a,b" (TODD_PHP_SUITES); "" runs all
}

// New is the adapter for the project at root. Git is the oracle for what is
// no code of the project (vendor/, caches): no git, no repository, no
// ignored paths. ponytail: a todd.yaml override comes with #13.
func New(root string) PHP {
	out, _ := exec.Command("git", "-C", root, "ls-files", "-z", "--others", "--ignored", "--exclude-standard", "--directory").Output()
	return PHP{ignored: strings.FieldsFunc(string(out), func(r rune) bool { return r == 0 })}
}

// Classify: everything under tests/ is test code, helpers and fixtures
// included. ponytail: tests/ is hardcoded; a project that keeps its tests
// elsewhere needs codeception.yml's paths.tests or a todd.yaml key (#13).
func (p PHP) Classify(path string) lang.Kind {
	for _, ig := range p.ignored {
		if strings.HasPrefix(path, ig) { // ponytail: an ignored file a.php also covers a.php.bak
			return lang.Other
		}
	}
	switch {
	case strings.HasPrefix(path, "tests/"):
		return lang.Test
	case strings.HasSuffix(path, ".php"):
		return lang.Production
	}
	return lang.Other
}

// Vendor is Composer's vendor/ and composer.lock (#287).
func (PHP) Vendor() (dir, lock string) { return "vendor", "composer.lock" }

// TestCommand runs Codeception and prints only its JUnit report, from a
// fresh file: a parse error writes none. Codeception's own output goes to
// stderr. todd's watchdog stops a run at the timeout.
func (p PHP) TestCommand(string) []string {
	return []string{"sh", "-c", `f=$(mktemp) && vendor/bin/codecept run --no-colors --xml "$f" "$1" >&2; cat "$f"; rm -f "$f"`, "sh", p.Suites}
}

// UnitsCommand is TestCommand for only these units: a test method by its
// class, or the whole class if Test is "".
func (p PHP) UnitsCommand(_ string, units []lang.Unit) []string {
	return p.codecept(unitsFilter(units))
}

// unitsFilter matches these units' "Class:method", or none.
func unitsFilter(units []lang.Unit) string {
	var alts []string
	for _, u := range units {
		alt := regexp.QuoteMeta(u.Package) + ":"
		if u.Test != "" {
			alt += regexp.QuoteMeta(u.Test) + "(?: |$)" // " with data set ..." may follow
		}
		alts = append(alts, alt)
	}
	if len(alts) == 0 {
		return `(?!)` // none: \A(?:) would match every test
	}
	return `\A(?:` + strings.Join(alts, "|") + `)`
}

// NamedTestsCommand is TestCommand for only the test methods of these
// names, in any class.
func (p PHP) NamedTestsCommand(_ string, tests []string) []string {
	var alts []string
	for _, name := range tests {
		alts = append(alts, regexp.QuoteMeta(name))
	}
	return p.codecept(`:(?:` + strings.Join(alts, "|") + `)(?: |$)`)
}

// DepsCommand lists nothing: PHP has no package graph, classes load at run
// time. ponytail: it still runs once per listing; an import graph from the
// parser (use statements, require) would narrow the affected units.
func (PHP) DepsCommand() []string { return []string{"true"} }

// ParseDeps: no deps, so every unit is affected.
func (PHP) ParseDeps([]byte) (map[string][]string, error) {
	return nil, errors.New("PHP has no package graph")
}

// codecept is TestCommand for only the tests whose "Class:method" matches
// the PCRE filter. Codeception 5.3.7 rejects --filter without a suite, so
// the filter goes in the suite argument ("a,b:/filter/", no suites: all).
// Its first "^" becomes ":": anchor with \A.
func (p PHP) codecept(filter string) []string {
	return []string{"sh", "-c", `f=$(mktemp) && vendor/bin/codecept run --no-colors --xml "$f" "$1" >&2; cat "$f"; rm -f "$f"`, "sh", p.Suites + ":/" + filter + "/"}
}

// Units runs the units (all if only is nil) in one Codeception run with
// Xdebug: php-code-coverage records which test ran each line. It prints a
// tar of the JUnit report, the coverage XML per file and the project root
// as the run saw it. ponytail: vendor/ and tests/ are hardcoded as no code.
func (p PHP) Units(_ string, only []lang.Unit) *lang.Analysis {
	argv := []string{"sh", "-c", `d=$(mktemp -d) && XDEBUG_MODE=coverage vendor/bin/codecept run --no-colors --xml "$d/junit.xml" ` +
		`-o 'coverage: {enabled: true, include: ["./*"], exclude: ["vendor/*", "tests/*"]}' --coverage-phpunit "$d/cov" "$@" >&2; ` +
		`pwd > "$d/root"; tar -C "$d" -cf - .; rm -rf "$d"`, "sh"}
	if only != nil {
		argv = append(argv, p.Suites+":/"+unitsFilter(only)+"/")
	} else {
		argv = append(argv, p.Suites)
	}
	return &lang.Analysis{Argv: argv}
}

// ParseUnits reads Units' tar: each unit of the JUnit report, failed or
// not, the lines it ran by path from the project root, and how long it ran
// (its data sets summed). A coverage file names its path from the common
// source directory (index.xml). A unit's package is its test class, mapped
// to its file: a dir holds many classes. No output gives no units.
func (p PHP) ParseUnits(stdout []byte) (lang.CoverageMap, error) {
	files := map[string][]byte{}
	r := tar.NewReader(bytes.NewReader(stdout))
	for h, err := r.Next(); err == nil; h, err = r.Next() {
		files[path.Clean(h.Name)], _ = io.ReadAll(r)
	}
	var index struct {
		Project struct {
			Source string `xml:"source,attr"`
		} `xml:"project"`
	}
	_ = xml.Unmarshal(files["cov/index.xml"], &index)
	root := strings.TrimSpace(string(files["root"]))
	ran := map[[2]string][]lang.Block{}
	for _, name := range slices.Sorted(maps.Keys(files)) {
		var cov struct {
			File struct {
				Name  string `xml:"name,attr"`
				Path  string `xml:"path,attr"`
				Lines []struct {
					Nr      int `xml:"nr,attr"`
					Covered []struct {
						By string `xml:"by,attr"`
					} `xml:"covered"`
				} `xml:"coverage>line"`
			} `xml:"file"`
		}
		_ = xml.Unmarshal(files[name], &cov) // other files: no lines
		file := strings.TrimPrefix(path.Join(index.Project.Source, cov.File.Path, cov.File.Name), root+"/")
		for _, l := range cov.File.Lines {
			for _, c := range l.Covered {
				class, test, _ := strings.Cut(c.By, ":")
				ran[[2]string{class, test}] = append(ran[[2]string{class, test}], lang.Block{File: file, From: l.Nr, To: l.Nr})
			}
		}
	}
	results := p.UnitResults(files["junit.xml"])
	var report struct {
		Cases []struct {
			Name  string  `xml:"name,attr"`
			Class string  `xml:"class,attr"`
			File  string  `xml:"file,attr"`
			Time  float64 `xml:"time,attr"` // seconds
		} `xml:"testsuite>testcase"`
	}
	_ = xml.Unmarshal(files["junit.xml"], &report) // no report: no packages
	m := lang.CoverageMap{Packages: map[string]string{}}
	took := map[[2]string]time.Duration{}
	for _, c := range report.Cases {
		m.Packages[c.Class] = strings.TrimPrefix(c.File, root+"/")
		method, _, _ := strings.Cut(c.Name, " with data set ")
		took[[2]string{c.Class, method}] += time.Duration(c.Time * float64(time.Second))
	}
	for _, k := range slices.SortedFunc(maps.Keys(results), func(a, b [2]string) int { return cmp.Or(cmp.Compare(a[0], b[0]), cmp.Compare(a[1], b[1])) }) {
		m.Units = append(m.Units, lang.Unit{Package: k[0], Test: k[1], Ran: ran[k], Failed: !results[k], Elapsed: took[k]})
	}
	return m, nil
}

func (PHP) Parse(stdout []byte) (lang.Result, string) { return parse(stdout) }

// UnitResults: a unit is a test method by its class, as Xdebug's coverage
// names it; a failure or an error fails it. Each data set is a test case of
// its own, named after the method; a failing one fails the method (Q79).
func (PHP) UnitResults(junit []byte) map[[2]string]bool {
	var report struct {
		Cases []struct {
			Name   string    `xml:"name,attr"`
			Class  string    `xml:"class,attr"`
			Failed *struct{} `xml:"failure"`
			Error  *struct{} `xml:"error"`
		} `xml:"testsuite>testcase"`
	}
	_ = xml.Unmarshal(junit, &report) // no report: no units
	units := map[[2]string]bool{}
	for _, c := range report.Cases {
		method, _, _ := strings.Cut(c.Name, " with data set ")
		k := [2]string{c.Class, method}
		passed, seen := units[k]
		units[k] = (passed || !seen) && c.Failed == nil && c.Error == nil
	}
	return units
}

// parse reads Codeception's JUnit XML: the counters of each suite.
func parse(junit []byte) (lang.Result, string) {
	var report struct {
		Suites []struct {
			Failures int `xml:"failures,attr"`
			Errors   int `xml:"errors,attr"`
		} `xml:"testsuite"`
	}
	if xml.Unmarshal(junit, &report) != nil {
		return lang.Amber, "compile-error"
	}
	// An error in any suite makes the run amber, as in Go.
	for _, s := range report.Suites {
		if s.Errors > 0 {
			return lang.Amber, "panic"
		}
	}
	for _, s := range report.Suites {
		if s.Failures > 0 {
			return lang.Red, ""
		}
	}
	return lang.Green, ""
}
