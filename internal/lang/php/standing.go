package php

import (
	"encoding/json"

	"github.com/s0enke/todd/internal/lang"
)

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
