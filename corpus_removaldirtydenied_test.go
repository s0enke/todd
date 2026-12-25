package todd_test

import (
	"testing"

	"github.com/s0enke/todd/internal/corpus"
)

// The deny side of TestCorpusRemovalAfterTestAdd (#1890): the test added
// since the last green pins the deleted guard, and the last green's map does
// not know it. So nothing says that it ran the deleted lines, and the
// deletion that breaks it is no removal. Inline for the same reason.
func TestCorpusRemovalBreaksAddedTest(t *testing.T) {
	t.Parallel()
	runOutsideScenario(t, corpus.Scenario{Steps: []corpus.Step{
		{Kind: "outside", Does: "a Bash write adds a test that pins the high guard"},
		{Kind: "edit", Does: "delete the high guard", Expect: "deny", Cause: "refactor-breaks-tests"},
	}}, corpus.Fixture{
		Base: "ledger",
		Files: map[string]string{
			"fee.toy":      "fee() {\n\tif [ \"$1\" -gt 100 ]; then\n\t\techo 0\n\t\treturn\n\tfi\n\techo $(($1 / 10))\n}\n",
			"fee_test.toy": ". ./fee.toy\ntest_fee() {\n\t[ \"$(fee 50)\" = 5 ]\n}\ntest_fee_free() {\n\t[ \"$(fee 200)\" = 0 ]\n}\n",
		},
		Steps: []corpus.Change{
			{File: "fee_test.toy", Append: "test_fee_high() {\n\t[ \"$(fee 300)\" = 0 ]\n}\n"},
			{File: "fee.toy", Old: "\tif [ \"$1\" -gt 100 ]; then\n\t\techo 0\n\t\treturn\n\tfi\n", New: ""},
		},
	})
}
