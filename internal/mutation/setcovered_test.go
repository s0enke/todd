package mutation

import (
	"errors"

	"github.com/s0enke/todd/internal/lang"
)

// unansweredPassOne is listedPassOne whose standing answer does not parse.
type unansweredPassOne struct {
	listedPassOne
	log string
}

func (k unansweredPassOne) StandingCommand([]lang.Line) *lang.Analysis {
	return &lang.Analysis{Argv: []string{"sh", "-c", `echo asked >> "$1"`, "sh", k.log}}
}

func (unansweredPassOne) ParseStanding([]byte) (map[lang.Line]lang.Stand, error) {
	return nil, errors.New("no answer")
}
