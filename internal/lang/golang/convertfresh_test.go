package golang

import "testing"

// The conversion helper's module dir is fresh: go builds every .go file in
// it, and reads a vendor dir or a go.work there (#1481).
func TestConversionsCommandInAFreshDir(t *testing.T) {
	if got := (Go{}).ConversionsCommand(nil).Fresh; got != ".todd-convert" {
		t.Errorf("fresh %q, want .todd-convert", got)
	}
}
