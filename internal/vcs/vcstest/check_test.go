package vcstest

import "testing"

// none answers no file for any question.
type none struct{}

func (none) IgnoredBy(root, patterns string) map[string]bool { return nil }

// Check tells an adapter's answer that is not the row's from one that is.
func TestCheckTellsAWrongAnswer(t *testing.T) {
	r := Row{Name: "one", Root: "sub", Patterns: "a.go\n", Want: map[string]bool{"a.go": true}}
	if err := r.Check(none{}, "/repo"); err == nil {
		t.Error("Check of a wrong answer: no error")
	}
	if err := (Row{Name: "none", Patterns: "a.go\n"}).Check(none{}, "/repo"); err != nil {
		t.Errorf("Check of a right answer: %v", err)
	}
}
