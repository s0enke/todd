package golang

import (
	"testing"

	"github.com/s0enke/todd/internal/lang"
)

// The pass-one helper says that its stdout carries stream events (#1807), so
// todd logs its progress while it runs.
func TestPassOneStreamsEvents(t *testing.T) {
	h, ok := Go{}.PassOneFor(lang.PassOneRun{}).(interface{ StreamsEvents() })

	if !ok {
		t.Fatal("the helper does not say that its stdout carries stream events")
	}
	h.StreamsEvents()
}

// The pass-one helper names no report file: its report is a stream event
// (#1812).
func TestPassOneNamesNoReportFile(t *testing.T) {
	if _, report := (Go{}).PassOneFor(lang.PassOneRun{}).Mutation("calc", nil); report != "" {
		t.Errorf("the helper names the report file %q, want none", report)
	}
}
