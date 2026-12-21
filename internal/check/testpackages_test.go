package check

import (
	"path/filepath"
	"slices"
	"strings"

	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
)

// testPackaged is toy whose package list prints listed, the test package
// dirs, and logs "deps" for each run; it fails with fail. Its code files in
// the dirs WithTestPackages gives it are test code.
type testPackaged struct {
	toy.Toy
	listed, log string
	fail        bool
	dirs        []string
}

func (k testPackaged) DepsCommand() []string {
	exit := "0"
	if k.fail {
		exit = "1"
	}
	return []string{"sh", "-c", `echo deps >> "$1"; printf %s "$2"; exit "$3"`, "sh", k.log, k.listed, exit}
}

func (testPackaged) ParseTestPackages(stdout []byte) ([]string, error) {
	return strings.Fields(string(stdout)), nil
}

func (k testPackaged) WithTestPackages(dirs []string) lang.Language {
	k.dirs = dirs
	return k
}

func (k testPackaged) Classify(path string) lang.Kind {
	if kind := k.Toy.Classify(path); kind != lang.Production || !slices.Contains(k.dirs, filepath.Dir(path)) {
		return kind
	}
	return lang.Test
}
