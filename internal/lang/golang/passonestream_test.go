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
