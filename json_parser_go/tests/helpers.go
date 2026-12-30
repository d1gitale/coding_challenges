package tests

import (
	"os"
	"testing"
)

func OpenFile(fn string, t *testing.T) *os.File {
	t.Helper()
	file, err := os.Open(fn)
	if err != nil {
		t.Fatal(err)
	}
	return file
}
