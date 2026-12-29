package main

// reads are what the runs of a mutant read, relative to the module root,
// sorted, each once (#2068), in the form of the units helper's answer.
type reads struct {
	All      bool     `json:",omitempty"` // the log can't tell: it may have read every file
	Files    []string `json:",omitempty"` // opened, there or not
	Dirs     []string `json:",omitempty"` // listed
	Stats    []string `json:",omitempty"` // asked for by stat
	Programs []string `json:",omitempty"` // started, outside the module, by path
}
