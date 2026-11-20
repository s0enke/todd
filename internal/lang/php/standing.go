package php

import (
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

// ParseStanding reads providers.php's answer: each asked line a data
// provider ran, with the tests that take their data from that provider
// (#857).
func (PHP) ParseStanding(stdout []byte) (map[lang.Line]lang.Stand, error) {
	var answers []struct {
		lang.Line
		Tests []lang.Unit
	}
	if err := json.Unmarshal(stdout, &answers); err != nil {
		return nil, err
	}
	out := map[lang.Line]lang.Stand{}
	for _, a := range answers {
		out[a.Line] = lang.Stand{Tests: a.Tests}
	}
	return out, nil
}
