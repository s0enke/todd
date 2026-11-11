package php

import (
	"time"

	"github.com/s0enke/todd/internal/lang"
)

// TestCommandD is TestCommand with the limit a duration (Q84).
func (p PHP) TestCommandD(time.Duration) []string { return p.TestCommand("") }

// NamedTestsCommandD is NamedTestsCommand with the limit a duration.
func (p PHP) NamedTestsCommandD(_ time.Duration, tests []string) []string {
	return p.NamedTestsCommand("", tests)
}

// UnitsCommandD is UnitsCommand with a limit per call.
func (p PHP) UnitsCommandD(_ func([]lang.Unit) time.Duration, units []lang.Unit) []string {
	return p.UnitsCommand("", units)
}

// UnitsD is Units with the limit a duration.
func (p PHP) UnitsD(_ time.Duration, only []lang.Unit) *lang.Analysis { return p.Units("", only) }
