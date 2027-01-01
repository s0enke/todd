package cached

import (
	"maps"
	"slices"
	"time"

	"github.com/s0enke/todd/internal/domainevent"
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

// unknownOrders gives one event for each reason in unknown (package -> why it
// has no order to compare), with its packages: their tests run whole.
func unknownOrders(unknown map[string]string) (events []domainevent.OrderUnknown) {
	by := map[string][]string{}
	for _, pkg := range slices.Sorted(maps.Keys(unknown)) {
		by[unknown[pkg]] = append(by[unknown[pkg]], pkg)
	}
	for _, reason := range slices.Sorted(maps.Keys(by)) {
		events = append(events, domainevent.OrderUnknown{Reason: reason, Packages: by[reason]})
	}
	return events
}
