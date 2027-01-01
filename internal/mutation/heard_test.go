package mutation

import (
	"github.com/s0enke/todd/internal/domainevent"
	"github.com/s0enke/todd/internal/domainevent/domaineventtest"
	"github.com/s0enke/todd/internal/runner"
)

// hear makes c emit its events to the memory that it returns (#1881).
func hear(c *runner.Config) *domaineventtest.Memory {
	heard := &domaineventtest.Memory{}
	c.Events = heard
	return heard
}

// storesHit are the stores of the hits that heard has, one for each event, in
// the order heard (#1881).
func storesHit(heard *domaineventtest.Memory) []string {
	var stores []string
	for _, e := range heard.Events() {
		switch hit := e.(type) {
		case domainevent.StoreHits:
			stores = append(stores, hit.Store)
		case domainevent.StoreHitOfRun:
			stores = append(stores, hit.Store)
		case domainevent.StoreHitOfPackage:
			stores = append(stores, hit.Store)
		case domainevent.StoreHitOfMutant:
			stores = append(stores, hit.Store)
		case domainevent.DetectionMapHit:
			stores = append(stores, "map pass one")
		}
	}
	return stores
}
