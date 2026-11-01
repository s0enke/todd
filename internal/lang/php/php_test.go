package php

import (
	"maps"
	"os"
	"testing"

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

// A unit is a test method by its class: the pair Xdebug's coverage names
// too. A failure or an error fails it; no report has no units.
func TestUnitResults(t *testing.T) {
	for sample, want := range map[string]map[[2]string]bool{
		"failure":   {{`Tests\Unit\CalcTest`, "testAdds"}: false, {`Tests\Unit\CalcTest`, "testZero"}: true},
		"error":     {{`Tests\Unit\CalcTest`, "testAdds"}: false, {`Tests\Unit\CalcTest`, "testZero"}: true},
		"no-report": {},
	} {
		xml, err := os.ReadFile("testdata/" + sample + ".xml")
		if err != nil {
			t.Fatal(err)
		}
		if got := (PHP{}).UnitResults(xml); got == nil || !maps.Equal(got, want) {
			t.Errorf("%s: got %v, want %v", sample, got, want)
		}
	}
}

// The JUnit samples in testdata are real Codeception 5.3.7 output (PHP 8.4,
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
			xml, err := os.ReadFile("testdata/" + c.sample + ".xml")
			if err != nil {
				t.Fatal(err)
			}
			r, cause := parse(xml)
			if r != c.result || cause != c.cause {
				t.Errorf("got %v %q, want %v %q", r, cause, c.result, c.cause)
			}
		})
	}
}
