package runner

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/vcs"
)

// Bindings are the bindings of root's tree with files set (#2231), nil if l
// knows none. The adapter's command runs in a shadow copy of its own, as it
// writes files there, and a check asks once for each tree (List). A command
// that exits non-zero or times out is no answer, whatever it printed.
func Bindings(vcs vcs.VCS, l lang.Language, c Config, root string, files map[string]string) (lang.Bindings, error) {
	b, ok := l.(lang.Binder)
	if !ok {
		return nil, nil
	}
	shadow, problem := ShadowWith(vcs, root, files, VendorOf(l)...)
	if problem != "" {
		return nil, errors.New(problem)
	}
	defer func() { _ = os.RemoveAll(shadow) }()
	a := b.BindingsCommand()
	if err := placeHelper(shadow, a); err != nil {
		return nil, err
	}
	stdout, exit, timedOut, err := c.List(shadow, a.Argv)
	if err != nil {
		return nil, err
	}
	if exit != 0 || timedOut {
		return nil, fmt.Errorf("the helper for the bindings gave no answer (exit %d, timed out: %t)", exit, timedOut)
	}
	return b.ParseBindings(stdout)
}

// placeHelper writes a's files into shadow, a copy of the project. Nothing of
// the project is left at a.Fresh (#1481).
func placeHelper(shadow string, a *lang.Analysis) error {
	if a.Fresh != "" {
		if link := linkAbove(shadow, nil, a.Fresh); link != "" {
			return UnderLinkError{File: a.Fresh, Link: link}
		}
		if err := os.RemoveAll(filepath.Join(shadow, a.Fresh)); err != nil {
			return err
		}
	}
	return WriteFiles(shadow, a.Files)
}
