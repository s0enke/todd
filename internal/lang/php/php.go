// Package php is the PHP language adapter, for Codeception 5 projects.
package php

import (
	"encoding/xml"

	"github.com/s0enke/todd/internal/lang"
)

// PHP is the PHP language adapter.
type PHP struct{}

// parse reads Codeception's JUnit XML: the counters of each suite.
func parse(junit []byte) (lang.Result, string) {
	var report struct {
		Suites []struct {
			Failures int `xml:"failures,attr"`
			Errors   int `xml:"errors,attr"`
		} `xml:"testsuite"`
	}
	if xml.Unmarshal(junit, &report) != nil {
		return lang.Amber, "syntax-error"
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
