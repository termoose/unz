package untar

import (
	"os"
	"path/filepath"
	"testing"
)

func TestExtract(t *testing.T) {
	filename := "test_archive.tar"
	targetDir := "test"

	defer os.RemoveAll(targetDir)

	handle, err := os.Open(filename)
	if err != nil {
		t.Errorf("could not open file: %s", filename)
	}
	defer handle.Close()

	err = ExtractFromReader(targetDir, handle, nil)
	if err != nil {
		t.Errorf("error extracting tar: %s", err)
	}

	info, err := os.Stat(targetDir)
	if err != nil {
		t.Fatalf("could not find stats for %s: %s", targetDir, err)
	}

	if !info.IsDir() {
		t.Errorf("error creating target directory!")
	}

	fileInfo, err := os.Stat(filepath.Join(targetDir, "test_archive/folder/2"))
	if err != nil {
		t.Fatalf("no stats for file: %s", err)
	}

	if fileInfo.IsDir() {
		t.Errorf("it should not be a directory")
	}
}
