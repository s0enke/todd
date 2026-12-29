package corpus

import (
	"testing"

	"gopkg.in/yaml.v3"
)

// A step may state whether todd makes a start for it (#1700): yes or no;
// without the field there is nothing to check. Any other value is an error.
func TestStepStart(t *testing.T) {
	yes, no := true, false
	for field, want := range map[string]*bool{"start: yes": &yes, "start: no": &no, "kind: edit": nil} {
		var s Step
		if err := yaml.Unmarshal([]byte(field), &s); err != nil || (s.Start == nil) != (want == nil) {
			t.Errorf("%s: start stated: %v, %v; want %v", field, s.Start != nil, err, want != nil)
		} else if want != nil && *s.Start != *want {
			t.Errorf("%s: start %v, want %v", field, *s.Start, *want)
		}
	}
	if err := yaml.Unmarshal([]byte("start: once"), new(Step)); err == nil {
		t.Error("start: once: no error, want one")
	}
}
