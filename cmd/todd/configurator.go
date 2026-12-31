package main

import (
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/golang"
	"github.com/s0enke/todd/internal/lang/php"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/testrun"
	"github.com/s0enke/todd/internal/testrun/cached"
	"github.com/s0enke/todd/internal/vcs"

	"os"
)

// The Configurator (#1659) is this file: it builds the driven adapters and
// gives them to the core.
var _ vcs.VCS = git.Adapter{} // the Git adapter implements the VCS port

// vcsPort is the VCS port's adapter that main gives the core: the Git
// adapter.
func vcsPort() vcs.VCS { return git.Adapter{} }

var _ vcs.Store = git.Store{} // the Git adapter's store implements the port's Store

// bracketStore is the Bracket's store that main gives the core: the Git
// adapter's, for the work tree at root, with its own data in dir.
func bracketStore(root, dir string) vcs.Store { return git.Store{Root: root, Dir: dir} }

// keptMaps is the store of the kept maps that main gives the core: the file
// store.
func keptMaps() testrun.KeptMaps { return cached.Files{} }

// mapsBroker is the broker that main gives the core: the real chain over the
// store of the kept maps.
func mapsBroker() runner.MapsBroker { return runner.WiredBroker{Kept: keptMaps()} }
// keptMapsOf is the store of the kept maps that main gives the core for the
// project of c in l: the file store, which the clones of the project share
// (#2081). A map does not say what is installed in a vendor folder (Q78), so
// with one each clone has its own maps.
func keptMapsOf(l lang.Language, c runner.Config) testrun.KeptMaps {
	if _, ok := l.(lang.Vendored); ok {
		return cached.Files{}
	}
	return cached.Files{Project: c.Project}
}

// languages builds each adapter for the project root it finds (#388).
var languages = []struct {
	manifest string
	language func(root string) lang.Language
}{
	{"go.mod", func(string) lang.Language { return golang.Go{} }},
	{"toy.mod", func(string) lang.Language { return toy.Toy{} }},
	{"composer.json", func(root string) lang.Language {
		ignored, _ := vcsPort().Ignored(root) // #2166: a failure of git counts as no ignored file
		p := php.Ignoring(ignored)
		p.Suites = os.Getenv("TODD_PHP_SUITES")
		return p
	}},
}
