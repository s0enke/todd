package mutation

import (
	"github.com/s0enke/todd/internal/lang"
)

// astrayReport is a toy mutation run whose report has one survivor in add
// whose diff does not apply.
type astrayReport struct{ lang.Language }

func (astrayReport) Mutation(string, []string) ([]string, string) {
	report := "survived calc.toy 2 \techo $(($1 * $2))\n"
	return []string{"sh", "-c", `printf %s "$1" > report`, "sh", report}, "report"
}
