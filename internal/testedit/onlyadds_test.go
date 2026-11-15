package testedit

import (
	"testing"

	"github.com/s0enke/todd/internal/lang"
)

// scriptedEdit is an adapter whose test file edit is e.
type scriptedEdit struct {
	lang.Language
	e lang.TestFileEdit
}

func (s scriptedEdit) TestFileEdit([]byte, []byte) (lang.TestFileEdit, error) { return s.e, nil }

func (scriptedEdit) Mentions(map[string][]byte, []string) ([]string, map[string]map[int]bool, bool, error) {
	return nil, nil, false, nil
}

// OnlyAdds: an edit that changes no helper, no type or const and nothing
// else next to the tests only adds (#654).
func TestOnlyAdds(t *testing.T) {
	for _, c := range []struct {
		name string
		e    lang.TestFileEdit
		want bool
	}{
		{"only tests", lang.TestFileEdit{}, true},
		{"a helper", lang.TestFileEdit{Helpers: map[int]bool{3: true}}, false},
		{"a type", lang.TestFileEdit{Decls: []string{"T"}}, false},
		{"something else", lang.TestFileEdit{Other: true}, false},
	} {
		t.Run(c.name, func(t *testing.T) {
			if got, err := OnlyAdds(scriptedEdit{e: c.e}, nil, nil); got != c.want || err != nil {
				t.Errorf("OnlyAdds = %v, %v; want %v", got, err, c.want)
			}
		})
	}
}
