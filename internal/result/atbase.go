package result

import (
	"errors"
	"os"

	"github.com/s0enke/todd/internal/base"
	"github.com/s0enke/todd/internal/cycle"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/vcs"
)

// atBase is plainCounted's at: units run plainly in a copy of root's tree
// as it was at since (base.Tree), with whether each passed (#1514). The
// outcome store keys the run by root with since's files set, so a later
// check of the same tree takes the stored results and runs nothing; a file
// new since is keyed removed.
func atBase(vcs vcs.VCS, l lang.Language, c runner.Config, root string, since cycle.Base) func([]lang.Unit) (map[lang.UnitID]bool, string) {
	return func(units []lang.Unit) (map[lang.UnitID]bool, string) {
		return UnitsAtBase(vcs, l, c, root, since, units)
	}
}

// UnitsAtBase runs units plainly in a copy of root's tree as it was at
// since (base.Tree), with whether each passed. The outcome store keys the
// run by root with since's files set; a file new since is keyed removed
// (runner.Removed), as the copy leaves it out. A changed file that is no
// code is keyed as the copy has it (base.LastGreenFile): the record's
// content, else the blob at its Head, else at its Base, when its hash is
// the record's; else as on disk (#1589, #1624).
func UnitsAtBase(vcs vcs.VCS, l lang.Language, c runner.Config, root string, since cycle.Base, units []lang.Unit) (map[lang.UnitID]bool, string) {
	tree, problem := base.Tree(vcs, root, since)
	if problem != "" {
		return nil, problem
	}
	defer func() { _ = os.RemoveAll(tree) }()
	files := map[string]string{}
	for _, f := range since.ChangedBy(vcs, root) {
		b, err := base.LastGreenFile(vcs, root, since, f)
		if problem := base.Unread(f, err); problem != "" { // left out, the key would be of a tree without it (#2162)
			return nil, problem
		}
		if err == nil {
			files[f] = string(b)
		} else if !errors.Is(err, base.ErrNoContent) {
			files[f] = runner.Removed // new since: the base's tree has none (roborev 1471)
		}
	}
	_, _, results, _, problem := runner.UnitsIn(vcs, l, c, root, files, tree, units)
	return results, problem
}
