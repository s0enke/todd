package main

import (
	"encoding/json"
	"io"
	"os"
	"slices"
	"testing"
)

// A run names every package whose code embeds, its tests' and external
// tests' too, also one it runs no test of (#1528).
func TestRunTellsEmbedding(t *testing.T) {
	dir := t.TempDir()
	embed := "\n\nimport _ \"embed\"\n\n//go:embed in.txt\nvar in string\n"
	writeFiles(t, dir, map[string]string{
		"go.mod":                "module example.com/m\n\ngo 1.24\n",
		"code/code.go":          "package code" + embed,
		"code/in.txt":           "in\n",
		"none/none_test.go":     "package none\n\nimport \"testing\"\n\nfunc TestNone(t *testing.T) {}\n",
		"test/in.txt":           "in\n",
		"test/test_test.go":     "package test" + embed,
		"xtest/in.txt":          "in\n",
		"xtest/xtest_test.go":   "package xtest_test" + embed,
		".todd-units/only.json": `[{"Package": "example.com/m/none", "Test": "TestNone"}]`,
	})
	t.Chdir(dir)
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	stdout := os.Stdout
	os.Stdout = w
	out := make(chan []byte)
	go func() { b, _ := io.ReadAll(r); out <- b }()

	err = run("1m")

	os.Stdout = stdout
	_ = w.Close()
	var got struct{ Embedding []string }
	if b := <-out; err != nil || json.Unmarshal(b, &got) != nil {
		t.Fatalf("run: %v, output %q", err, b)
	}
	if want := []string{"example.com/m/code", "example.com/m/test", "example.com/m/xtest"}; !slices.Equal(got.Embedding, want) {
		t.Errorf("embedding %v, want %v", got.Embedding, want)
	}
}
