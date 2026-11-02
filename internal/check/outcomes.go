package check

import "github.com/s0enke/todd/internal/lang"

func mutantResult(problems []string, i int, l lang.Language, c Config, root string, set map[string]string, units func(lang.Mutant) []lang.Unit, m lang.Mutant) lang.Result {
	var r lang.Result
	r, _, problems[i] = unitsResult(l, c, root, set, units(m))
	return r
}
