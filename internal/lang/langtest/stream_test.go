package langtest

import "testing"

// A stream whose last line is no report event is an error that says so
// (#1812, Q148), and not an empty report.
func TestStreamReportWithoutAReport(t *testing.T) {
	b, err := streamReport([]byte(`{"verdict":{"ID":"a"}}` + "\n"))

	if b != nil || err == nil {
		t.Errorf("report %q, error %v; want none and an error", b, err)
	}
}
