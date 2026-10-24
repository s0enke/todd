package main

import (
	"errors"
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
