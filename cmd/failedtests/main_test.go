package main

import (
	"os"
	"path/filepath"
	"testing"
)

// The command reads the stream on stdin and prints to stdout (#937).
func TestMainReadsStdin(t *testing.T) {
	dir := t.TempDir()
	in, out := filepath.Join(dir, "in.jsonl"), filepath.Join(dir, "out")
	stream := `{"Action":"output","Package":"c","Output":"panic: init\n"}` + "\n" + `{"Action":"fail","Package":"c"}` + "\n"
	if err := os.WriteFile(in, []byte(stream), 0o644); err != nil {
		t.Fatal(err)
	}
	stdin, err := os.Open(in)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = stdin.Close() }()
	stdout, err := os.Create(out)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = stdout.Close() }()
	was, wasOut := os.Stdin, os.Stdout
	os.Stdin, os.Stdout = stdin, stdout
	defer func() { os.Stdin, os.Stdout = was, wasOut }()

	main()

	if got, _ := os.ReadFile(out); string(got) != "panic: init\n" {
		t.Errorf("printed %q, want %q", got, "panic: init\n")
	}
}
