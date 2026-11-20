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

// StandingCommand runs providers.php's answer for the suites under the
// coverage driver (coverageDriver), with the asked lines in
// .todd-standing.json: the lines a data provider ran no test (Q102, #857).
func (p PHP) StandingCommand(lines []lang.Line) *lang.Analysis {
	asked, _ := json.Marshal(lines) // lines and ints: no error
	return &lang.Analysis{
		Files: map[string][]byte{".todd-standing.json": asked},
		Argv:  []string{"sh", "-c", coverageDriver + `php $covopts -r "$1" -- answer "$2"`, "sh", strings.TrimPrefix(providersScript, "<?php\n"), p.Suites},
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
