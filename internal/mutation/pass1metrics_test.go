package mutation

import (
	"github.com/s0enke/todd/internal/lang"
)

// metricResolving is a resolving toy that also reads its report's killed
// (k) and escaped (e) mutants, and lists the mutant L1 as killed.
type metricResolving struct{ resolving }

func (metricResolving) ParseMutation(b []byte) ([]lang.Mutant, error) {
	return parseStatus("k")(b)
}

func (metricResolving) ParseSurvivors(b []byte) ([]lang.Mutant, error) {
	return parseStatus("e")(b)
}

func (metricResolving) MutantList(string, []string) ([]string, string) {
	return []string{"sh", "-c", "printf 'k L1\\n' > report"}, "report"
}
