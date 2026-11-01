// Package php is the PHP language adapter, for Codeception 5 projects.
package php

import (
	_ "embed"
	"encoding/json"
	"encoding/xml"
	"os/exec"
	"regexp"
	"strings"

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
	lang.Language // ponytail: nil, so calling a method not defined here panics; gone when all are defined
	ignored       []string // untracked paths git ignores, a directory with a trailing "/"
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

// TestCommand runs Codeception and prints only its JUnit report, from a
// fresh file: a parse error writes none. Codeception's own output goes to
// stderr. todd's watchdog stops a run at the timeout.
func (PHP) TestCommand(string) []string {
	return []string{"sh", "-c", `f=$(mktemp) && vendor/bin/codecept run --no-colors --xml "$f" >&2; cat "$f"; rm -f "$f"`}
}

// UnitsCommand is TestCommand for only these units: a test method by its
// class, or the whole class if Test is "".
func (PHP) UnitsCommand(_ string, units []lang.Unit) []string {
	var alts []string
	for _, u := range units {
		alt := regexp.QuoteMeta(u.Package) + ":"
		if u.Test != "" {
			alt += regexp.QuoteMeta(u.Test) + "(?: |$)" // " with data set ..." may follow
		}
		alts = append(alts, alt)
	}
	if len(alts) == 0 {
		return codecept(`(?!)`) // none: \A(?:) would match every test
	}
	return codecept(`\A(?:` + strings.Join(alts, "|") + `)`)
}

// NamedTestsCommand is TestCommand for only the test methods of these
// names, in any class.
func (PHP) NamedTestsCommand(_ string, tests []string) []string {
	var alts []string
	for _, name := range tests {
		alts = append(alts, regexp.QuoteMeta(name))
	}
	return codecept(`:(?:` + strings.Join(alts, "|") + `)(?: |$)`)
}

// codecept is TestCommand for only the tests whose "Class:method" matches
// the PCRE filter. Codeception 5.3.7 rejects --filter without a suite, so
// the filter goes in the suite argument (":/filter/", all suites). Its
// first "^" becomes ":": anchor with \A.
func codecept(filter string) []string {
	return []string{"sh", "-c", `f=$(mktemp) && vendor/bin/codecept run --no-colors --xml "$f" "$1" >&2; cat "$f"; rm -f "$f"`, "sh", ":/" + filter + "/"}
}

func (PHP) Parse(stdout []byte) (lang.Result, string) { return parse(stdout) }

// UnitResults: a unit is a test method by its class, as Xdebug's coverage
// names it; a failure or an error fails it.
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
		units[[2]string{c.Class, c.Name}] = c.Failed == nil && c.Error == nil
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
