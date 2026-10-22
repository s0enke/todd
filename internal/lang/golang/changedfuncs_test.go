package golang

import (
	"slices"
	"testing"
)

func TestChangedFuncs(t *testing.T) {
	src := []byte(`package calc

import "strings"

var sep = ","

// Join joins.
func Join(a []string) string {
	return strings.Join(a, sep)
}

type C struct{}

func (C) Sub(a, b int) int {
	return a - b
}
`)
	for _, c := range []struct {
		name    string
		changed map[int]bool
		want    []string
	}{
		{"body", map[int]bool{9: true}, []string{"Join"}},
		{"doc comment", map[int]bool{7: true}, []string{"Join"}},
		{"closing brace", map[int]bool{10: true}, []string{"Join"}},
		{"method", map[int]bool{14: true}, []string{"Sub"}},
		{"two funcs", map[int]bool{15: true, 8: true}, []string{"Join", "Sub"}},
		{"outside any func: whole package", map[int]bool{5: true, 9: true}, nil},
		{"new file: whole package", nil, nil},
	} {
		t.Run(c.name, func(t *testing.T) {
			got, err := Go{}.ChangedFuncs(src, c.changed)
			if err != nil {
				t.Fatal(err)
			}
			if !slices.Equal(got, c.want) || (got == nil) != (c.want == nil) {
				t.Errorf("got %q, want %q", got, c.want)
			}
		})
	}
	if _, err := (Go{}).ChangedFuncs([]byte("package"), map[int]bool{1: true}); err == nil {
		t.Error("broken source: want an error")
	}
}
