package covcache

import (
	"maps"
	"reflect"
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/staleness"
)

// orderedMap is linkedMap with an edge hash for each package and an order for
// app and cli.
func orderedMap() covermap.Cache {
	c := linkedMap()
	c.Edges = map[string]string{"m/app": "a1", "m/core": "c1", "m/cli": "l1"}
	c.Orders = map[string][]string{"m/app": {"m/core", "m/app"}, "m/cli": {"m/cli"}}
	return c
}

// A package whose edge hash changed, but not its set of linked packages, is
// asked for its order of initialization: another order, or none to compare,
// makes its tests stale (#2233). No other package is asked. A package without
// an order to compare has the reason.
func TestReordered(t *testing.T) {
	appChanged := map[string]string{"m/app": "a2", "m/core": "c1", "m/cli": "l1"}
	for _, c := range []struct {
		name    string
		known   func(*covermap.Cache)
		edges   map[string]string
		order   []string // the answer for each package asked
		asked   []string
		stale   []string
		orders  map[string][]string
		unknown map[string]string
	}{
		{"the same edges", func(*covermap.Cache) {}, orderedMap().Edges, nil,
			nil, []string{}, orderedMap().Orders, nil},
		{"other edges, the same order", func(*covermap.Cache) {}, appChanged, []string{"m/core", "m/app"},
			[]string{"m/app"}, []string{}, orderedMap().Orders, nil},
		{"other edges, another order", func(*covermap.Cache) {}, appChanged, []string{"m/app", "m/core"},
			[]string{"m/app"}, []string{"m/app:"}, map[string][]string{"m/app": {"m/app", "m/core"}, "m/cli": {"m/cli"}}, nil},
		{"other edges, no order", func(*covermap.Cache) {}, appChanged, nil,
			[]string{"m/app"}, []string{"m/app:"}, map[string][]string{"m/cli": {"m/cli"}}, map[string]string{"m/app": "no-answer"}},
		{"other edges, no order in the map", func(c *covermap.Cache) { delete(c.Orders, "m/app") }, appChanged, []string{"m/core", "m/app"},
			[]string{"m/app"}, []string{"m/app:"}, orderedMap().Orders, map[string]string{"m/app": "no-stored-order"}},
		{"other edges, no order at all", func(c *covermap.Cache) { delete(c.Orders, "m/app") }, appChanged, nil,
			[]string{"m/app"}, []string{"m/app:"}, map[string][]string{"m/cli": {"m/cli"}}, map[string]string{"m/app": "no-answer"}},
		{"other edges in two packages", func(*covermap.Cache) {}, map[string]string{"m/app": "a2", "m/core": "c1", "m/cli": "l2"}, []string{"m/cli"},
			[]string{"m/app", "m/cli"}, []string{"m/app:"}, map[string][]string{"m/app": {"m/cli"}, "m/cli": {"m/cli"}}, nil},
		{"a map from before the hash", func(c *covermap.Cache) { c.Edges, c.Orders = nil, nil }, orderedMap().Edges, []string{"m/app"},
			nil, []string{"m/app:", "m/cli:", "m/core:"}, map[string][]string{},
			map[string]string{"m/app": "no-edge-hash", "m/cli": "no-edge-hash", "m/core": "no-edge-hash"}},
		{"an order without a hash", func(c *covermap.Cache) { delete(c.Edges, "m/app") }, orderedMap().Edges, []string{"m/app"},
			nil, []string{"m/app:"}, map[string][]string{"m/cli": {"m/cli"}}, map[string]string{"m/app": "no-edge-hash"}},
		{"another set of linked packages", func(c *covermap.Cache) { c.Deps["m/app"] = []string{"m/app"} }, appChanged, []string{"m/app"},
			nil, []string{}, map[string][]string{"m/cli": {"m/cli"}}, nil},
		{"a package that the map does not know", func(c *covermap.Cache) { delete(c.Deps, "m/app") }, appChanged, []string{"m/app"},
			nil, []string{}, map[string][]string{"m/cli": {"m/cli"}}, nil},
		{"a language without the hash", func(*covermap.Cache) {}, nil, nil,
			nil, []string{}, map[string][]string{}, nil},
	} {
		t.Run(c.name, func(t *testing.T) {
			kept := orderedMap()
			c.known(&kept)
			var asked []string

			got := staleness.Reordered(kept, linkedMap().Deps, c.edges, func(pkg string) []string {
				asked = append(asked, pkg)
				return c.order
			})

			if !slices.Equal(asked, c.asked) {
				t.Errorf("asked for the order of %v, want %v", asked, c.asked)
			}
			if names := unitNames(got.Stale); !slices.Equal(names, c.stale) {
				t.Errorf("stale %v, want %v", names, c.stale)
			}
			if !reflect.DeepEqual(got.Orders, c.orders) {
				t.Errorf("orders %v, want %v", got.Orders, c.orders)
			}
			if !maps.Equal(got.Unknown, c.unknown) {
				t.Errorf("without an order %v, want %v", got.Unknown, c.unknown)
			}
		})
	}
}
