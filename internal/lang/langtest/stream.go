package langtest

import (
	"bytes"
	"encoding/json"
	"fmt"
)

// streamReport is the report of a helper run that sent the stream events
// stdout (Q148): the one of its last line (#1812). Another last line is an
// error.
func streamReport(stdout []byte) ([]byte, error) {
	lines := bytes.Split(bytes.TrimSpace(stdout), []byte("\n"))
	last := lines[len(lines)-1]
	var event struct{ Report json.RawMessage }
	err := json.Unmarshal(last, &event)
	if event.Report == nil {
		return nil, fmt.Errorf("the last line of the helper's stdout is no report event: %q (%v)", last, err)
	}
	return event.Report, nil
}
