package main

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/domainevent"
	"github.com/s0enke/todd/internal/domainevent/domaineventtest"
)

// The config of each todd command has the log adapter as its listener
// (#1888): an event is one line in the file that TODD_METRICS names, with the
// check id and the route of the config at the time of the event.
func TestLoadConfigWritesEachEventToTheMetricsFile(t *testing.T) {
	metrics := filepath.Join(t.TempDir(), "metrics.jsonl")
	t.Setenv("TODD_METRICS", metrics)

	c := loadConfig()
	c.CheckID, c.Route = "c1", "weakened"
	c.Emit(domainevent.TestsSelected{Package: "calc", Whole: "new"})

	b, err := os.ReadFile(metrics)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{`"INFO","msg":"selection","package":"calc","whole":"new","check_id":"c1","route":"weakened"}` + "\n"}
	if got := untimed(string(b)); !slices.Equal(got, want) {
		t.Errorf("lines %q, want %q", got, want)
	}
}

// Both listeners hear each event with its origin.
func TestBothHearEachEvent(t *testing.T) {
	var first, second domaineventtest.Memory
	of, e := domainevent.Origin{CheckID: "c1"}, domainevent.TestsSelected{Package: "calc"}

	both{&first, &second}.Hear(of, e)

	want := []domaineventtest.Heard{{Of: of, Event: e}}
	for name, heard := range map[string]*domaineventtest.Memory{"first": &first, "second": &second} {
		if got := heard.Heard(); !slices.Equal(got, want) {
			t.Errorf("the %s heard %v, want %v", name, got, want)
		}
	}
}
