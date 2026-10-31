package php

import (
	"os"
	"testing"

	"github.com/s0enke/todd/internal/lang"
)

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
