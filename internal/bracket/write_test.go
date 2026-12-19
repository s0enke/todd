package bracket

import "testing"

// A call that adds or changes exactly one code file is a Write of it
// (#1545); several files, a deletion or none are not.
func TestCallWrite(t *testing.T) {
	for name, tc := range map[string]struct {
		changes []Change
		ok      bool
	}{
		"one modified": {[]Change{{Path: "a.go", Status: Modified}}, true},
		"one added":    {[]Change{{Path: "a.go", Status: Added}}, true},
		"one deleted":  {[]Change{{Path: "a.go", Status: Deleted}}, false},
		"one typed":    {[]Change{{Path: "a.go", Status: "T"}}, false},
		"two":          {[]Change{{Path: "a.go", Status: Modified}, {Path: "b.go", Status: Added}}, false},
		"none":         {nil, false},
	} {
		t.Run(name, func(t *testing.T) {
			got, ok := Call{Changes: tc.changes}.Write()

			if ok != tc.ok || ok && got != tc.changes[0] {
				t.Errorf("Write() = %v, %v; want %v", got, ok, tc.ok)
			}
		})
	}
}
