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

	err := ExtractFromPath(targetDir, filename, nil)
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

func TestShouldCreateSubdirFile(t *testing.T) {
	// ISOs always create subdirectories to avoid flooding the target directory
	// This is the safest behavior since ISOs typically contain many top-level items

	// Test with single top-level item - should still create subdir
	filename := "test_single.iso"
	if err := createTestISOSingleItem(filename); err != nil {
		t.Fatalf("could not create test ISO: %s", err)
	}
	defer os.Remove(filename)

	shouldCreate, err := ShouldCreateSubdirFile(filename)
	if err != nil {
		t.Fatalf("error checking subdir: %s", err)
	}

	if !shouldCreate {
		t.Errorf("ISOs should always create subdir")
	}

	// Test with multiple top-level items - should create subdir
	filename2 := "test_multiple.iso"
	if err := createTestISOMultipleItems(filename2); err != nil {
		t.Fatalf("could not create test ISO: %s", err)
	}
	defer os.Remove(filename2)

	shouldCreate2, err := ShouldCreateSubdirFile(filename2)
	if err != nil {
		t.Fatalf("error checking subdir: %s", err)
	}

	if !shouldCreate2 {
		t.Errorf("ISOs should always create subdir")
	}
}

func createTestISOSingleItem(filename string) error {
	writer, err := iso9660.NewWriter()
	if err != nil {
		return err
	}
	defer writer.Cleanup()

	// Add files under a single directory
	testContent := []byte("test")
	if err := writer.AddFile(bytes.NewReader(testContent), "folder/file1.txt"); err != nil {
		return err
	}
	if err := writer.AddFile(bytes.NewReader(testContent), "folder/file2.txt"); err != nil {
		return err
	}

	outFile, err := os.OpenFile(filename, os.O_WRONLY|os.O_TRUNC|os.O_CREATE, 0644)
	if err != nil {
		return err
	}
	defer outFile.Close()

	return writer.WriteTo(outFile, "test")
}

func createTestISOMultipleItems(filename string) error {
	writer, err := iso9660.NewWriter()
	if err != nil {
		return err
	}
	defer writer.Cleanup()

	// Add files in multiple top-level directories
	testContent := []byte("test")
	if err := writer.AddFile(bytes.NewReader(testContent), "folder1/file1.txt"); err != nil {
		return err
	}
	if err := writer.AddFile(bytes.NewReader(testContent), "folder2/file2.txt"); err != nil {
		return err
	}

	outFile, err := os.OpenFile(filename, os.O_WRONLY|os.O_TRUNC|os.O_CREATE, 0644)
	if err != nil {
		return err
	}
	defer outFile.Close()

	return writer.WriteTo(outFile, "test")
}
