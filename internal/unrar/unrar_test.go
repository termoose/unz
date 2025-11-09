package unrar

import (
	"bytes"
	"os"
	"testing"
)

func TestExtractFile(t *testing.T) {
	filename := "test_archive.rar"

	// Skip if test file doesn't exist
	if _, err := os.Stat(filename); os.IsNotExist(err) {
		t.Skip("test_archive.rar not found - skipping test (create with: rar a test_archive.rar test_files/)")
	}

	targetDir := "test_output"
	defer os.RemoveAll(targetDir)

	err := ExtractFile(targetDir, filename, nil)
	if err != nil {
		t.Fatalf("error extracting RAR: %s", err)
	}

	// Verify target directory was created
	info, err := os.Stat(targetDir)
	if err != nil {
		t.Fatalf("could not find stats for %s: %s", targetDir, err)
	}

	if !info.IsDir() {
		t.Errorf("error creating target directory!")
	}

	// Check that at least some files were extracted
	entries, err := os.ReadDir(targetDir)
	if err != nil {
		t.Fatalf("could not read target directory: %s", err)
	}

	if len(entries) == 0 {
		t.Error("no files were extracted")
	}
}

func TestExtractStream(t *testing.T) {
	filename := "test_archive.rar"

	// Skip if test file doesn't exist
	if _, err := os.Stat(filename); os.IsNotExist(err) {
		t.Skip("test_archive.rar not found - skipping test")
	}

	// Read archive into memory
	archiveData, err := os.ReadFile(filename)
	if err != nil {
		t.Fatalf("could not read test archive: %s", err)
	}

	targetDir := "test_stream_output"
	defer os.RemoveAll(targetDir)

	err = ExtractStream(targetDir, bytes.NewReader(archiveData), nil)
	if err != nil {
		t.Fatalf("error extracting RAR from stream: %s", err)
	}

	// Verify extraction worked
	info, err := os.Stat(targetDir)
	if err != nil {
		t.Fatalf("could not find stats for %s: %s", targetDir, err)
	}

	if !info.IsDir() {
		t.Errorf("target should be a directory")
	}
}
