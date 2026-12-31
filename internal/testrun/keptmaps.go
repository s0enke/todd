package testrun

import "github.com/s0enke/todd/internal/covermap"

// KeptMaps is the side of the test run port that keeps taken maps between
// checks (#1597), by the root of a project. An answer is false if there is no
// such map, and the caller may change what it gets: the kept map stays. A store
// keeps the maps of at least the two trees saved last, for Save and for
// SaveProven each, and may drop older ones. A caller must therefore expect that
// Of has no map, and that Nearest gives one that is farther from now.
//
// A store of a project shares the maps of Save and of SaveProven between the
// clones of the project (#2081): root is then the clone that asks or saves.
// Each clone keeps its own maps of its last trees, but the save of another
// clone may drop them when they are old (#2082). Latest, the map of HEAD and
// the one of the last green are its own. A map that another clone made in
// another environment is no answer of Nearest or NearestProven. The answers of
// these two say in SavedBy whether the clone that asks saved them (#2084).
type KeptMaps interface {
	// Latest is the map that Save kept last.
	Latest(root string) (covermap.Taken, bool)
	// Nearest is the map of Save whose tree differs from now in the fewest
	// files, the one saved last of those (#763).
	Nearest(root string, now covermap.Tree) (covermap.Taken, bool)
	// Of is the map of Save that was taken of the files and in the environment
	// of now (#2233, #2234).
	Of(root string, now covermap.Tree) (covermap.Taken, bool)
	// Save keeps c as the latest map, in place of one of the same files.
	Save(root string, c covermap.Taken) error
	// Proven are the proven maps (Q140), the one saved last first. None of
	// them is an answer of Latest, Nearest or Of.
	Proven(root string) []covermap.Taken
	// NearestProven are the proven maps whose trees differ from now in the
	// fewest files, at most three, the one saved last first (#2081). None is
	// known to be of another environment: it would leave every unit stale.
	NearestProven(root string, now covermap.Tree) []covermap.Taken
	// SaveProven keeps c as a proven map, in place of one of the same files.
	SaveProven(root string, c covermap.Taken) error
	// Head is the map of git HEAD (#194), kept apart from the latest map: a
	// check of a dirty tree compares with HEAD.
	Head(root string) (covermap.Taken, bool)
	SaveHead(root string, c covermap.Taken) error
	// LastGreen is the map beside the record of the last green.
	LastGreen(root string) (covermap.Taken, bool)
	// SaveLastGreen keeps c beside the record. If it fails, an older map stays.
	SaveLastGreen(root string, c covermap.Taken) error
	// DropLastGreen removes the map beside the record.
	DropLastGreen(root string)
}
