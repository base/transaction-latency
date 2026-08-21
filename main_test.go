package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestWriteToFileCreatesParentDirectory(t *testing.T) {
	filename := filepath.Join(t.TempDir(), "data", "results.csv")

	if err := writeToFile(filename, []stats{}); err != nil {
		t.Fatalf("writeToFile() error = %v", err)
	}

	if _, err := os.Stat(filename); err != nil {
		t.Fatalf("expected output file to exist: %v", err)
	}
}
