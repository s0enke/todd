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
	Content    string `json:"content"` // Write
	Edits      []struct {
		OldString  string `json:"old_string"`
		NewString  string `json:"new_string"`
		ReplaceAll bool   `json:"replace_all"`
	} `json:"edits"` // MultiEdit
}

// applyTool returns the file content after a Claude Write, Edit or MultiEdit.
func applyTool(tool, content string, in toolInput) (string, error) {
	switch tool {
	case "Write":
		return in.Content, nil
	case "Edit":
		return replace(content, in.FilePath, in.OldString, in.NewString, in.ReplaceAll)
	case "MultiEdit":
		var err error
		for _, e := range in.Edits {
			if content, err = replace(content, in.FilePath, e.OldString, e.NewString, e.ReplaceAll); err != nil {
				return "", err
			}
		}
		return content, nil
	}
	return "", errors.New(tool + " is not supported for test files")
}

// replace is one Claude edit. Like Claude, it fails when old is missing or
// (without replaceAll) not unique.
func replace(content, file, old, new string, replaceAll bool) (string, error) {
	n := strings.Count(content, old)
	switch {
	case old == "" || n == 0:
		return "", errors.New("old_string not found in " + file)
	case n > 1 && !replaceAll:
		return "", errors.New("old_string is not unique in " + file)
	case replaceAll:
		return strings.ReplaceAll(content, old, new), nil
	}
	return strings.Replace(content, old, new, 1), nil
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
