package golang

import (
	"errors"
	"testing"

	"github.com/s0enke/todd/internal/lang"
)

// The helper's answer that a package does not build is the port's typed
// error, with the package (#2059).
func TestParseUnitsOfAPackageThatDoesNotBuild(t *testing.T) {
	_, err := Go{}.ParseUnits([]byte(`{"NoBuild":"example.com/calc/cmd/tool"}`))

	if !errors.Is(err, lang.ErrNoBuild) || err.Error() != "go file does not build: example.com/calc/cmd/tool" {
		t.Errorf("got %v, want lang.ErrNoBuild for example.com/calc/cmd/tool", err)
	}
}

// A run that did not take place says nothing about the tree: an error, but
// not that one (#2059).
func TestParseUnitsOfNoAnswer(t *testing.T) {
	for name, stdout := range map[string]string{
		"nothing": "",
		"no JSON": "Error response from daemon: file does not build\n",
	} {
		if _, err := (Go{}).ParseUnits([]byte(stdout)); err == nil || errors.Is(err, lang.ErrNoBuild) {
			t.Errorf("%s: got %v, want an error that is not lang.ErrNoBuild", name, err)
		}
	}
}
