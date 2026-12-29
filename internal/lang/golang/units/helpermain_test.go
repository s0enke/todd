package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

// The program answers the question of its arguments on its standard output
// (#2068): pass one starts it so.
func TestMainAnswersItsArguments(t *testing.T) {
	root, logs := t.TempDir(), t.TempDir()
	writeFiles(t, root, map[string]string{"a.txt": "x\n"})
	writeFiles(t, logs, map[string]string{"r.1": "open a.txt\n"})
	t.Chdir(root)
	file, err := os.Create(filepath.Join(t.TempDir(), "out"))
	if err != nil {
		t.Fatal(err)
	}
	stdin(t, question(t, logs, root, root))
	args, stdout := os.Args, os.Stdout
	os.Args, os.Stdout = []string{"units", "reads"}, file

	main()

	os.Args, os.Stdout = args, stdout
	_ = file.Close()
	b, err := os.ReadFile(file.Name())
	var got reads
	if err != nil || json.Unmarshal(b, &got) != nil {
		t.Fatalf("read %v, output %q", err, b)
	}
	if want := (reads{Files: []string{"a.txt"}}); !reflect.DeepEqual(got, want) {
		t.Errorf("read %+v, want %+v", got, want)
	}
}

// A file is a program if anyone may run it (#2068): one execute bit is enough,
// and no other bit counts.
func TestIsProgram(t *testing.T) {
	for mode, want := range map[os.FileMode]bool{0o100: true, 0o010: true, 0o001: true, 0o666: false} {
		name := filepath.Join(t.TempDir(), "tool")
		if err := os.WriteFile(name, nil, 0o600); err != nil {
			t.Fatal(err)
		}
		if err := os.Chmod(name, mode); err != nil {
			t.Fatal(err)
		}
		if got := isProgram(name); got != want {
			t.Errorf("mode %o: %v, want %v", mode, got, want)
		}
	}
}
