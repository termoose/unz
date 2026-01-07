package uniso

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/kdomanski/iso9660"
)

func TestExtract(t *testing.T) {
	// Create a test ISO file
	filename := "test_archive.iso"
	targetDir := "test"

	// Create test ISO for testing
	if err := createTestISO(filename); err != nil {
		t.Fatalf("could not create test ISO: %s", err)
	}
	defer os.Remove(filename)
	defer os.RemoveAll(targetDir)

	err := ExtractFile(targetDir, filename, nil)
	if err != nil {
		t.Errorf("error extracting ISO: %s", err)
	}

	info, err := os.Stat(targetDir)
	if err != nil {
		t.Fatalf("could not find stats for %s: %s", targetDir, err)
	}

	if !info.IsDir() {
		t.Errorf("error creating target directory!")
	}

	// Check if test file was extracted
	fileInfo, err := os.Stat(filepath.Join(targetDir, "test.txt"))
	if err != nil {
		t.Fatalf("no stats for file: %s", err)
	}

	if fileInfo.IsDir() {
		t.Errorf("test.txt should not be a directory")
	}
}

// createTestISO creates a simple ISO file for testing
func createTestISO(filename string) error {
	// Create a new ISO writer
	writer, err := iso9660.NewWriter()
	if err != nil {
		return err
	}
	defer writer.Cleanup()

	// Add a test file
	testContent := []byte("This is a test file for ISO extraction")
	if err := writer.AddFile(bytes.NewReader(testContent), "test.txt"); err != nil {
		return err
	}

	// Create output file
	outFile, err := os.OpenFile(filename, os.O_WRONLY|os.O_TRUNC|os.O_CREATE, 0644)
	if err != nil {
		return err
	}
	defer outFile.Close()

	// Write ISO image
	return writer.WriteTo(outFile, "test_volume")
}
