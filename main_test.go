package main

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestWriteToFileCreatesParentDirectory(t *testing.T) {
	filename := filepath.Join(t.TempDir(), "nested", "flashblocks-us-east.csv")

	err := writeToFile(filename, []stats{
		{
			SentAt:          time.Unix(1, 0),
			TxnHash:         "0xabc",
			IncludedInBlock: 123,
			InclusionDelay:  250 * time.Millisecond,
		},
	})
	if err != nil {
		t.Fatalf("writeToFile returned error: %v", err)
	}

	if _, err := os.Stat(filename); err != nil {
		t.Fatalf("expected output file to be created: %v", err)
	}
}
