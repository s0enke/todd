package runner

import "testing"

// Whether a run printed something other than space is asked of its whole
// lines, however its output is split into writes (#1806).
func TestLineWriterPrinted(t *testing.T) {
	for _, c := range []struct {
		name   string
		writes []string
		want   bool
	}{
		{"a line, then space", []string{"a\n", "\n"}, true},
		{"a space of two bytes in two writes", []string{"\xc2", "\xa0\n"}, false},
	} {
		t.Run(c.name, func(t *testing.T) {
			w := &lineWriter{line: func([]byte) {}}
			for _, p := range c.writes {
				_, _ = w.Write([]byte(p))
			}
			if w.printed != c.want {
				t.Errorf("printed %v after %q, want %v", w.printed, c.writes, c.want)
			}
		})
	}
}
