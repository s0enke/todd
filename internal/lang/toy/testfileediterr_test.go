package toy

import "testing"

// TestFileEditUnparsed: an edit whose old or new file toy cannot parse (a
// function with no closing }) has no answer.
func TestTestFileEditUnparsed(t *testing.T) {
	const good, bad = "eq() {\n\t:\n}\n", "eq() {\n\t:\n"
	for _, c := range []struct{ name, old, new string }{
		{"old", bad, good},
		{"new", good, bad},
	} {
		t.Run(c.name, func(t *testing.T) {
			if _, err := (Toy{}).TestFileEdit([]byte(c.old), []byte(c.new)); err == nil {
				t.Error("no error")
			}
		})
	}
}
