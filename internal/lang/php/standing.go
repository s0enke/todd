package php

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"strings"

	"github.com/s0enke/todd/internal/lang"
)

//go:embed providers.php
var providersScript string

//go:embed uses.php
var usesScript string

// StandingCommand runs uses.php's answer for the suites, the uses of the
// asked class constants and property defaults (#856), then providers.php's
// under the coverage driver (coverageDriver), the lines a data provider ran
// no test (#857). The asked lines (Q102) come on stdin, which the shell
// reads one time for both scripts (#1810).
func (p PHP) StandingCommand(lines []lang.Line) *lang.Analysis {
	asked, _ := json.Marshal(lines) // lines and ints: no error
	return &lang.Analysis{
		Argv: []string{"sh", "-c", "asked=$(cat)\n" + coverageDriver + `printf '%s' "$asked" | php -r "$3" -- "$2" && printf '%s' "$asked" | php $covopts -r "$1" -- answer "$2"`, "sh",
			strings.TrimPrefix(providersScript, "<?php\n"), p.Suites, strings.TrimPrefix(usesScript, "<?php\n")},
		Stdin: asked,
	}
}

// ParseStanding reads the standing command's answers, one JSON array per
// script: each asked line with the lines standing for it (a constant's or
// property default's uses, #856; none if nothing uses it) or the tests
// that take their data from the provider that ran it (#857).
func (PHP) ParseStanding(stdout []byte) (map[lang.Line]lang.Stand, error) {
	out := map[lang.Line]lang.Stand{}
	d := json.NewDecoder(bytes.NewReader(stdout))
	for d.More() {
		var answers []struct {
			lang.Line
			Lines []lang.Line
			Tests []lang.Unit
		}
		if err := d.Decode(&answers); err != nil {
			return nil, err
		}
		for _, a := range answers {
			out[a.Line] = lang.Stand{Lines: a.Lines, Tests: a.Tests}
		}
	}
	return out, nil
}
