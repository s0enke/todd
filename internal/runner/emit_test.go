package runner

import (
	"maps"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/domainevent"
	"github.com/s0enke/todd/internal/domainevent/domaineventtest"
	"github.com/s0enke/todd/internal/lang/toy/toytest"
)

// The line of each domain event: its name and its fields, all of them. The
// readers of the metrics file depend on them (#1873).
func TestEmitWritesTheLineOfTheEvent(t *testing.T) {
	for name, c := range map[string]struct {
		event domainevent.Event
		want  map[string]any
	}{
		"a detected mutant needed pass two": {
			domainevent.MutantNeededPassTwo{File: "a.go", Line: 7, Mutator: "branch/if", ID: "m1", Units: 3, Package: "m/a", Test: "TestA", Took: 1500 * time.Millisecond},
			map[string]any{"msg": "pass 2 mutant", "file": "a.go", "line": 7.0, "mutator": "branch/if", "id": "m1", "units": 3.0, "survived": false, "package": "m/a", "test": "TestA", "ms": 1500.0},
		},
		"a mutant survived pass two": {
			domainevent.MutantNeededPassTwo{File: "b.go", Line: 8, Mutator: "statement/remove", ID: "m2", Units: 1, Survived: true, Took: time.Second},
			map[string]any{"msg": "pass 2 mutant", "file": "b.go", "line": 8.0, "mutator": "statement/remove", "id": "m2", "units": 1.0, "survived": true, "package": "", "test": "", "ms": 1000.0},
		},
	} {
		t.Run(name, func(t *testing.T) {
			log := filepath.Join(t.TempDir(), "log.jsonl")

			Exec{Log: log}.Emit(c.event) // no listener

			recs := toytest.Records(t, log)
			for _, r := range recs {
				maps.DeleteFunc(r, func(key string, _ any) bool { return key == "time" || key == "level" })
			}
			if want := []map[string]any{c.want}; !reflect.DeepEqual(recs, want) {
				t.Errorf("lines %v, want %v", recs, want)
			}
		})
	}
}

// The listener hears the event itself.
func TestEmitHandsTheEventToTheListener(t *testing.T) {
	var heard domaineventtest.Memory
	event := domainevent.MutantNeededPassTwo{ID: "m1", Took: time.Second}

	Exec{Events: &heard}.Emit(event)

	if got, want := heard.Events(), []domainevent.Event{event}; !slices.Equal(got, want) {
		t.Errorf("heard %v, want %v", got, want)
	}
}

// unlined is an event that has no line.
type unlined struct{ domainevent.Event }

// An event type with no line is a programming error: Emit panics and names
// the type. It writes no line and the listener hears nothing.
func TestEmitPanicsOnAnEventWithNoLine(t *testing.T) {
	log := filepath.Join(t.TempDir(), "log.jsonl")
	var heard domaineventtest.Memory
	defer func() {
		said, _ := recover().(string)
		if !strings.Contains(said, "runner.unlined") {
			t.Errorf("panic %q, want one that names runner.unlined", said)
		}
		if _, err := os.Stat(log); !os.IsNotExist(err) {
			t.Errorf("log file: %v, want none", err)
		}
		if got := heard.Events(); len(got) != 0 {
			t.Errorf("heard %v, want nothing", got)
		}
	}()

	Exec{Log: log, Events: &heard}.Emit(unlined{})
}
