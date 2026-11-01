// Package php is the PHP language adapter, for Codeception 5 projects.
package php

import (
	"encoding/xml"
	"strings"

	"github.com/s0enke/todd/internal/lang"
)

// PHP is the PHP language adapter. It is a checkpoint adapter only (#276):
// the methods it does not define yet come with #283-#287.
type PHP struct {
	lang.Language // ponytail: nil, so calling a method not defined here panics; gone when all are defined
}

// Classify: everything under tests/ is test code, helpers and fixtures
// included. ponytail: tests/ is hardcoded; a project that keeps its tests
// elsewhere needs codeception.yml's paths.tests or a todd.yaml key (#13).
func (PHP) Classify(path string) lang.Kind {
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

func (PHP) Parse(stdout []byte) (lang.Result, string) { return parse(stdout) }

// Analysis: no unscaffolded analysis for PHP yet (#276).
func (PHP) Analysis([]byte) *lang.Analysis { return nil }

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
