package runner

import "testing"

// TODD_PASS_ONE=helper turns on the pass-one helper (#1090); any other
// value, or none, leaves it off.
func TestConfigFromPassOne(t *testing.T) {
	if !ConfigFrom([]string{"TODD_PASS_ONE=helper"}).PassOne {
		t.Error("TODD_PASS_ONE=helper: PassOne off, want on")
	}
	for _, v := range []string{"", "wrapper", "yes"} {
		if ConfigFrom([]string{"TODD_PASS_ONE=" + v}).PassOne {
			t.Errorf("TODD_PASS_ONE=%q: PassOne on, want off", v)
		}
	}
}

// LoadConfig reads TODD_PASS_ONE from the process env (#1090).
func TestLoadConfigReadsPassOne(t *testing.T) {
	t.Setenv("TODD_PASS_ONE", "helper")
	if !LoadConfig().PassOne {
		t.Error("TODD_PASS_ONE=helper: LoadConfig PassOne off, want on")
	}
}
