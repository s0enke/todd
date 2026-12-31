package cached

import (
	"maps"
	"slices"
	"time"
)

// orders asks for the order of initialization of a package once (#2233): the
// refresh compares its tree with more than one map. It counts what the
// builds cost.
type orders struct {
	ask    func(pkg string) []string
	kept   map[string][]string
	builds int
	took   time.Duration
}

func (o *orders) of(pkg string) []string {
	if order, ok := o.kept[pkg]; ok {
		return order
	}
	start := time.Now()
	order := o.ask(pkg)
	o.took += time.Since(start)
	o.builds++
	if o.kept == nil {
		o.kept = map[string][]string{}
	}
	o.kept[pkg] = order
	return order
}

// cost is how many orders were built and the ms of all builds, for the
// coverage map line; nothing if none was.
func (o *orders) cost() []any {
	if o.builds == 0 {
		return nil
	}
	return []any{"order_builds", o.builds, "order_ms", o.took.Milliseconds()}
}

// logUnknown logs one line for each reason in unknown (package -> why it has
// no order to compare), with its packages: their tests run whole.
func logUnknown(log func(msg string, args ...any), unknown map[string]string) {
	by := map[string][]string{}
	for _, pkg := range slices.Sorted(maps.Keys(unknown)) {
		by[unknown[pkg]] = append(by[unknown[pkg]], pkg)
	}
	for _, reason := range slices.Sorted(maps.Keys(by)) {
		log("order unknown", "reason", reason, "packages", by[reason])
	}
}
