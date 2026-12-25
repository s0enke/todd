package runner

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/vcs"
)

// Conversions is l's conversion answer for covcache.StaleWith (#1443), run
// in a shadow copy of root with files set; nil if l has none. A command
// that exits non-zero or times out is no answer, whatever it printed
// (#1481).
func Conversions(vcs vcs.VCS, l lang.Language, c Config, root string, files map[string]string) func([]lang.Line) ([]lang.Line, error) {
	cv, ok := l.(lang.Converting)
	if !ok {
		return nil
	}
	return func(lines []lang.Line) ([]lang.Line, error) {
		shadow, problem := ShadowWith(vcs, root, files, VendorOf(l)...)
		if problem != "" {
			return nil, errors.New(problem)
		}
		defer func() { _ = os.RemoveAll(shadow) }()
		a := cv.ConversionsCommand(lines)
		if a.Fresh != "" {
			if link := linkAbove(shadow, nil, a.Fresh); link != "" {
				return nil, UnderLinkError{File: a.Fresh, Link: link}
			}
			if err := os.RemoveAll(filepath.Join(shadow, a.Fresh)); err != nil {
				return nil, err
			}
		}
		if err := WriteFiles(shadow, a.Files); err != nil {
			return nil, err
		}
		stdout, exit, timedOut, err := c.Run(shadow, c.TestTimeout, a.Argv)
		if err != nil {
			return nil, err
		}
		if exit != 0 || timedOut {
			return nil, fmt.Errorf("the conversion helper gave no answer (exit %d, timed out: %t)", exit, timedOut)
		}
		return cv.ParseConversions(stdout)
	}
}
