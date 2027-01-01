package logfile

import (
	"encoding/json"
	"testing"

	"github.com/s0enke/todd/internal/domainevent"
)

// The line of a mutant that the store did not know names it as the line of a
// hit does (#1596).
func TestEventLineOfAStoreMissOfAMutant(t *testing.T) {
	msg, args := EventLine(domainevent.StoreMissOfMutant{Store: "map pass two", File: "a.go", Mutant: "m1"})

	got, err := json.Marshal(append([]any{msg}, args...))

	if want := `["store miss","store","map pass two","file","a.go","mutant","m1"]`; err != nil || string(got) != want {
		t.Errorf("line %s, error %v; want %s", got, err, want)
	}
}
