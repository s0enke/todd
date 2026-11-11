package php

import (
	"reflect"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/lang"
)

// PHP ignores the limit (Q84): todd's watchdog stops a Codeception run, so
// a command that takes a limit is the same at any limit.
func TestCommandsIgnoreTheLimit(t *testing.T) {
	p := PHP{Suites: "unit"}
	units := []lang.Unit{{Package: `Tests\Unit\CalcTest`, Test: "testAdds"}}
	at := func(d time.Duration) func([]lang.Unit) time.Duration { return func([]lang.Unit) time.Duration { return d } }
	for name, c := range map[string]struct{ short, long, text any }{
		"every test":   {p.TestCommandD(time.Second), p.TestCommandD(time.Hour), p.TestCommand("")},
		"named tests":  {p.NamedTestsCommandD(time.Second, []string{"testAdds"}), p.NamedTestsCommandD(time.Hour, []string{"testAdds"}), p.NamedTestsCommand("", []string{"testAdds"})},
		"units":        {p.UnitsCommandD(at(time.Second), units), p.UnitsCommandD(at(time.Hour), units), p.UnitsCommand("", units)},
		"coverage map": {p.UnitsD(time.Second, units), p.UnitsD(time.Hour, units), p.Units("", units)},
	} {
		if !reflect.DeepEqual(c.short, c.long) || !reflect.DeepEqual(c.short, c.text) {
			t.Errorf("%s: %q at 1 s, %q at 1 h, want both %q", name, c.short, c.long, c.text)
		}
	}
}
