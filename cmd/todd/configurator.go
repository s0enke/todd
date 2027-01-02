package main

import (
	"github.com/s0enke/todd/internal/domainevent"
	"github.com/s0enke/todd/internal/domainevent/logfile"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/golang"
	"github.com/s0enke/todd/internal/lang/php"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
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

// mapsBroker is the broker that main gives the core: the real chain over
// kept, the store of the kept maps that the core gets beside it.
func mapsBroker(kept testrun.KeptMaps) runner.MapsBroker { return runwire.WiredBroker{Kept: kept} }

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

// loadConfig is the config of each todd command: that of the process env, with
// the log adapter as its listener (#1888). A config that is made without it
// logs nothing, so the lint forbids the other ways in production code.
func loadConfig() runner.Config {
	c := runner.LoadConfig()
	c.Metrics = "" // the log adapter writes the file
	c.Events = logfile.Files{Metrics: os.Getenv("TODD_METRICS")}
	return c
}

// both is a Listener that hands each event to two others.
type both struct{ first, second domainevent.Listener }

// Hear hands e and its origin to the first listener, and then to the second.
func (b both) Hear(of domainevent.Origin, e domainevent.Event) {
	b.first.Hear(of, e)
	b.second.Hear(of, e)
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
