package main

import (
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/vcs"
)

// The Configurator (#1659) is this file: it builds the driven adapters and
// gives them to the core.
var _ vcs.VCS = git.Adapter{} // the Git adapter implements the VCS port

// vcsPort is the VCS port's adapter that main gives the core: the Git
// adapter.
func vcsPort() vcs.VCS { return git.Adapter{} }

// ignoredPaths are what the Git adapter names as the untracked paths git
// ignores under root, for the PHP adapter's no-code paths: none outside a
// repository.
func ignoredPaths(root string) []string { return git.IgnoredPaths(root) }
