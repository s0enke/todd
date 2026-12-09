package runner

import "testing"

// Pass one runs through the helper by default (#1093); only
// TODD_PASS_ONE=wrapper selects the mutation tool's own run.
func TestConfigFromPassOne(t *testing.T) {
	for _, v := range []string{"helper", "", "yes"} {
		if !ConfigFrom([]string{"TODD_PASS_ONE=" + v}).PassOne {
			t.Errorf("TODD_PASS_ONE=%q: PassOne off, want on", v)
		}
	}
	if !ConfigFrom(nil).PassOne {
		t.Error("no TODD_PASS_ONE: PassOne off, want on")
	}
	if ConfigFrom([]string{"TODD_PASS_ONE=wrapper"}).PassOne {
		t.Error("TODD_PASS_ONE=wrapper: PassOne on, want off")
	}
}

// LoadConfig reads TODD_PASS_ONE from the process env (#1090).
func TestLoadConfigReadsPassOne(t *testing.T) {
	t.Setenv("TODD_PASS_ONE", "wrapper")
	if LoadConfig().PassOne {
		t.Error("TODD_PASS_ONE=wrapper: LoadConfig PassOne on, want off")
	}
}
