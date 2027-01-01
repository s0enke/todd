package langtest

import (
	"bytes"
	"encoding/json"
)

// streamReport is the report of a helper run that sent the stream events
// stdout (Q148): the one of its last line (#1812).
func streamReport(stdout []byte) ([]byte, error) {
	lines := bytes.Split(bytes.TrimSpace(stdout), []byte("\n"))
	var event struct{ Report json.RawMessage }
	err := json.Unmarshal(lines[len(lines)-1], &event)
	return event.Report, err
}
