package mutation

import (
	"encoding/json"

	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
)

// streamMutation is a mutator whose run's stdout carries stream events
// (#1807, Q148): each line is one JSON object with one key, which names the
// kind: verdict, progress or report.
type streamMutation interface {
	StreamsEvents()
}

// runMutator runs argv, mutator's mutation run of pkg, in dir. For a
// streamMutation it logs each progress event when it arrives, and after the
// run how many stdout lines were no stream event; Ran.Stdout is then nil.
func runMutator(c runner.Config, mutator lang.Language, dir, pkg string, argv []string) (runner.Ran, error) {
	if _, ok := mutator.(streamMutation); !ok {
		return c.RunLimited(dir, c.MutationTimeout, argv)
	}
	skipped := 0
	ran, err := c.RunLines(dir, c.MutationTimeout, argv, func(line []byte) {
		var event map[string]json.RawMessage
		_ = json.Unmarshal(line, &event) // no JSON object: no kind
		var progress map[string]any
		_ = json.Unmarshal(event["progress"], &progress) // no record: nil
		switch {
		case len(event) != 1:
			skipped++
		case progress != nil:
			logProgressLine(pkg, progress, c)
		case event["verdict"] == nil && event["report"] == nil: // those two are still read from their files (#1811, #1812)
			skipped++
		}
	})
	if skipped != 0 {
		c.LogLine("pass 1 skipped lines", "package", pkg, "lines", skipped)
	}
	return ran, err
}
