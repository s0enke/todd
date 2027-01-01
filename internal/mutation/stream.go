package mutation

import (
	"encoding/json"

	"github.com/s0enke/todd/internal/domainevent"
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
// run how many stdout lines were no stream event. Ran.Stdout is then the
// report that arrived (#1812), nil for none; of a run that was cut, it is the
// verdicts that arrived (#1811), one JSON object in each line.
func runMutator(c runner.Config, mutator lang.Language, dir, pkg string, argv []string) (runner.Ran, error) {
	if _, ok := mutator.(streamMutation); !ok {
		return c.RunLimited(dir, c.MutationTimeout, argv)
	}
	skipped := 0
	var verdicts, report []byte
	ran, err := c.RunLines(dir, c.MutationTimeout, argv, func(line []byte) {
		var event map[string]json.RawMessage
		_ = json.Unmarshal(line, &event) // no JSON object: no kind
		var progress, verdict, reported map[string]any
		_ = json.Unmarshal(event["progress"], &progress) // no record: nil
		_ = json.Unmarshal(event["verdict"], &verdict)
		_ = json.Unmarshal(event["report"], &reported)
		switch {
		case len(event) != 1:
			skipped++
		case progress != nil:
			c.Emit(domainevent.PassOneProgressed{Package: pkg, Fields: progress})
		case verdict != nil:
			verdicts = append(append(verdicts, event["verdict"]...), '\n')
		case reported != nil:
			report = event["report"]
		default:
			skipped++
		}
	})
	ran.Stdout = report
	if ran.TimedOut {
		ran.Stdout = verdicts
	}
	if skipped != 0 {
		c.Emit(domainevent.StreamLinesSkipped{Package: pkg, Lines: skipped})
	}
	return ran, err
}
