package main

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// toolInput is the part of a Claude file-edit payload todd needs.
type toolInput struct {
	FilePath   string `json:"file_path"`
	OldString  string `json:"old_string"`
	NewString  string `json:"new_string"`
	ReplaceAll bool   `json:"replace_all"`
}

// applyEdit returns the file content after a Claude Edit. Like Claude, it
// fails when old_string is missing or (without replace_all) not unique.
func applyEdit(content string, in toolInput) (string, error) {
	n := strings.Count(content, in.OldString)
	switch {
	case in.OldString == "" || n == 0:
		return "", errors.New("old_string not found in " + in.FilePath)
	case n > 1 && !in.ReplaceAll:
		return "", errors.New("old_string is not unique in " + in.FilePath)
	case in.ReplaceAll:
		return strings.ReplaceAll(content, in.OldString, in.NewString), nil
	}
	return strings.Replace(content, in.OldString, in.NewString, 1), nil
}

// shadowCopy copies the project root (without .git) to a new temp folder.
// The caller removes it.
func shadowCopy(root string) (string, error) {
	dst, err := os.MkdirTemp("", "todd-shadow-")
	if err != nil {
		return "", err
	}
	err = filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(root, path)
		target := filepath.Join(dst, rel)
		info, err := d.Info()
		if err != nil {
			return err
		}
		switch {
		case d.IsDir() && d.Name() == ".git":
			return filepath.SkipDir
		case d.IsDir():
			return os.MkdirAll(target, info.Mode().Perm()|0o700)
		case d.Type()&fs.ModeSymlink != 0:
			link, err := os.Readlink(path)
			if err != nil {
				return err
			}
			return os.Symlink(link, target)
		case d.Type().IsRegular():
			b, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			return os.WriteFile(target, b, info.Mode().Perm())
		}
		return nil // sockets, devices: skip
	})
	if err != nil {
		_ = os.RemoveAll(dst)
		return "", err
	}
	return dst, nil
}
