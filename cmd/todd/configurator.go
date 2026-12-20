package main

import (
	"github.com/s0enke/todd/internal/cycle"
	"github.com/s0enke/todd/internal/toddignore"
)

// The Configurator (#1659) is this file: it builds the driven adapters and
// gives them to the core. Interim (#1666): it names the VCS port's package
// variable and cycle's Rev, so that rf can pass the port down; a later
// step builds the Git adapter here instead.
var _ = toddignore.VCS

var _ = cycle.Rev("")
