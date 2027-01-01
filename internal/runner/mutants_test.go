package runner

import (
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/mutants/mode"
)

// TODD_MUTANTS switches the mutant runs of a check off (#2260). They are on
// by default. Another value keeps them on and is noted in Bad, so each check
// denies it.
func TestConfigFromMutants(t *testing.T) {
	for _, tc := range []struct {
		value    string
		off, bad bool
	}{
		{"", false, false},
		{"on", false, false},
		{"off", true, false},
		{"of", false, true},
	} {
		c := ConfigFrom([]string{"TODD_MUTANTS=" + tc.value})
		if c.Mutants == mode.Off != tc.off || (c.Bad != nil) != tc.bad || len(c.Env) != 0 {
			t.Errorf("%q: got off %v, bad %v, env %v, want off %v, bad %v, no env", tc.value, c.Mutants == mode.Off, c.Bad, c.Env, tc.off, tc.bad)
		}
		if tc.bad && c.Bad != nil && (!strings.Contains(c.Bad.Error(), "TODD_MUTANTS") || !strings.Contains(c.Bad.Error(), `"of"`)) {
			t.Errorf("%q: got %q, want it to name the setting and the value", tc.value, c.Bad)
		}
	}
	if ConfigFrom(nil).Mutants == mode.Off {
		t.Error("no setting: got mutants off, want on")
	}
}

// The process env gives the setting too.
func TestLoadConfigMutants(t *testing.T) {
	t.Setenv("TODD_MUTANTS", "off")

	if LoadConfig().Mutants != mode.Off {
		t.Error("got mutants on, want off")
	}
}

// The mode is the one that TODD_MUTANTS names, and on where that is no mode.
func TestConfigFromMode(t *testing.T) {
	for value, want := range map[string]mode.Mode{"on": mode.On, "off": mode.Off, "of": mode.On} {
		if got := ConfigFrom([]string{"TODD_MUTANTS=" + value}).Mutants; got != want {
			t.Errorf("%q: got mode %q, want %q", value, got, want)
		}
	}
}
