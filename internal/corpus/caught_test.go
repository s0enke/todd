package corpus

import (
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

// A step may state whether the mutation report names the test that caught
// each caught mutant (#2133): named or unnamed; without the field there is
// none to check.
func TestStepCaught(t *testing.T) {
	for field, want := range map[string]Caught{"caught: named": "named", "caught: unnamed": "unnamed", "kind: edit": ""} {
		var s Step
		if err := yaml.Unmarshal([]byte(field), &s); err != nil || s.Caught != want {
			t.Errorf("%s: caught %q, %v; want %q", field, s.Caught, err, want)
		}
	}
}

// Any other value is an error, so a typo never passes as a check that checks
// nothing.
func TestStepCaughtTypo(t *testing.T) {
	var s Step
	err := yaml.Unmarshal([]byte("kind: edit\ncaught: name\n"), &s)
	if err == nil || !strings.Contains(err.Error(), `line 2: caught: "name"`) {
		t.Errorf("err %v, want one naming the line and the value", err)
	}
}
