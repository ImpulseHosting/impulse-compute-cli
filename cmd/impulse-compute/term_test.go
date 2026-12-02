package main

import (
	"os"
	"testing"
)

// /dev/null is a character device and no terminal: with it on stdin the CLI
// never prompts (and so never reads an empty answer as a value).
func TestDevNullIsNoTerminal(t *testing.T) {
	f, err := os.Open("/dev/null")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if isTerminal(f) {
		t.Fatal("/dev/null taken for a terminal")
	}
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	defer w.Close()
	if isTerminal(r) {
		t.Fatal("a pipe taken for a terminal")
	}
}
