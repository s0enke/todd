package runner

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/staleness"
	"github.com/s0enke/todd/internal/testrun"
	"github.com/s0enke/todd/internal/vcs"
)

// BindingsOf are the bindings of now, the tree that todd scanned in dir, a
// copy of the project at root: those that a kept map of root has for it
// (#2234), else a load of a copy of dir.
func BindingsOf(kept testrun.KeptMaps, vcs vcs.VCS, l lang.Language, c Config, root, dir string, now covermap.Tree) (lang.Bindings, error) {
	b, ok := l.(lang.Binder)
	if !ok {
		return nil, nil
	}
	if keptMap, _ := kept.Of(root, now); keptMap.Tree.Bindings != nil {
		return keptMap.Tree.Bindings, nil
	}
	shadow, problem := ShadowWith(vcs, dir, nil, VendorOf(l)...)
	if problem != "" {
		return nil, errors.New(problem)
	}
	defer func() { _ = os.RemoveAll(shadow) }()
	return load(b, c, shadow)
}

// Bindings are the bindings of root's tree with files set (#2231), nil if l
// knows none: those that a kept map of root has for it, else a load.
func Bindings(kept testrun.KeptMaps, vcs vcs.VCS, l lang.Language, c Config, root string, files map[string]string) (lang.Bindings, error) {
	b, ok := l.(lang.Binder)
	if !ok {
		return nil, nil
	}
	shadow, problem := ShadowWith(vcs, root, files, VendorOf(l)...)
	if problem != "" {
		return nil, errors.New(problem)
	}
	defer func() { _ = os.RemoveAll(shadow) }()
	if now, err := staleness.Scan(vcs, shadow, l); err == nil {
		now.Environment = MapEnvironment(l, c, root)
		if keptMap, _ := kept.Of(root, now); keptMap.Tree.Bindings != nil {
			return keptMap.Tree.Bindings, nil
		}
	}
	return load(b, c, shadow)
}

// load asks b's command for the bindings of the tree in shadow, a copy of its
// own, as the command writes files there. A check loads each tree once
// (List). A command that exits non-zero or times out is no answer, whatever
// it printed.
func load(b lang.Binder, c Config, shadow string) (lang.Bindings, error) {
	a := b.BindingsCommand()
	if err := placeHelper(shadow, a); err != nil {
		return nil, err
	}
	stdout, exit, timedOut, err := c.listing(shadow, a.Argv, true, c.loadRun)()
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
