package mode

import "testing"

func TestAsks(t *testing.T) {
	for m, want := range map[Mode]bool{"": true, On: true, Off: false} {
		for _, q := range []Question{Undetected, Lost, New} {
			if got := m.Asks(q); got != want {
				t.Errorf("%q asks %s: got %v, want %v", m, q, got, want)
			}
		}
	}
}

func TestParse(t *testing.T) {
	for v, want := range map[string]Mode{"": On, "on": On, "off": Off} {
		if got, err := Parse(v); got != want || err != nil {
			t.Errorf("%q: got %q, %v, want %q", v, got, err, want)
		}
	}
	if _, err := Parse("of"); err == nil || err.Error() != `"of" is not on or off` {
		t.Errorf("of: got %v", err)
	}
}
