package lang

import (
	"errors"
	"testing"
)

// shapes is a language that answers Shape by the source's text; a source it
// does not hold does not parse.
type shapes struct {
	Language
	of map[string]Shape
}

func (s shapes) Shape(src []byte) (Shape, error) {
	shape, ok := s.of[string(src)]
	if !ok {
		return Shape{}, errors.New("does not parse")
	}
	return shape, nil
}

// Two versions of a file are the same code when their shapes are, line
// numbers and layout aside (Q85). A version that does not parse has no shape,
// so it is the same as none, itself included.
func TestSameCodeComparesShapes(t *testing.T) {
	t.Parallel()
	one := func(body string) map[string]Func { return map[string]Func{"f": {Body: body, From: 1, To: 2}} }
	l := shapes{of: map[string]Shape{
		"old":      {Skeleton: "s", Imports: "i", Funcs: one("b")},
		"moved":    {Skeleton: "s", Imports: "i", Funcs: map[string]Func{"f": {Body: "b", Layout: "l", From: 5, To: 9}}},
		"skeleton": {Skeleton: "other", Imports: "i", Funcs: one("b")},
		"imports":  {Skeleton: "s", Imports: "other", Funcs: one("b")},
		"body":     {Skeleton: "s", Imports: "i", Funcs: one("other")},
		"added":    {Skeleton: "s", Imports: "i", Funcs: map[string]Func{"f": {Body: "b"}, "g": {Body: "b"}}},
		"renamed":  {Skeleton: "s", Imports: "i", Funcs: map[string]Func{"g": {Body: "b"}}},
	}}
	for _, tc := range []struct {
		old, new string
		same     bool
	}{
		{"old", "old", true},
		{"old", "moved", true},
		{"old", "skeleton", false},
		{"old", "imports", false},
		{"old", "body", false},
		{"old", "added", false},
		{"added", "old", false},
		{"old", "renamed", false},
		{"old", "broken", false},
		{"broken", "old", false},
		{"broken", "broken", false},
	} {
		if got := SameCode(l, []byte(tc.old), []byte(tc.new)); got != tc.same {
			t.Errorf("%s to %s: got %v, want %v", tc.old, tc.new, got, tc.same)
		}
	}
}
