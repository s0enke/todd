package main

import (
	"github.com/s0enke/todd/internal/base"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/runwire"
	"github.com/s0enke/todd/internal/vcs"
)

// The Configurator (#1659) is this file: it builds the driven adapters and
// gives them to the core.
var _ vcs.VCS = git.Adapter{} // the Git adapter implements the VCS port

// vcsPort is the VCS port's adapter that main gives the core: the Git
// adapter.
func vcsPort() vcs.VCS { return git.Adapter{} }

// mapsBroker is the broker of the coverage maps port that main gives the
// core: the wiring's, over the VCS port's adapter.
func mapsBroker() base.MapsBuilder { return runwire.Broker{VCS: vcsPort()} }
