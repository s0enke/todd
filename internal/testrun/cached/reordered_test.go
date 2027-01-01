package cached

import (
	"maps"
	"reflect"
	"slices"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/testrun"
)

// orderStore is a linkStore with proven maps.
type orderStore struct {
	linkStore
	proven []covermap.Taken
}

func (s *orderStore) NearestProven(string, covermap.Tree) []covermap.Taken { return s.proven }

// orderLog notes the metrics lines, each as message and fields.
type orderLog struct {
	msgs  []string
	lines []map[string]any
}

func (l *orderLog) log(msg string, args ...any) {
	fields := map[string]any{}
	for i := 0; i < len(args); i += 2 {
		fields[args[i].(string)] = args[i+1]
	}
	l.msgs, l.lines = append(l.msgs, msg), append(l.lines, fields)
}

// of are the fields of each line with the message msg.
func (l *orderLog) of(msg string) (lines []map[string]any) {
	for i, m := range l.msgs {
		if m == msg {
			lines = append(lines, l.lines[i])
		}
	}
	return lines
}

// orderTree links app and core, each package's hash in orderEdges.
var (
	orderTree  = covermap.Tree{Files: map[string]string{"app/a.go": "1", "core/c.go": "1"}, Environment: "go1"}
	orderLinks = map[string][]string{"m/app": {"m/app", "m/core"}, "m/core": {"m/core"}}
	orderEdges = map[string]string{"m/app": "a1", "m/core": "c1"}
)

// orderKept is a map of orderTree, its edges with those of changed, and orders.
func orderKept(changed map[string]string, orders map[string][]string) covermap.Taken {
	edges := maps.Clone(orderEdges)
	maps.Copy(edges, changed)
	return covermap.Taken{Tree: orderTree, Map: linkMap(), Deps: orderLinks, Edges: edges, Orders: orders}
}

// The refresh asks for the order of initialization of each package whose edge
// hash is another one than in the kept map, and of no other (#2233). Another
// order runs its tests whole, and so does an order that is not known, with
// one metrics line that has the reason. The new map has the hashes and the
// orders of its tree. The coverage map line says what the builds cost, also
// if no test runs.
func TestMapsRunsAReorderedPackageWhole(t *testing.T) {
	app := map[string]string{"m/app": "a0"}
	order := []string{"m/core", "m/app"}
	known := map[string][]string{"m/app": order}
	old := orderKept(nil, nil)
	old.Edges = nil
	other := orderKept(app, known)
	other.Tree.Environment = "go2"
	unknown := func(reason string, pkgs ...string) []map[string]any {
		return []map[string]any{{"reason": reason, "packages": pkgs}}
	}
	for _, c := range []struct {
		name   string
		kept   covermap.Taken
		proven []covermap.Taken
		answer []string
		asked  []string // for its order
		ran    []string
		orders map[string][]string // saved
		log    []map[string]any    // the lines of an unknown order
		cached []any               // of the coverage map lines
	}{
		{"the same edges", orderKept(nil, known), nil, nil,
			nil, nil, known, nil, nil},
		{"other edges, the same order", orderKept(app, known), nil, order,
			[]string{"m/app"}, nil, known, nil, []any{"kept"}},
		{"other edges, another order", orderKept(app, map[string][]string{"m/app": {"m/app"}}), nil, order,
			[]string{"m/app"}, []string{"m/app:"}, known, nil, []any{"stale"}},
		{"other edges, no answer", orderKept(app, known), nil, nil,
			[]string{"m/app"}, []string{"m/app:"}, map[string][]string{}, unknown("no-answer", "m/app"), []any{"stale"}},
		{"other edges, no stored order", orderKept(app, nil), nil, order,
			[]string{"m/app"}, []string{"m/app:"}, known, unknown("no-stored-order", "m/app"), []any{"stale"}},
		{"a map from before the hash", old, nil, order,
			nil, []string{"m/app:", "m/core:"}, map[string][]string{}, unknown("no-edge-hash", "m/app", "m/core"), []any{"stale"}},
		{"a map of another environment", other, nil, order,
			nil, []string{"every"}, nil, nil, []any{"full"}},
		{"a proven map with the order: asked once", orderKept(app, nil), []covermap.Taken{orderKept(app, known)}, order,
			[]string{"m/app"}, nil, known, nil, []any{"kept"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			store := &orderStore{linkStore{kept: c.kept}, c.proven}
			run := &linkRun{}
			log := &orderLog{}
			var asked []string
			m := Maps{
				Inner: run,
				Kept:  store,
				Scan: func(testrun.MapQ) (Scanned, string) {
					return Scanned{
						Now:   orderTree,
						Deps:  func() (map[string][]string, bool) { return orderLinks, true },
						Edges: func() (map[string]string, bool) { return orderEdges, true },
						Order: func(pkg string) []string {
							asked = append(asked, pkg)
							return c.answer
						},
					}, ""
				},
				Log:    log.log,
				Events: lined(log.log),
			}

			a := m.Map(testrun.MapQ{Root: "/root"})

			if a.Problem != "" || !slices.Equal(run.asked, c.ran) {
				t.Errorf("ran %v (problem %q), want %v", run.asked, a.Problem, c.ran)
			}
			if !slices.Equal(asked, c.asked) {
				t.Errorf("asked for the order of %v, want %v", asked, c.asked)
			}
			if len(store.saved) != 1 || !maps.Equal(store.saved[0].Edges, orderEdges) || !reflect.DeepEqual(store.saved[0].Orders, c.orders) {
				t.Errorf("saved %+v, want one map with the edges %v and the orders %v", store.saved, orderEdges, c.orders)
			}
			if got := log.of("order unknown"); !reflect.DeepEqual(got, c.log) {
				t.Errorf("logged %v, want %v", got, c.log)
			}
			var cached []any
			for _, line := range log.of("coverage map") {
				cached = append(cached, line["cached"])
				var builds any
				if len(c.asked) > 0 {
					builds = len(c.asked)
				}
				if line["units"] != 0 || line["order_builds"] != builds || (line["order_ms"] == nil) != (builds == nil) {
					t.Errorf("logged %v, want 0 units (linkRun gives no results), order_builds %v and its ms", line, builds)
				}
			}
			if !slices.Equal(cached, c.cached) {
				t.Errorf("coverage map lines %v, want %v", cached, c.cached)
			}
		})
	}
}

// orderFails is a run with a problem.
type orderFails struct{}

func (orderFails) Units(string, map[string]string, []lang.Unit) testrun.MapA {
	return testrun.MapA{Problem: "no run"}
}

// The line of a run with a problem has the cost of the builds too, and the ms
// are those of all builds (#2233).
func TestMapsLogsTheTimeOfAllOrders(t *testing.T) {
	log := &orderLog{}
	m := Maps{
		Inner: orderFails{},
		Kept:  &orderStore{linkStore: linkStore{kept: orderKept(map[string]string{"m/app": "a0", "m/core": "c0"}, nil)}},
		Scan: func(testrun.MapQ) (Scanned, string) {
			return Scanned{
				Now:   orderTree,
				Deps:  func() (map[string][]string, bool) { return orderLinks, true },
				Edges: func() (map[string]string, bool) { return orderEdges, true },
				Order: func(string) []string {
					time.Sleep(20 * time.Millisecond)
					return nil
				},
			}, ""
		},
		Log:    log.log,
		Events: lined(log.log),
	}

	m.Map(testrun.MapQ{Root: "/root"})

	lines := log.of("coverage map")
	if len(lines) != 1 || lines[0]["order_builds"] != 2 || lines[0]["problem"] != "no run" {
		t.Fatalf("logged %v, want one line with the problem and 2 builds", lines)
	}
	if ms, _ := lines[0]["order_ms"].(int64); ms < 40 || ms > lines[0]["ms"].(int64) {
		t.Errorf("order_ms %d, want 40 or more and at most the line's %v", ms, lines[0]["ms"])
	}
}

// A listing whose edges cannot be read answers nothing: every unit runs. One
// that cannot be listed at all is not read for its edges.
func TestMapsRunsEveryUnitWithoutTheEdges(t *testing.T) {
	for _, listed := range []bool{true, false} {
		run := &linkRun{}
		read := 0
		m := Maps{
			Inner: run,
			Kept:  &orderStore{linkStore: linkStore{kept: orderKept(nil, nil)}},
			Scan: func(testrun.MapQ) (Scanned, string) {
				return Scanned{
					Now:   orderTree,
					Deps:  func() (map[string][]string, bool) { return orderLinks, listed },
					Edges: func() (map[string]string, bool) { read++; return nil, false },
				}, ""
			},
			Log: func(string, ...any) {},
		}

		m.Map(testrun.MapQ{Root: "/root"})

		if want := map[bool]int{true: 1, false: 0}[listed]; !slices.Equal(run.asked, []string{"every"}) || read != want {
			t.Errorf("listed %t: ran %v and read the edges %d times, want every unit and %d", listed, run.asked, read, want)
		}
	}
}
