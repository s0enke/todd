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
	at := func(d time.Duration) func([]lang.Unit) time.Duration {
		return func([]lang.Unit) time.Duration { return d }
	}
	for name, c := range map[string]struct{ short, long, text any }{
		"every test":   {p.TestCommand(time.Second), p.TestCommand(time.Hour), p.TestCommand(0)},
		"named tests":  {p.NamedTestsCommand(time.Second, []string{"testAdds"}), p.NamedTestsCommand(time.Hour, []string{"testAdds"}), p.NamedTestsCommand(0, []string{"testAdds"})},
		"units":        {p.UnitsCommand(at(time.Second), units), p.UnitsCommand(at(time.Hour), units), p.UnitsCommand(nil, units)},
		"coverage map": {p.Units(time.Second, units), p.Units(time.Hour, units), p.Units(0, units)},
	} {
		if !reflect.DeepEqual(c.short, c.long) || !reflect.DeepEqual(c.short, c.text) {
			t.Errorf("%s: %q at 1 s, %q at 1 h, want both %q", name, c.short, c.long, c.text)
		}
	}
}
